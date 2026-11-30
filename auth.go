package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

type authFile struct {
	path  string
	mu    sync.Mutex
	mod   time.Time
	size  int64
	allow map[string]struct{}
	keys  map[string]struct{}
	ready bool
}

func parseAuth(text string) (allow, keys map[string]struct{}) {
	allow = map[string]struct{}{}
	keys = map[string]struct{}{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if ip := net.ParseIP(line); ip != nil && ip.To4() != nil && ip.To4().String() == line {
			allow[line] = struct{}{}
			continue
		}
		if len(line) == 64 && isLowerHex(line) {
			keys[line] = struct{}{}
		}
	}
	return allow, keys
}

func isLowerHex(s string) bool {
	for _, c := range []byte(s) {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func (a *authFile) reload() {
	st, err := os.Stat(a.path)
	if err != nil {
		a.ready = false
		return
	}
	if a.ready && st.ModTime().Equal(a.mod) && st.Size() == a.size {
		return
	}
	b, err := os.ReadFile(a.path)
	if err != nil {
		a.ready = false
		return
	}
	allow, keys := parseAuth(string(b))
	a.allow = allow
	a.keys = keys
	a.mod = st.ModTime()
	a.size = st.Size()
	a.ready = len(allow) > 0 || len(keys) > 0
}

func (a *authFile) allowed(ip, token string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.reload()
	if !a.ready {
		return false
	}
	if _, ok := a.allow[ip]; ok {
		return true
	}
	if len(token) != 64 || !isLowerHex(token) {
		return false
	}
	sum := sha256.Sum256([]byte(token))
	_, ok := a.keys[hex.EncodeToString(sum[:])]
	return ok
}

func peerIPv4(remote string) string {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.To4() == nil {
		return ""
	}
	return ip.To4().String()
}

func bearer(header string) string {
	const prefix = "Bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return header[len(prefix):]
}
