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
	h := Engine{path}
	domains := []string{"youtube.com", "instagram.com", "www.instagram.com"}
	names, e := h.Sync(domains, true)
	if e != nil || len(names) != 7 {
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
