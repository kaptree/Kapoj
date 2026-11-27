package systeminfo

import (
	"math"
	"os"
	"strconv"
	"strings"
)

type cpuTimes struct {
	total uint64
	idle  uint64
}

type diskUsage struct {
	total     uint64
	used      uint64
	available uint64
}

func readCPUFile(root string) (cpuTimes, bool) {
	data, err := os.ReadFile(root + "/stat")
	if err != nil {
		return cpuTimes{}, false
	}
	return parseCPUStat(data)
}

func parseCPUStat(data []byte) (cpuTimes, bool) {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 9 || fields[0] != "cpu" {
			continue
		}
		var values [8]uint64
		for i := 0; i < 8; i++ {
			value, err := strconv.ParseUint(fields[i+1], 10, 64)
			if err != nil {
				return cpuTimes{}, false
			}
			values[i] = value
		}
		var total uint64
		for _, value := range values {
			total += value
		}
		return cpuTimes{total: total, idle: values[3] + values[4]}, true
	}
	return cpuTimes{}, false
}

func cpuUsage(prev, next cpuTimes) *float64 {
	if next.total <= prev.total || next.idle < prev.idle {
		return nil
	}
	totalDelta := next.total - prev.total
	idleDelta := next.idle - prev.idle
	if idleDelta > totalDelta {
		idleDelta = totalDelta
	}
	usage := 100 * (1 - float64(idleDelta)/float64(totalDelta))
	return roundedPercent(usage)
}

func parseMeminfo(data []byte) (total, available int64, ok bool) {
	var memTotal, memFree, buffers, cached, memAvailable int64
	hasAvailable := false
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch strings.TrimSuffix(fields[0], ":") {
		case "MemTotal":
			memTotal = value
		case "MemFree":
			memFree = value
		case "Buffers":
			buffers = value
		case "Cached":
			cached = value
		case "MemAvailable":
			memAvailable = value
			hasAvailable = true
		}
	}
	if memTotal <= 0 {
		return 0, 0, false
	}
	if !hasAvailable {
		memAvailable = memFree + buffers + cached
	}
	return memTotal * 1024, memAvailable * 1024, true
}

func readCgroupMemory(root string) (total, used int64, ok bool) {
	if total, used, ok := readCgroupMemoryV2(root); ok {
		return total, used, true
	}
	return readCgroupMemoryV1(root)
}

func readCgroupMemoryV2(root string) (int64, int64, bool) {
	rawMax, err := os.ReadFile(root + "/memory.max")
	if err != nil {
		return 0, 0, false
	}
	limitText := strings.TrimSpace(string(rawMax))
	if limitText == "" || limitText == "max" {
		return 0, 0, false
	}
	limit, err := strconv.ParseInt(limitText, 10, 64)
	if err != nil || limit <= 0 {
		return 0, 0, false
	}
	rawCurrent, err := os.ReadFile(root + "/memory.current")
	if err != nil {
		return 0, 0, false
	}
	current, err := strconv.ParseInt(strings.TrimSpace(string(rawCurrent)), 10, 64)
	if err != nil || current < 0 {
		return 0, 0, false
	}
	if rawStat, err := os.ReadFile(root + "/memory.stat"); err == nil {
		current -= inactiveFile(rawStat)
		if current < 0 {
			current = 0
		}
	}
	return limit, current, true
}

func inactiveFile(data []byte) int64 {
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[0] != "inactive_file" {
			continue
		}
		value, err := strconv.ParseInt(fields[1], 10, 64)
		if err == nil && value > 0 {
			return value
		}
	}
	return 0
}

func readCgroupMemoryV1(root string) (int64, int64, bool) {
	rawLimit, err := os.ReadFile(root + "/memory/memory.limit_in_bytes")
	if err != nil {
		return 0, 0, false
	}
	limit, err := strconv.ParseInt(strings.TrimSpace(string(rawLimit)), 10, 64)
	if err != nil || limit <= 0 || limit >= 1<<60 {
		return 0, 0, false
	}
	rawUsage, err := os.ReadFile(root + "/memory/memory.usage_in_bytes")
	if err != nil {
		return 0, 0, false
	}
	usage, err := strconv.ParseInt(strings.TrimSpace(string(rawUsage)), 10, 64)
	if err != nil || usage < 0 {
		return 0, 0, false
	}
	return limit, usage, true
}

func parseLoadavg(data []byte) (one, five, fifteen float64, ok bool) {
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return 0, 0, 0, false
	}
	values := make([]float64, 3)
	for i := 0; i < 3; i++ {
		value, err := strconv.ParseFloat(fields[i], 64)
		if err != nil {
			return 0, 0, 0, false
		}
		values[i] = value
	}
	return values[0], values[1], values[2], true
}

func parseUptime(data []byte) (int64, bool) {
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, false
	}
	value, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || value < 0 {
		return 0, false
	}
	return int64(value), true
}

func percentOf(used, total int64) *float64 {
	if total <= 0 {
		return nil
	}
	return roundedPercent(float64(used) / float64(total) * 100)
}

func roundedPercent(value float64) *float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return nil
	}
	value = math.Round(value*10) / 10
	if value < 0 {
		value = 0
	}
	if value > 100 {
		value = 100
	}
	return &value
}
