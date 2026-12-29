package hosts

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Only the root macOS daemon or offline admin constructs a system engine.
// Use absolute executables, no shell, and a single bounded deadline so an
// unavailable system utility cannot block reconciliation indefinitely.
func flushSystemDNS() error {
	if runtime.GOOS != "darwin" {
		return errors.New("system DNS cache flush requires macOS")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return flushDNSCommands(ctx, func(ctx context.Context, path string, args ...string) error {
		cmd := exec.CommandContext(ctx, path, args...)
		cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			detail := strings.TrimSpace(stderr.String())
			if len(detail) > 1024 {
				detail = detail[:1024]
			}
			if detail != "" {
				return fmt.Errorf("%w: %s", err, detail)
			}
			return err
		}
		return nil
	})
}

func flushDNSCommands(ctx context.Context, run func(context.Context, string, ...string) error) error {
	// Attempt both steps even if one fails; only report success if both do.
	var failures []error
	for _, cmd := range [][]string{
		{"/usr/bin/dscacheutil", "-flushcache"},
		{"/usr/bin/killall", "-HUP", "mDNSResponder"},
	} {
		if err := run(ctx, cmd[0], cmd[1:]...); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", cmd[0], err))
		}
	}
	return errors.Join(failures...)
}
