// Package ipregion maps public IPv4 addresses to a Chinese province or region
// for the admin dashboard's visitor attribution statistics.
package ipregion

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"net/netip"
	"strings"
	"sync"
)

//go:embed data/china_provinces_v4.bin
var provinceData []byte

const (
	dataMagic     = "KIP1"
	fallbackCN    = "中国"
	fallbackLan   = "内网/本地"
	fallbackOther = "海外/其他"
	fallbackV6    = "其他/未知"
	fallbackBad   = "未知"
)

type rangeEntry struct {
	start    uint32
	end      uint32
	province uint8
}

type provinceDB struct {
	provinces []string
	ranges    []rangeEntry
}

var (
	loadOnce sync.Once
	db       *provinceDB
	loadErr  error
)

// Lookup returns a human-readable province/region label for ip. Private,
// loopback and link-local addresses are labelled as local; public IPv4
// addresses outside the embedded Chinese range list are labelled overseas/other.
func Lookup(ip string) string {
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return fallbackBad
	}
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsUnspecified() {
		return fallbackLan
	}
	if !addr.Is4() {
		return fallbackV6
	}
	data := load()
	if data == nil {
		return fallbackBad
	}
	v4 := addr.As4()
	value := binary.BigEndian.Uint32(v4[:])
	lo, hi := 0, len(data.ranges)-1
	for lo <= hi {
		mid := (lo + hi) >> 1
		entry := data.ranges[mid]
		switch {
		case value < entry.start:
			hi = mid - 1
		case value > entry.end:
			lo = mid + 1
		default:
			return data.provinces[entry.province]
		}
	}
	return fallbackOther
}

func load() *provinceDB {
	loadOnce.Do(func() {
		db, loadErr = parseProvinceData(provinceData)
	})
	if loadErr != nil {
		return nil
	}
	return db
}

func parseProvinceData(data []byte) (*provinceDB, error) {
	if len(data) < 10 || string(data[:4]) != dataMagic {
		return nil, errors.New("ipregion: invalid data header")
	}
	offset := 4
	provinceCount := int(binary.LittleEndian.Uint16(data[offset:]))
	offset += 2
	if provinceCount <= 0 {
		return nil, errors.New("ipregion: missing provinces")
	}
	provinces := make([]string, provinceCount)
	for i := 0; i < provinceCount; i++ {
		if offset+2 > len(data) {
			return nil, errors.New("ipregion: truncated province length")
		}
		length := int(binary.LittleEndian.Uint16(data[offset:]))
		offset += 2
		if offset+length > len(data) {
			return nil, errors.New("ipregion: truncated province name")
		}
		provinces[i] = string(data[offset : offset+length])
		offset += length
	}
	if offset+4 > len(data) {
		return nil, errors.New("ipregion: truncated range count")
	}
	rangeCount := int(binary.LittleEndian.Uint32(data[offset:]))
	offset += 4
	if rangeCount < 0 || offset+rangeCount*9 != len(data) {
		return nil, errors.New("ipregion: invalid range table size")
	}
	ranges := make([]rangeEntry, rangeCount)
	for i := 0; i < rangeCount; i++ {
		start := binary.LittleEndian.Uint32(data[offset:])
		end := binary.LittleEndian.Uint32(data[offset+4:])
		province := data[offset+8]
		offset += 9
		if start > end || int(province) >= provinceCount {
			return nil, errors.New("ipregion: invalid range entry")
		}
		if i > 0 && start <= ranges[i-1].end {
			return nil, errors.New("ipregion: ranges are not strictly sorted")
		}
		ranges[i] = rangeEntry{start: start, end: end, province: province}
	}
	return &provinceDB{provinces: provinces, ranges: ranges}, nil
}

// FallbackChina is the label used for Chinese IPs whose province is unknown.
const FallbackChina = fallbackCN
