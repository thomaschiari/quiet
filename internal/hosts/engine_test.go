package hosts

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestManagedRecords(t *testing.T) {
	base := []byte("127.0.0.1 localhost\n# keep this comment\n")
	path := filepath.Join(t.TempDir(), "hosts")
	write := func(b []byte) {
		t.Helper()
		if e := os.WriteFile(path, b, 0644); e != nil {
			t.Fatal(e)
		}
	}
	read := func() []byte {
		t.Helper()
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	write(base)
	h := Engine{Path: path}
	domains := []string{"youtube.com", "instagram.com", "www.instagram.com"}
	names, e := h.Sync(domains, true)
	if e != nil || len(names) != 23 {
		t.Fatal(names, e)
	}
	orig := read()
	first, _ := os.Stat(path)
	if _, e = h.Sync(domains, true); e != nil {
		t.Fatal(e)
	}
	second, _ := os.Stat(path)
	if !os.SameFile(first, second) {
		t.Fatal("unnecessary rewrite")
	}
	extra := []byte("192.0.2.1 local.example.org\n")
	write(append(orig, extra...))
	if _, e = h.Sync(nil, true); e != nil || !bytes.Equal(read(), append(base, extra...)) {
		t.Fatal(e, string(read()))
	}
	for _, bad := range []string{"0.0.0.0 test.org # quiet-managed-v1 edited\n", "127.0.0.1 alias WWW.INSTAGRAM.COM.\n"} {
		b := append(bytes.Clone(base), bad...)
		write(b)
		if _, e = h.Sync(domains, true); e == nil || !bytes.Equal(read(), b) {
			t.Fatal(bad)
		}
	}
	for _, d := range []string{"*.com", "a.com\n::1 bad", "127.0.0.1", "-a.org", "a.org #comment"} {
		if _, e := Names([]string{d}); e == nil {
			t.Fatal(d)
		}
	}
}

func TestCommonSubdomains(t *testing.T) {
	input := []string{"example.com", "www.example.com", "specific.example.net", "example.co.uk", "co.uk", "github.io", "project.github.io", "youtube.com"}
	got, err := Names(input)
	if err != nil {
		t.Fatal(err)
	}
	has := func(name string) bool {
		for _, n := range got {
			if n == name {
				return true
			}
		}
		return false
	}
	for _, name := range []string{"example.com", "www.example.com", "m.example.com", "app.example.com", "api.example.com", "about.example.com", "specific.example.net", "www.example.co.uk", "co.uk", "github.io", "www.project.github.io", "youtu.be"} {
		if !has(name) {
			t.Errorf("missing %s", name)
		}
	}
	for _, name := range []string{"www.www.example.com", "example.net", "www.specific.example.net", "www.co.uk", "www.github.io", "other.github.io", "www.youtu.be"} {
		if has(name) {
			t.Errorf("unexpected %s", name)
		}
	}
}

func TestCheckPlanAllowsOlderCompatibleRulesWithoutWriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts")
	old := []byte("127.0.0.1 localhost\n0.0.0.0 example.org # quiet-managed-v1\n:: example.org # quiet-managed-v1\n")
	if err := os.WriteFile(path, old, 0644); err != nil {
		t.Fatal(err)
	}
	h := Engine{Path: path, flushDNS: func() error {
		t.Fatal("preflight flushed DNS")
		return nil
	}}
	if err := h.CheckPlan([]string{"example.org"}); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || !bytes.Equal(b, old) {
		t.Fatal("preflight changed hosts", err)
	}
	if err := os.WriteFile(path, append(bytes.Clone(old), []byte("192.0.2.1 www.example.org\n")...), 0644); err != nil {
		t.Fatal(err)
	}
	if err := h.CheckPlan([]string{"example.org"}); err == nil {
		t.Fatal("conflicting candidate rule accepted")
	}
}
