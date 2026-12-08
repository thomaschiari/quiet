// Command quiet-trial is a bounded, foreground research tool. It never
// consumes user-controlled policy, file paths or instructions from quietd.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func run(args []string) error {
	if len(args) == 1 && args[0] == "plan" {
		fmt.Print(string(block()))
		return nil
	}
	if len(args) != 1 || (args[0] != "start" && args[0] != "recover") {
		return errors.New("usage: quiet-trial plan | start | recover")
	}
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || os.Geteuid() != 0 {
		return errors.New("requires administrator privileges on Apple Silicon macOS")
	}
	action := args[0]
	if action == "start" {
		if _, err := os.Lstat("/private/var/db/quiet"); !os.IsNotExist(err) {
			return errors.New("cannot run trial alongside the system installation")
		}
	}
	fmt.Printf("This will %s a system-wide hosts trial on %s. Type %s to confirm: ", action, hosts, action)
	var answer string
	if _, e := fmt.Scanln(&answer); e != nil || answer != action {
		return errors.New("cancelled")
	}
	// Serialize other copies of this helper across atomic file replacements.
	lock, e := os.OpenFile("/private/var/run/quiet-trial.lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		return fmt.Errorf("cannot acquire trial lock: %w", e)
	}
	if action == "recover" {
		return update(hosts, true)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGHUP, syscall.SIGTERM)
	defer signal.Stop(stop)
	return trial(hosts, 5*time.Minute, stop)
}

func trial(path string, duration time.Duration, stop <-chan os.Signal) error {
	if e := update(path, false); e != nil {
		return e
	}
	deadline := time.Now().Add(duration).Round(0)
	fmt.Println("Trial entries installed. Browser coverage unverified. Cleanup due", deadline.Format(time.RFC3339))
	limit := time.NewTimer(duration)
	defer limit.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
wait:
	for time.Now().Before(deadline) {
		select {
		case <-limit.C:
			break wait
		case <-stop:
			break wait
		case <-tick.C:
		}
	}
	if e := update(path, true); e != nil {
		return fmt.Errorf("cleanup failed: %w. Inspect hosts and follow docs/RECOVERY.md", e)
	}
	fmt.Println("Trial entries removed.")
	return nil
}
func main() {
	if e := run(os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
