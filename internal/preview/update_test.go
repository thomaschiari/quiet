package preview

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/thomaschiari/quiet/internal/hosts"
	"github.com/thomaschiari/quiet/internal/policy"
)

func TestCompatibleUpdateKeepsPolicyAndClock(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "quiet.db")
	path := filepath.Join(dir, "hosts")
	if err := os.WriteFile(path, []byte("127.0.0.1 localhost\n"), 0644); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 12, 29, 13, 59, 0, 0, time.UTC)
	wall := start
	now := func() time.Time { return wall }
	ticks := int64(time.Hour)
	sample := func() (string, int64, error) { return "boot", ticks, nil }
	s, err := Open(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.protect(sample); err != nil {
		t.Fatal(err)
	}
	s.Attach(&hosts.Engine{Path: path})
	run := func(op policy.Request) Reply {
		t.Helper()
		out := s.Run(op)
		if out.Code != 0 || !out.ClockProtected {
			t.Fatal(out)
		}
		return out
	}
	for _, req := range []policy.Request{
		{Op: "create", Kind: "always", Name: "permanent", Domains: []string{"example.org"}, Enable: true},
		{Op: "create", Kind: "always", Name: "pending", Domains: []string{"example.net"}, Enable: true},
		{Op: "request-change", Name: "pending", Change: "disable"},
		{Op: "create", Kind: "manual", Name: "timer", Domains: []string{"example.com"}, Enable: true},
		{Op: "start", Name: "timer", Duration: "5m"},
		{Op: "create", Kind: "recurring", Name: "weekly", Domains: []string{"weekly.example"}, Enable: true, From: "14:00", To: "16:00", Days: "daily", Zone: "UTC"},
	} {
		run(req)
	}
	before := run(policy.Request{Op: "status"})
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	originalDB, originalHosts := read(db), read(path)
	// Candidate inspection runs while the installed daemon still serves.
	candidate, err := OpenExisting(db, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = candidate.prepareCompatibleUpdate(sample); err != nil {
		t.Fatal(err)
	}
	check := candidate.Run(policy.Request{Op: "status"})
	candidate.Close()
	if check.Code != 0 || !check.ClockProtected || !check.Now.Equal(before.Now) {
		t.Fatal(check)
	}
	if !bytes.Equal(read(db), originalDB) || !bytes.Equal(read(path), originalHosts) {
		t.Fatal("preflight modified database or hosts")
	}
	// The clock advances during restart, even if wall time is changed.
	s.Close()
	ticks += int64(2 * time.Minute)
	wall = wall.Add(72 * time.Hour)
	s, err = OpenExisting(db, now)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.protect(sample); err != nil {
		t.Fatal(err)
	}
	s.Attach(&hosts.Engine{Path: path})
	after := run(policy.Request{Op: "tick"})
	if after.States["permanent"] != "LOCKED" || after.States["pending"] != "CHANGE_PENDING" ||
		after.States["timer"] != "LOCKED" || after.States["weekly"] != "LOCKED" ||
		!after.Sessions["timer"].Until.Equal(before.Sessions["timer"].Until) ||
		!after.Sessions["pending"].Pending.Due.Equal(before.Sessions["pending"].Pending.Due) {
		t.Fatal(after)
	}
	if out := s.Run(policy.Request{Op: "delete", Name: "permanent"}); out.Code != 3 {
		t.Fatal("permanent lock weakened", out)
	}
	ticks += int64(3 * time.Minute)
	if out := run(policy.Request{Op: "tick"}); out.States["timer"] != "INACTIVE" || out.States["permanent"] != "LOCKED" {
		t.Fatal(out)
	}
}

func TestCompatibleUpdateRejectsUnknownState(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "quiet.db"), time.Now)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	sample := func() (string, int64, error) { return "boot", 10, nil }
	if err = s.protect(sample); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		"PRAGMA user_version=1",
		"PRAGMA user_version=0; UPDATE snapshot SET data='{\"focus\":{\"FutureField\":true}}'",
	} {
		if _, err = s.db.Exec(sql); err != nil {
			t.Fatal(err)
		}
		if err = s.prepareCompatibleUpdate(sample); err == nil {
			t.Fatal("incompatible state accepted")
		}
	}
}
