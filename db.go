package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/lionsoul2014/ip2region/binding/golang/service"
	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

const (
	v4Name = "ip2region_v4.xdb"
	v6Name = "ip2region_v6.xdb"
	v4URL  = "https://raw.githubusercontent.com/lionsoul2014/ip2region/master/data/ip2region_v4.xdb"
	v6URL  = "https://raw.githubusercontent.com/lionsoul2014/ip2region/master/data/ip2region_v6.xdb"
)

func openDB(dir string) (*service.Ip2Region, error) {
	v4, err := ensureXDB(dir, v4Name, v4URL)
	if err != nil {
		return nil, err
	}
	v6, err := ensureXDB(dir, v6Name, v6URL)
	if err != nil {
		return nil, err
	}
	return service.NewIp2RegionWithPath(v4, v6)
}

const xdbMaxAge = 24 * time.Hour

func xdbExpired(mod, now time.Time) bool {
	return now.Sub(mod) >= xdbMaxAge
}

func ensureXDB(dir, name, url string) (string, error) {
	dest := filepath.Join(dir, name)
	if st, err := os.Stat(dest); err == nil && !xdbExpired(st.ModTime(), time.Now()) && xdb.VerifyFromFile(dest) == nil {
		log.Printf("%s: updated %s ago, skip download", name, time.Since(st.ModTime()).Round(time.Minute))
		return dest, nil
	}
	if err := pullXDB(url, dest); err != nil {
		if verifyErr := xdb.VerifyFromFile(dest); verifyErr != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		log.Printf("%s: download failed, using local file: %v", name, err)
	}
	return dest, nil
}

func pullXDB(url, dest string) error {
	tmp := dest + ".tmp"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 60 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(f, resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		os.Remove(tmp)
		return closeErr
	}
	if n < 1<<20 {
		os.Remove(tmp)
		return fmt.Errorf("file too small: %d bytes", n)
	}
	if err := xdb.VerifyFromFile(tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}
