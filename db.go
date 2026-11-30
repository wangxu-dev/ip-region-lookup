package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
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
	var v4, v6 string
	var v4Err, v6Err error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		v4, v4Err = ensureXDB(dir, v4Name, v4URL)
	}()
	go func() {
		defer wg.Done()
		v6, v6Err = ensureXDB(dir, v6Name, v6URL)
	}()
	wg.Wait()
	if v4Err != nil {
		return nil, v4Err
	}
	if v6Err != nil {
		return nil, v6Err
	}
	return service.NewIp2RegionWithPath(v4, v6)
}

const (
	xdbMaxAge              = 24 * time.Hour
	downloadParallel       = 8
	minXDBBytes      int64 = 1 << 20
)

var httpClient = &http.Client{Timeout: 60 * time.Minute}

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
	if err := downloadFile(url, tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := xdb.VerifyFromFile(tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func downloadFile(url, dst string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Range", "bytes=0-0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return writeAll(dst, resp.Body)
	}
	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	total, ok := contentTotal(resp.Header.Get("Content-Range"))
	io.Copy(io.Discard, resp.Body)
	if !ok || total < minXDBBytes {
		return fmt.Errorf("bad content length %d", total)
	}
	return downloadRanges(url, dst, total, downloadParallel)
}

func contentTotal(h string) (int64, bool) {
	i := strings.LastIndex(h, "/")
	if i < 0 {
		return 0, false
	}
	n, err := strconv.ParseInt(h[i+1:], 10, 64)
	return n, err == nil && n > 0
}

func downloadRanges(url, dst string, total int64, parts int) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := f.Truncate(total); err != nil {
		return err
	}
	if parts < 1 {
		parts = 1
	}
	part := total / int64(parts)
	var wg sync.WaitGroup
	errs := make(chan error, parts)
	for i := 0; i < parts; i++ {
		start := int64(i) * part
		end := start + part - 1
		if i == parts-1 {
			end = total - 1
		}
		wg.Add(1)
		go func(start, end int64) {
			defer wg.Done()
			if err := fetchRange(url, f, start, end); err != nil {
				errs <- err
			}
		}(start, end)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		return err
	}
	return nil
}

func fetchRange(url string, f *os.File, start, end int64) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	w := &sectionWriter{f: f, off: start}
	n, err := io.Copy(w, resp.Body)
	if err != nil {
		return err
	}
	if n != end-start+1 {
		return fmt.Errorf("short read %d, want %d", n, end-start+1)
	}
	return nil
}

type sectionWriter struct {
	f   *os.File
	off int64
}

func (w *sectionWriter) Write(p []byte) (int, error) {
	n, err := w.f.WriteAt(p, w.off)
	w.off += int64(n)
	return n, err
}

func writeAll(dst string, r io.Reader) error {
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n < minXDBBytes {
		return fmt.Errorf("file too small: %d bytes", n)
	}
	return nil
}
