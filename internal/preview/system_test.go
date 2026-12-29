package preview

import (
	"bytes"
	"github.com/thomaschiari/quiet/internal/hosts"
	"github.com/thomaschiari/quiet/internal/policy"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSystemLifecycle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hosts")
	db := filepath.Join(dir, "quiet.db")
	now := time.Now()
	clock := func() time.Time { return now }
	original := []byte("127.0.0.1 localhost\n")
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
	write(original)
	if _, e := OpenExisting(db, clock); e == nil {
		t.Fatal("missing DB recreated")
	}
	s, e := Open(db, clock)
	if e != nil {
		t.Fatal(e)
	}
	engine := &hosts.Engine{Path: path}
	s.Attach(engine)
	run := func(r policy.Request) Reply {
		t.Helper()
		v := s.Run(r)
		if v.Code != 0 || v.Engine != "HEALTHY" {
			t.Fatal(r, v)
		}
		return v
	}
	for _, n := range []string{"first", "second"} {
		run(policy.Request{Op: "create", Kind: "manual", Name: n})
		run(policy.Request{Op: "add", Name: n, Domains: []string{"instagram.com", n + ".example"}})
		run(policy.Request{Op: "enable", Name: n})
	}
	conflict := []byte("127.0.0.1 localhost instagram.com\n")
	write(conflict)
	v := s.Run(policy.Request{Op: "start", Name: "first", Duration: "5m"})
	if v.Code != 7 || v.Engine != "DEGRADED" || v.States["first"] != "LOCKED" || !bytes.Equal(read(), conflict) {
		t.Fatal(v)
	}
	write(original)
	if s.Run(policy.Request{Op: "doctor"}).Code != 7 || !bytes.Equal(read(), original) {
		t.Fatal("doctor mutated hosts")
	}
	run(policy.Request{Op: "tick"})
	run(policy.Request{Op: "start", Name: "second", Duration: "10m"})
	if s.Run(policy.Request{Op: "delete", Name: "second"}).Code != 3 {
		t.Fatal("unlocked")
	}
	s.Close()
	write(original)
	s, e = OpenExisting(db, clock)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.Attach(engine)
	if len(run(policy.Request{Op: "tick"}).Verified) != 33 {
		t.Fatal("restart")
	}
	now = now.Add(5 * time.Minute)
	v = run(policy.Request{Op: "tick"})
	if len(v.Verified) != 22 || bytes.Contains(read(), []byte("first.example")) || !bytes.Contains(read(), []byte("www.instagram.com")) {
		t.Fatal(v)
	}
	now = now.Add(5 * time.Minute)
	run(policy.Request{Op: "tick"})
	if !bytes.Equal(read(), original) {
		t.Fatal("stale hosts")
	}
}
