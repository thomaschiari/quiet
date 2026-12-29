package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/thomaschiari/quiet/internal/preview"
)

const updateStage = state + "/update-staged"
const maintenanceGuard = "/private/var/run/local.quiet.maintenance"

func checkTrusted(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() || info.Mode().Perm()&0022 != 0 {
		return fmt.Errorf("unsafe ownership or permissions: %s", path)
	}
	if directory {
		if !info.IsDir() {
			return fmt.Errorf("expected real directory: %s", path)
		}
	} else if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("expected regular executable: %s", path)
	}
	return nil
}

func checkBundle(dir string) error {
	if err := checkTrusted(dir, true); err != nil {
		return err
	}
	for _, app := range []string{"quiet", "quietly", "quietd", "quiet-admin"} {
		if err := checkTrusted(filepath.Join(dir, app), false); err != nil {
			return err
		}
	}
	return nil
}

// Only the fixed system directories may be exchanged by the admin command.
// The swap itself is one filesystem operation; there is never a missing bin
// path, including if the script is interrupted in the middle of the syscall.
func swapUpdateBundles() error {
	for _, dir := range []string{preview.SystemDir, state, updateStage, maintenanceGuard} {
		if err := checkTrusted(dir, true); err != nil {
			return err
		}
	}
	return swapBundles(preview.SystemDir+"/bin", updateStage+"/bin")
}

func swapBundles(live, staged string) error {
	if live == staged {
		return errors.New("update bundles must be distinct")
	}
	if err := checkBundle(live); err != nil {
		return err
	}
	if err := checkBundle(staged); err != nil {
		return err
	}
	return exchangeDirectories(live, staged)
}
