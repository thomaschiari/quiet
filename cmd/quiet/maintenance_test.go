package main

import (
	"testing"

	"github.com/thomaschiari/quiet/internal/preview"
)

func TestHealthyDaemonRequiresExpectedPID(t *testing.T) {
	good := preview.Reply{DaemonPID: 42, Engine: "HEALTHY", ClockProtected: true}
	if !healthyDaemon(good, 42) {
		t.Fatal("healthy new daemon rejected")
	}
	for _, out := range []preview.Reply{
		{DaemonPID: 41, Engine: "HEALTHY", ClockProtected: true},
		{Engine: "HEALTHY", ClockProtected: true},
		{DaemonPID: 42, Engine: "HEALTHY"},
		{DaemonPID: 42, Engine: "DEGRADED", ClockProtected: true},
		{DaemonPID: 42, Engine: "HEALTHY", ClockProtected: true, Code: 7},
	} {
		if healthyDaemon(out, 42) {
			t.Fatal("unhealthy or stale daemon accepted", out)
		}
	}
}
