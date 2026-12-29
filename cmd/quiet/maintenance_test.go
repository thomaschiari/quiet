package main

import (
	"strings"
	"testing"

	"github.com/thomaschiari/quiet/internal/preview"
)

func TestHealthyDaemonRequiresExpectedBuild(t *testing.T) {
	good := preview.Reply{DaemonPID: 42, DaemonBuildID: "candidate", Engine: "HEALTHY", ClockProtected: true}
	if err := checkDaemon(good, "candidate"); err != nil {
		t.Fatal(err)
	}
	// A supervised retry may have a different PID but is the same release.
	good.DaemonPID = 43
	if err := checkDaemon(good, "candidate"); err != nil {
		t.Fatal("candidate relaunch rejected", err)
	}
	for _, out := range []preview.Reply{
		{DaemonPID: 43, DaemonBuildID: "old", Engine: "HEALTHY", ClockProtected: true},
		{DaemonPID: 43, Engine: "HEALTHY", ClockProtected: true},
		{DaemonBuildID: "candidate", Engine: "HEALTHY", ClockProtected: true},
		{DaemonPID: 43, DaemonBuildID: "candidate", Engine: "HEALTHY"},
		{DaemonPID: 43, DaemonBuildID: "candidate", Engine: "DEGRADED", ClockProtected: true},
		{DaemonPID: 43, DaemonBuildID: "candidate", Engine: "HEALTHY", ClockProtected: true, Code: 7},
	} {
		if checkDaemon(out, "candidate") == nil {
			t.Fatal("unhealthy or stale daemon accepted", out)
		}
	}
	if checkDaemon(good, "") == nil {
		t.Fatal("unidentified build accepted")
	}
}

func TestHealthReportsUnderlyingError(t *testing.T) {
	err := checkDaemon(preview.Reply{
		DaemonPID: 42, DaemonBuildID: "candidate", Engine: "DEGRADED", Code: 7,
		ClockProtected: true, DNSCacheStatus: "FAILED", Error: "DNS cache flush failed",
	}, "candidate")
	if err == nil || !strings.Contains(err.Error(), "DNS cache flush failed") || !strings.Contains(err.Error(), "pid=42") {
		t.Fatal(err)
	}
}
