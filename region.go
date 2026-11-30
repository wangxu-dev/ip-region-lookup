package main

import "strings"

type location struct {
	CountryCode *string `json:"countryCode"`
	Country     *string `json:"country"`
	Region      *string `json:"region"`
	City        *string `json:"city"`
}

// ip2region 的 region 是「国家|省|市|运营商|国家代码」，0 表示空。
func parseRegion(raw string) *location {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "|")
	field := func(i int) *string {
		if i >= len(parts) {
			return nil
		}
		v := strings.TrimSpace(parts[i])
		if v == "" || v == "0" {
			return nil
		}
		return &v
	}
	loc := &location{
		Country:     field(0),
		Region:      field(1),
		City:        field(2),
		CountryCode: field(4),
	}
	if loc.Country == nil && loc.Region == nil && loc.City == nil && loc.CountryCode == nil {
		return nil
	}
	return loc
}
