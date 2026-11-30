package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRegion(t *testing.T) {
	loc := parseRegion("中国|广东省|深圳市|电信|CN")
	if loc == nil || *loc.Country != "中国" || *loc.Region != "广东省" || *loc.City != "深圳市" || *loc.CountryCode != "CN" {
		t.Fatalf("%+v", loc)
	}
	loc = parseRegion("Australia|Queensland|Brisbane|0|AU")
	if loc == nil || *loc.City != "Brisbane" || *loc.CountryCode != "AU" {
		t.Fatalf("%+v", loc)
	}
	if parseRegion("0|0|0|0|0") != nil || parseRegion("") != nil {
		t.Fatal("empty region should be null")
	}
}

func TestParseAuth(t *testing.T) {
	allow, keys := parseAuth("# c\n\n1.2.3.4\n01.2.3.4\n" + strings.Repeat("ab", 32) + "\nnot-a-key\n")
	if _, ok := allow["1.2.3.4"]; !ok || len(allow) != 1 {
		t.Fatalf("allow %#v", allow)
	}
	if _, ok := keys[strings.Repeat("ab", 32)]; !ok || len(keys) != 1 {
		t.Fatalf("keys %#v", keys)
	}
}

func TestHTTP(t *testing.T) {
	token := strings.Repeat("ab", 32)
	sum := sha256.Sum256([]byte(token))
	dir := t.TempDir()
	auth := filepath.Join(dir, "auth.txt")
	if err := os.WriteFile(auth, []byte("203.0.113.8\n"+hex.EncodeToString(sum[:])+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &server{
		auth: &authFile{path: auth},
		db:   fakeDB{region: "中国|广东省|广州市|电信|CN"},
	}

	ok := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"ip":"1.1.1.1"}`))
	ok.RemoteAddr = "203.0.113.8:40000"
	ok.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, ok)
	if rec.Code != 200 {
		t.Fatalf("code %d body %s", rec.Code, rec.Body.String())
	}
	var got struct {
		Location *location `json:"location"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Location == nil || *got.Location.Region != "广东省" || *got.Location.City != "广州市" {
		t.Fatalf("%s", rec.Body.String())
	}

	byKey := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"ip":"1.1.1.1"}`))
	byKey.RemoteAddr = "203.0.113.9:1"
	byKey.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, byKey)
	if rec.Code != 200 {
		t.Fatalf("key only code %d body %q", rec.Code, rec.Body.String())
	}

	byIP := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"ip":"1.1.1.1"}`))
	byIP.RemoteAddr = "203.0.113.8:1"
	byIP.Header.Set("Authorization", "Bearer abc")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, byIP)
	if rec.Code != 200 {
		t.Fatalf("ip only code %d body %q", rec.Code, rec.Body.String())
	}

	neither := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"ip":"1.1.1.1"}`))
	neither.RemoteAddr = "203.0.113.9:1"
	neither.Header.Set("Authorization", "Bearer abc")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, neither)
	if rec.Code != 404 || rec.Body.Len() != 0 {
		t.Fatalf("reject code %d body %q", rec.Code, rec.Body.String())
	}

	miss := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"ip":"nope"}`))
	miss.RemoteAddr = "203.0.113.8:1"
	miss.Header.Set("Authorization", "Bearer "+token)
	s.db = fakeDB{err: os.ErrInvalid}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, miss)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"location":null`) {
		t.Fatalf("miss %d %s", rec.Code, rec.Body.String())
	}
}

type fakeDB struct {
	region string
	err    error
}

func (f fakeDB) Search(any) (string, error) {
	return f.region, f.err
}

func TestEmptyBodyUsesPeer(t *testing.T) {
	token := strings.Repeat("ab", 32)
	sum := sha256.Sum256([]byte(token))
	dir := t.TempDir()
	auth := filepath.Join(dir, "auth.txt")
	if err := os.WriteFile(auth, []byte(hex.EncodeToString(sum[:])+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	db := &captureDB{}
	s := &server{auth: &authFile{path: auth}, db: db}
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.RemoteAddr = "203.0.113.8:40000"
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != 200 || db.ip != "203.0.113.8" {
		t.Fatalf("code %d ip %v body %s", rec.Code, db.ip, rec.Body.String())
	}
}

type captureDB struct {
	ip any
}

func (c *captureDB) Search(ip any) (string, error) {
	c.ip = ip
	return "中国|广东省|广州市|电信|CN", nil
}
