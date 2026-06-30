package api

import (
	"testing"
	"time"
)

func TestSinceFromRange(t *testing.T) {
	now := time.Now().UTC()
	cases := []struct {
		in      string
		wantMin time.Duration // approx lookback
	}{
		{"24h", 24 * time.Hour},
		{"7d", 7 * 24 * time.Hour},
		{"30d", 30 * 24 * time.Hour},
		{"", 30 * 24 * time.Hour}, // default
		{"bogus", 30 * 24 * time.Hour},
	}
	for _, c := range cases {
		got := now.Sub(sinceFromRange(c.in))
		// allow a small delta for clock movement between calls
		if d := got - c.wantMin; d < -time.Second || d > time.Second {
			t.Errorf("range %q lookback = %v, want ~%v", c.in, got, c.wantMin)
		}
	}
}

func TestSinceFromRangeAll(t *testing.T) {
	if got := sinceFromRange("all"); !got.Equal(time.Unix(0, 0)) {
		t.Errorf("range all = %v, want epoch", got)
	}
}
