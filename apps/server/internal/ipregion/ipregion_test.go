package ipregion

import "testing"

func TestLookupChineseProvinces(t *testing.T) {
	cases := map[string]string{
		"114.114.114.114": "江苏省",
		"223.5.5.5":       "浙江省",
		"202.96.128.86":   "广东省",
	}
	for ip, want := range cases {
		if got := Lookup(ip); got != want {
			t.Errorf("Lookup(%q) = %q, want %q", ip, got, want)
		}
	}
}

func TestLookupFallbackCategories(t *testing.T) {
	cases := map[string]string{
		"8.8.8.8":              "海外/其他",
		"127.0.0.1":            "内网/本地",
		"192.168.1.10":         "内网/本地",
		"10.0.0.8":             "内网/本地",
		"::1":                  "内网/本地",
		"2001:4860:4860::8888": "其他/未知",
		"not-an-ip":            "未知",
		"":                     "未知",
	}
	for ip, want := range cases {
		if got := Lookup(ip); got != want {
			t.Errorf("Lookup(%q) = %q, want %q", ip, got, want)
		}
	}
}

func TestParseProvinceDataRejectsInvalidPayloads(t *testing.T) {
	for _, payload := range [][]byte{
		nil,
		[]byte("nope"),
		[]byte("KIP1\x00\x00"),
		append([]byte("KIP1\x01\x00\x02\x00a\x00\x00\x00\x00"), 'x'),
	} {
		if _, err := parseProvinceData(payload); err == nil {
			t.Fatalf("parseProvinceData(%q) expected error", payload)
		}
	}
}
