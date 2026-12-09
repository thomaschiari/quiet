package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts")
	base := []byte("127.0.0.1 localhost\n# instagram.com\n::1 localhost\n")
	extra := []byte("192.0.2.3 staging.example.org\n")
	if e := os.WriteFile(path, base, 0640); e != nil {
		t.Fatal(e)
	}
	if e := update(path, false); e != nil {
		t.Fatal(e)
	}
	if e := update(path, false); e == nil {
		t.Fatal("duplicate allowed")
	}
	_, got, e := read(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range names {
		for _, ip := range []string{"0.0.0.0", "::"} {
			if !bytes.Contains(got, []byte(ip+" "+n+"\n")) {
				t.Fatal(n, ip)
			}
		}
	}
	if e = os.WriteFile(path, append(got, extra...), 0640); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e = update(path, true); e != nil {
			t.Fatal(e)
		}
	}
	info, got, e := read(path)
	if e != nil || info.Mode().Perm() != 0640 || !bytes.Equal(got, append(base, extra...)) {
		t.Fatal(string(got), e)
	}
}

func TestRejectConflicts(t *testing.T) {
	for _, b := range []string{"", "no newline", "127.0.0.1 dev WWW.Instagram.COM.\n", "# BEGIN quiet-trial-v1\n", string(block()) + string(block()), "prefix" + string(block())} {
		if _, e := edit([]byte(b), false); e == nil {
			t.Fatal(b)
		}
	}
	for _, b := range []string{string(block()) + string(block()), "prefix" + string(block()), "# END quiet-trial-v1\n", string(bytes.Replace(block(), []byte(":: "), []byte("::1 unrelated\n:: "), 1))} {
		if _, e := edit([]byte(b), true); e == nil {
			t.Fatal("unsafe recovery", b)
		}
	}
}

func TestRejectSymlink(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "hosts")
	if e := os.WriteFile(p, []byte("127.0.0.1 localhost\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(p, p+"-link"); e != nil {
		t.Fatal(e)
	}
	if update(p+"-link", false) == nil {
		t.Fatal("followed symlink")
	}
}

func TestCleanup(t *testing.T) {
	for _, interrupted := range []bool{false, true} {
		path := filepath.Join(t.TempDir(), "hosts")
		base := []byte("127.0.0.1 localhost\n")
		if e := os.WriteFile(path, base, 0644); e != nil {
			t.Fatal(e)
		}
		stop := make(chan os.Signal, 1)
		d := time.Millisecond
		if interrupted {
			stop <- os.Interrupt
			d = time.Second
		}
		if e := trial(path, d, stop); e != nil {
			t.Fatal(e)
		}
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, base) {
			t.Fatal(string(got), e)
		}
	}
}
