package api

import (
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
)

func TestEnsureMotionTimeoutForTask(t *testing.T) {
	cases := []struct {
		name       string
		initialMs  int
		mode       string
		complexity string
		wantMs     int
	}{
		{name: "standard low uses 180s floor", initialMs: 60000, mode: "standard", complexity: "low", wantMs: 180000},
		{name: "standard medium uses 180s floor", initialMs: 0, mode: "standard", complexity: "medium", wantMs: 180000},
		{name: "standard high raises floor to 300s", initialMs: 180000, mode: "standard", complexity: "high", wantMs: 300000},
		{name: "pro low raises floor to 300s", initialMs: 90000, mode: "pro", complexity: "low", wantMs: 300000},
		{name: "pro high raises floor to 300s", initialMs: 180000, mode: "pro", complexity: "high", wantMs: 300000},
		{name: "higher custom timeout is preserved", initialMs: 420000, mode: "standard", complexity: "high", wantMs: 420000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &router.Decision{
				ChannelConfig: protocol.ChannelConfig{TimeoutMs: tc.initialMs},
			}
			ensureMotionTimeoutForTask(d, tc.mode, tc.complexity)
			if d.ChannelConfig.TimeoutMs != tc.wantMs {
				t.Fatalf("got TimeoutMs=%d, want %d", d.ChannelConfig.TimeoutMs, tc.wantMs)
			}
		})
	}
}
