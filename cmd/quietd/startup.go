package main

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"syscall"
)

// launchd need not route stderr to a useful log. While a candidate is
// installed, capture only the latest startup attempt in the private staging
// directory. Never log browsing activity, and close the file before serving
// clients so routine daemon logs cannot grow it.
func beginUpdateStartupLog(state string) func() {
	noop := func() {}
	marker := filepath.Join(filepath.Dir(state), "bin", ".quiet-update-candidate")
	info, err := os.Lstat(marker)
	if err != nil || !info.Mode().IsRegular() || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() || info.Mode().Perm()&0022 != 0 {
		return noop
	}
	stage := filepath.Join(state, "update-staged")
	info, err = os.Lstat(stage)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		return noop
	}
	file, err := os.OpenFile(filepath.Join(stage, "startup.log"), os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return noop
	}
	log.SetOutput(io.MultiWriter(os.Stderr, file))
	return func() {
		log.SetOutput(os.Stderr)
		file.Close()
	}
}
