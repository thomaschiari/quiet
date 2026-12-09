package preview

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/thomaschiari/quiet/internal/policy"
)

func TestProtectedTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	start := time.Date(2026, 12, 9, 14, 0, 0, 0, time.UTC)
	wall := start
	now := func() time.Time { return wall }
	boot := "a"
	ticks := int64(time.Hour)
	sample := func() (string, int64, error) { return boot, ticks, nil }
	s, e := Open(path, now)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	restart := func() {
		s.Close()
		var err error
		s, err = OpenExisting(path, now)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.protect(sample); err != nil {
			t.Fatal(err)
		}
	}
	if e = s.protect(sample); e != nil {
		t.Fatal(e)
	}
	run := func(r policy.Request) Reply {
		t.Helper()
		out := s.Run(r)
		if out.Code != 0 || !out.ClockProtected {
			t.Fatal(out)
		}
		return out
	}
	for _, kind := range []string{"manual", "always", "recurring"} {
		r := policy.Request{Op: "create", Kind: kind, Name: kind, Enable: true, Domains: []string{"example.org"}}
		if kind == "recurring" {
			r.From = "2pm"
			r.To = "4pm"
			r.Days = "daily"
			r.Zone = "UTC"
		}
		run(r)
	}
	run(policy.Request{Op: "start", Name: "manual", Duration: "5m"})
	run(policy.Request{Op: "request-change", Name: "always", Change: "delete"})
	wall = start.Add(72 * time.Hour)
	ticks += int64(time.Minute)
	restart()
	tick := policy.Request{Op: "tick"}
	v := run(tick)
	if v.States["manual"] != "LOCKED" || v.States["recurring"] != "LOCKED" || v.States["always"] != "CHANGE_PENDING" || v.ClockSkewSeconds != 259140 {
		t.Fatal(v)
	}
	if s.Run(policy.Request{Op: "disable", Name: "manual"}).Code != 3 {
		t.Fatal("wall jump bypass")
	}
	wall = start.Add(-48 * time.Hour)
	ticks += int64(4 * time.Minute)
	if run(tick).States["manual"] != "INACTIVE" {
		t.Fatal("backward jump extended lock")
	}
	ticks += int64(48 * time.Hour)
	if len(run(tick).Sessions) != 2 {
		t.Fatal("cooldown did not expire")
	}
	ticks = 0
	if s.Run(tick).Code == 0 {
		t.Fatal("regressed elapsed clock accepted")
	}
	boot = "b"
	wall = start.Add(73 * time.Hour)
	restart()
	if !run(tick).Now.Equal(wall) {
		t.Fatal("new boot failed to reanchor")
	}
}
