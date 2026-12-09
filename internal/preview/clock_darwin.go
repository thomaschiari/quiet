package preview

import "golang.org/x/sys/unix"

// CLOCK_MONOTONIC_RAW on Darwin advances through sleep. Unlike elapsed
// process time it remains comparable after launchd restarts the daemon.
func bootSample() (string, int64, error) {
	id, e := unix.Sysctl("kern.bootsessionuuid")
	if e != nil {
		return "", 0, e
	}
	var ts unix.Timespec
	e = unix.ClockGettime(unix.CLOCK_MONOTONIC_RAW, &ts)
	return id, ts.Nano(), e
}
