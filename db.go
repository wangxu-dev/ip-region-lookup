package main

import (
	"fmt"
	"path/filepath"

	"github.com/lionsoul2014/ip2region/binding/golang/service"
	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

const (
	v4Name = "ip2region_v4.xdb"
	v6Name = "ip2region_v6.xdb"
)

func openDB(dir string) (*service.Ip2Region, error) {
	v4 := filepath.Join(dir, v4Name)
	v6 := filepath.Join(dir, v6Name)
	if err := xdb.VerifyFromFile(v4); err != nil {
		return nil, fmt.Errorf("%s: %w", v4Name, err)
	}
	if err := xdb.VerifyFromFile(v6); err != nil {
		return nil, fmt.Errorf("%s: %w", v6Name, err)
	}
	return service.NewIp2RegionWithPath(v4, v6)
}
