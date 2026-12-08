package hosts

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"syscall"
)

func Read(path string) (os.FileInfo, []byte, error) {
	info, e := os.Lstat(path)
	if e != nil {
		return nil, nil, e
	}
	stat := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || stat.Nlink != 1 || int(stat.Uid) != os.Geteuid() || info.Mode().Perm()&0022 != 0 || info.Size() > 4<<20 {
		return nil, nil, errors.New("unexpected hosts ownership, permissions, type or size")
	}
	data, e := os.ReadFile(path)
	return info, data, e
}

func Rewrite(path string, edit func([]byte) ([]byte, error)) error {
	info, before, e := Read(path)
	if e != nil {
		return e
	}
	after, e := edit(before)
	if e != nil || bytes.Equal(before, after) {
		return e
	}
	// Stage on the same filesystem. Preserve permissions and macOS metadata.
	tmp, e := os.CreateTemp(filepath.Dir(path), ".quiet-stage-*")
	if e != nil {
		return e
	}
	name := tmp.Name()
	defer os.Remove(name)
	if e = tmp.Close(); e != nil {
		return e
	}
	cp := exec.Command("/bin/cp", "-p", path, name)
	cp.Env = []string{"PATH=/usr/bin:/bin"}
	if e = cp.Run(); e != nil {
		return fmt.Errorf("copy metadata: %w", e)
	}
	f, e := os.OpenFile(name, os.O_WRONLY|os.O_TRUNC, 0)
	if e != nil {
		return e
	}
	_, e = f.Write(after)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	staged, b, e := Read(name)
	if e != nil || !bytes.Equal(b, after) || staged.Mode() != info.Mode() || staged.Sys().(*syscall.Stat_t).Gid != info.Sys().(*syscall.Stat_t).Gid {
		return errors.New("staged hosts verification failed")
	}
	current, data, e := Read(path)
	if e != nil || !os.SameFile(info, current) || !bytes.Equal(before, data) || info.Mode() != current.Mode() {
		return errors.New("hosts changed during staging; refusing replacement")
	}
	return os.Rename(name, path)
}
