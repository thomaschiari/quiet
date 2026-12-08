package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const marker = "quiet-trial-v1"
const hosts = "/private/etc/hosts"

var names = []string{
	"instagram.com", "www.instagram.com", "m.instagram.com",
	"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be",
}

func block() []byte {
	var b strings.Builder
	fmt.Fprintln(&b, "# BEGIN", marker)
	for _, name := range names {
		fmt.Fprintln(&b, "0.0.0.0", name)
		fmt.Fprintln(&b, "::", name)
	}
	fmt.Fprintln(&b, "# END", marker)
	return []byte(b.String())
}

// Reject ambiguous ownership. In particular, never delete a range between
// markers if someone has inserted an unrelated line inside the range.
func edit(original []byte, remove bool) ([]byte, error) {
	part := block()
	count := bytes.Count(original, []byte(marker))
	if count != 0 {
		if count != 2 || !bytes.Contains(original, part) || !bytes.HasPrefix(original, part) && !bytes.Contains(original, append([]byte{'\n'}, part...)) {
			return nil, errors.New("unexpected trial markers; inspect hosts manually")
		}
		if !remove {
			return nil, errors.New("trial already present")
		}
		return bytes.Replace(original, part, nil, 1), nil
	}
	if remove {
		return original, nil
	}
	if len(original) == 0 || original[len(original)-1] != '\n' {
		return nil, errors.New("expected a nonempty newline-terminated hosts file")
	}
	for _, line := range strings.Split(string(original), "\n") {
		text, _, _ := strings.Cut(line, "#")
		for _, word := range strings.Fields(text) {
			for _, name := range names {
				if strings.EqualFold(strings.TrimSuffix(word, "."), name) {
					return nil, fmt.Errorf("existing mapping for %s", name)
				}
			}
		}
	}
	return append(bytes.Clone(original), part...), nil
}

func read(path string) (os.FileInfo, []byte, error) {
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

func update(path string, remove bool) error {
	info, before, e := read(path)
	if e != nil {
		return e
	}
	after, e := edit(before, remove)
	if e != nil || bytes.Equal(before, after) {
		return e
	}
	// Stage on the same filesystem. Preserve permissions and macOS metadata.
	tmp, e := os.CreateTemp(filepath.Dir(path), ".quiet-trial-*")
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
	staged, b, e := read(name)
	if e != nil || !bytes.Equal(b, after) || staged.Mode() != info.Mode() || staged.Sys().(*syscall.Stat_t).Gid != info.Sys().(*syscall.Stat_t).Gid {
		return errors.New("staged hosts verification failed")
	}
	current, data, e := read(path)
	if e != nil || !os.SameFile(info, current) || !bytes.Equal(before, data) || info.Mode() != current.Mode() {
		return errors.New("hosts changed during staging; refusing replacement")
	}
	return os.Rename(name, path)
}
