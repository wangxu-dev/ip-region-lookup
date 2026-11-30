package main

import (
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
