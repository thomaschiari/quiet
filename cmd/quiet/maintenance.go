package main

import (
	"fmt"

	"github.com/thomaschiari/quiet/internal/preview"
)

// A healthy response from a prior daemon is not enough to commit an update.
// Match the shared link-time build ID, not launchctl's initial PID: KeepAlive
// may relaunch the same candidate while it is acquiring the daemon lock.
func checkDaemon(out preview.Reply, buildID string) error {
	detail := fmt.Sprintf("daemon pid=%d build=%q engine=%s code=%d clock=%t DNS=%s verified=%d",
		out.DaemonPID, out.DaemonBuildID, out.Engine, out.Code, out.ClockProtected, out.DNSCacheStatus, len(out.Verified))
	if out.Code != 0 {
		return fmt.Errorf("%s: %s", detail, out.Error)
	}
	if buildID == "" || out.DaemonBuildID != buildID || out.DaemonPID <= 1 {
		return fmt.Errorf("%s: expected candidate build %q", detail, buildID)
	}
	if out.Engine != "HEALTHY" || !out.ClockProtected {
		return fmt.Errorf("%s: enforcement or protected clock unavailable", detail)
	}
	return nil
}
