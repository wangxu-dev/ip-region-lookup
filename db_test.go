package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestXDBExpired(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	if xdbExpired(now.Add(-23*time.Hour), now) {
		t.Fatal("23h should stay")
	}
	if !xdbExpired(now.Add(-24*time.Hour), now) {
		t.Fatal("24h should refresh")
	}
	if !xdbExpired(now.Add(-30*time.Hour), now) {
		t.Fatal("30h should refresh")
	}
}

func TestDownloadRanges(t *testing.T) {
	data := bytes.Repeat([]byte("0123456789"), 120000)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rangeH := r.Header.Get("Range")
		if rangeH == "" {
			http.Error(w, "range required", http.StatusBadRequest)
			return
		}
		var start, end int64
		fmt.Sscanf(strings.TrimPrefix(rangeH, "bytes="), "%d-%d", &start, &end)
		if end >= int64(len(data)) {
			end = int64(len(data)) - 1
		}
		w.Header().Set("Content-Range", "bytes "+strconv.FormatInt(start, 10)+"-"+strconv.FormatInt(end, 10)+"/"+strconv.Itoa(len(data)))
		w.WriteHeader(http.StatusPartialContent)
		w.Write(data[start : end+1])
	}))
	defer srv.Close()
	dst := t.TempDir() + "/part.bin"
	if err := downloadFile(srv.URL, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("len %d want %d", len(got), len(data))
	}
}
