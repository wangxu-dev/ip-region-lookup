package main

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type searcher interface {
	Search(ip any) (string, error)
}

type server struct {
	auth *authFile
	db   searcher
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" || r.Method != http.MethodPost {
		reject(w)
		return
	}
	if !s.auth.allowed(peerIPv4(r.RemoteAddr), bearer(r.Header.Get("Authorization"))) {
		reject(w)
		return
	}
	var body struct {
		IP string `json:"ip"`
	}
	err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
	if err != nil && err != io.EOF {
		writeLocation(w, nil)
		return
	}
	ip := strings.TrimSpace(body.IP)
	if ip == "" {
		ip = peerIPv4(r.RemoteAddr)
	}
	region, err := s.db.Search(ip)
	if err != nil || strings.TrimSpace(region) == "" {
		writeLocation(w, nil)
		return
	}
	writeLocation(w, parseRegion(region))
}

func reject(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNotFound)
}

func writeLocation(w http.ResponseWriter, loc *location) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Location *location `json:"location"`
	}{Location: loc})
}

func listen(addr, dir string) error {
	db, err := openDB(dir)
	if err != nil {
		return err
	}
	defer db.Close()
	srv := &http.Server{
		Addr:              addr,
		Handler:           &server{auth: &authFile{path: filepath.Join(dir, "auth.txt")}, db: db},
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	return srv.ListenAndServe()
}
