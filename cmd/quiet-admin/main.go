// Offline operations never accept a path or policy from the caller.
package main

import (
	"errors"
	"fmt"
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
	if op != "check" {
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
	if op != "check" && op != "remove" && op != "offline" {
		return errors.New("invalid operation")
	}
	s, e := preview.OpenExisting(database, time.Now)
	if e != nil {
		return e
	}
	defer s.Close()
	if e = s.ProtectClock(); e != nil {
		return e
	}

	r := s.Run(policy.Request{Op: "status"})
	if r.Code != 0 {
		return errors.New(r.Error)
	}

	locked := false
	for name, status := range r.States {
		if status == "LOCKED" || status == "CHANGE_PENDING" {
			locked = true
			x := r.Sessions[name]
			fmt.Fprintln(os.Stderr, name, status, x.Kind)
			if x.Kind == "manual" {
				fmt.Fprintln(os.Stderr, "Until", x.Until.Local())
			}
			if next, ok := x.NextChange(r.Now); ok {
				fmt.Fprintln(os.Stderr, "Until", next)
			}
			if x.Pending != nil {
				fmt.Fprintln(os.Stderr, "Change due", x.Pending.Due.Local())
			}
		}
	}
	if locked {
		return errors.New("active sessions prevent update or removal")
	}
	if op == "remove" {
		e = cleanHosts(h)
	}
	return e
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
