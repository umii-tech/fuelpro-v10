package app

import (
	"testing"
	"time"
)

func TestBackdated(t *testing.T) {
	now := time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC) // already 1 Jan in Pakistan
	if old, err := Backdated("2026-12-31", now); err != nil || !old {
		t.Fatal("31 Dec must count as backdated")
	}
	for _, bad := range []string{"2027-01-02", "2026-11-01", "x"} {
		if _, err := Backdated(bad, now); err == nil {
			t.Fatal("accepted " + bad)
		}
	}
}
