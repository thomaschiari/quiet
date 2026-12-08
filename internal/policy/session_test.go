package policy

import (
	"slices"
	"testing"
	"time"
)

func TestDuration(t *testing.T) {
	for raw, want := range map[string]time.Duration{"30m": 30 * time.Minute, "1h30m": 90 * time.Minute, "7d": 168 * time.Hour, "24h": 24 * time.Hour} {
		if got, e := duration(raw); e != nil || got != want {
			t.Fatal(raw, got, e)
		}
	}
	for _, raw := range []string{"", "0m", "-1h", "1h1h", "1.5h", "60", "9999999999999999999d", "1m2h"} {
		if _, e := duration(raw); e == nil {
			t.Fatal(raw)
		}
	}
}
func TestDomains(t *testing.T) {
	if !Matches("WWW.Bücher.de.", "xn--bcher-kva.de") || Matches("notexample.org", "example.org") {
		t.Fatal("label boundary or IDNA")
	}
	for _, s := range []string{"*.example.org", "127.0.0.1", "https://example.org", "foo..com", "a.com:80", "a.com\nlocalhost"} {
		if _, e := domain(s); e == nil {
			t.Fatal(s)
		}
	}
}
func TestWindows(t *testing.T) {
	db := State{}
	now := time.Now()
	for _, r := range []Request{
		{Op: "create", Name: "x", Kind: "recurring", Zone: "America/New_York", Days: "sat", From: "22:00", To: "02:00"},
		{Op: "schedule-add", Name: "x", Days: "sun", From: "02:00", To: "04:00"},
		{Op: "add", Name: "x", Domains: []string{"x.com"}}, {Op: "enable", Name: "x"},
	} {
		if e := db.Apply(r, now); e != nil {
			t.Fatal(e)
		}
	}
	for instant, want := range map[string]bool{"2026-11-01T05:30:00Z": true, "2026-11-01T06:30:00Z": true, "2026-11-01T07:00:00Z": true, "2026-11-01T09:00:00Z": false, "2026-03-08T07:00:00Z": true, "2026-03-08T08:00:00Z": false} {
		at, e := time.Parse(time.RFC3339, instant)
		if e != nil || db["x"].active(at) != want {
			t.Fatal(instant)
		}
		if want && db.Apply(Request{Op: "disable", Name: "x"}, at) != Locked {
			t.Fatal("unlocked")
		}
	}
}
func TestUnionAndCooldown(t *testing.T) {
	now := time.Now()
	db := State{}
	run := func(r Request) {
		t.Helper()
		if e := db.Apply(r, now); e != nil {
			t.Fatal(r, e)
		}
	}
	for n, k := range map[string]string{"a": "always", "b": "manual"} {
		run(Request{Op: "create", Name: n, Kind: k})
		run(Request{Op: "add", Name: n, Domains: []string{"shared.org", n + ".org"}})
		run(Request{Op: "enable", Name: n})
	}
	run(Request{Op: "start", Name: "b", Duration: "1h"})
	run(Request{Op: "extend", Name: "b", Duration: "30m"})
	if len(db.Union(now.Add(time.Hour))) != 3 || !slices.Equal(db.Union(now.Add(90*time.Minute)), []string{"a.org", "shared.org"}) {
		t.Fatal("union")
	}
	run(Request{Op: "request-change", Name: "a", Change: "delete"})
	now = now.Add(47 * time.Hour)
	run(Request{Op: "request-change", Name: "a", Change: "remove", Domains: []string{"shared.org"}})
	if db.Advance(now.Add(47*time.Hour)) || db["a"].Status(now) != "CHANGE_PENDING" {
		t.Fatal("early change")
	}
	for _, op := range []string{"disable", "delete", "add", "remove", "create", "start", "extend", "schedule-add"} {
		if db.Apply(Request{Op: op, Name: "a"}, now) == nil {
			t.Fatal(op)
		}
	}
	db.Advance(now.Add(48 * time.Hour))
	if !slices.Equal(db.Union(now), []string{"a.org"}) {
		t.Fatal(db)
	}
	run(Request{Op: "request-change", Name: "a", Change: "disable"})
	run(Request{Op: "cancel-change", Name: "a"})
	if db.Advance(now.Add(50 * time.Hour)) {
		t.Fatal("cancel failed")
	}
}
