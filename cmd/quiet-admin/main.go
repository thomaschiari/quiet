// Offline operations never accept a path or policy from the caller.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"syscall"
	"time"

	"github.com/thomaschiari/quiet/internal/hosts"
	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
)

const state = preview.SystemDir + "/state"
const database = state + "/quiet.db"

// A failed cache invalidation must not make verified administrative cleanup
// impossible. The hosts entries are already gone; report the cache warning.
func cleanHosts(h *hosts.Engine) error {
	names, err := h.Sync(nil, true)
	if err != nil && names != nil && len(names) == 0 {
		fmt.Fprintln(os.Stderr, "Quiet hosts entries removed; warning:", err)
		return nil
	}
	return err
}

func run(op string) error {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || os.Geteuid() != 0 {
		return errors.New("requires Apple Silicon macOS administrator")
	}
	syscall.Umask(0077)
	h := hosts.NewSystemEngine()
	if op == "update-swap" {
		// Fixed root-only staging paths; never touch policy or hosts here.
		return swapUpdateBundles()
	}
	if op != "check" && op != "update-check" {
		lock, e := os.OpenFile(state+"/lock", os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			return e
		}
		defer lock.Close()
		if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
			return errors.New("daemon still running")
		}
	}
	if op == "recover" {
		fmt.Print("Administrative recovery removes all Quiet system rules. Type RECOVER QUIET: ")
		var a, b string
		if _, e := fmt.Scanln(&a, &b); e != nil || a != "RECOVER" || b != "QUIET" {
			return errors.New("cancelled")
		}
		return cleanHosts(h)
	}
	if op == "init" {
		if _, e := h.Sync(nil, false); e != nil {
			return e
		}
		if _, e := os.Lstat(database); !os.IsNotExist(e) {
			return errors.New("database already exists")
		}
		s, e := preview.Open(database, time.Now)
		if e != nil {
			return e
		}
		defer s.Close()
		return s.ProtectClock()
	}
	if op != "check" && op != "remove" && op != "offline" && op != "update-check" {
		return errors.New("invalid operation")
	}
	s, e := preview.OpenExisting(database, time.Now)
	if e != nil {
		return e
	}
	defer s.Close()
	if op == "update-check" {
		e = s.PrepareCompatibleUpdate()
	} else {
		e = s.ProtectClock()
	}
	if e != nil {
		return e
	}

	r := s.Run(policy.Request{Op: "status"})
	if e = validateMaintenance(op, r, os.Stderr); e != nil {
		return e
	}
	switch op {
	case "update-check":
		// Validate candidate expansion and detect conflicting hosts records
		// without rewriting the live file, even if the names differ from
		// the currently installed version.
		return h.CheckPlan(r.Desired)
	case "remove":
		return cleanHosts(h)
	default:
		return nil
	}
}

func validateMaintenance(op string, r preview.Reply, w io.Writer) error {
	if r.Code != 0 {
		return errors.New(r.Error)
	}
	if !r.ClockProtected {
		return errors.New("protected clock unavailable")
	}
	// Updates use the same compatible state and boot anchor. Active
	// sessions are expected, not an error; removal checks remain below.
	if op == "update-check" {
		return nil
	}
	locked := false
	for name, status := range r.States {
		if status == "LOCKED" || status == "CHANGE_PENDING" {
			locked = true
			x := r.Sessions[name]
			fmt.Fprintln(w, name, status, x.Kind)
			if x.Kind == "manual" {
				fmt.Fprintln(w, "Until", x.Until.Local())
			}
			if next, ok := x.NextChange(r.Now); ok {
				fmt.Fprintln(w, "Until", next)
			}
			if x.Pending != nil {
				fmt.Fprintln(w, "Change due", x.Pending.Due.Local())
			}
		}
	}
	if locked {
		return errors.New("active sessions prevent removal")
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	if e := run(os.Args[1]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
