package main

import "github.com/thomaschiari/quiet/internal/preview"

// A healthy response from a prior daemon is not enough to commit an update.
func healthyDaemon(out preview.Reply, pid int) bool {
	return pid > 1 && out.DaemonPID == pid && out.Code == 0 &&
		out.Engine == "HEALTHY" && out.ClockProtected
}
