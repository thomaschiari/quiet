package preview

import (
	"github.com/thomaschiari/quiet/internal/policy"
	"path/filepath"
	"testing"
	"time"
)

func TestSerializationAndRestart(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "state.db")
	open := func() *Store {
		s, e := Open(path, func() time.Time { return now })
		if e != nil {
			t.Fatal(e)
		}
		return s
	}
	s := open()
	for n, k := range map[string]string{"x": "manual", "y": "always"} {
		for _, r := range []policy.Request{{Op: "create", Name: n, Kind: k}, {Op: "add", Name: n, Domains: []string{"example.com"}}, {Op: "enable", Name: n}} {
			if v := s.Run(r); v.Code != 0 {
				t.Fatal(v)
			}
		}
	}
	ch := make(chan int, 32)
	for range 32 {
		go func() { ch <- s.Run(policy.Request{Op: "start", Name: "x", Duration: "7d"}).Code }()
	}
	wins := 0
	for range 32 {
		switch c := <-ch; c {
		case 0:
			wins++
		case 3:
		default:
			t.Fatal(c)
		}
	}
	if wins != 1 {
		t.Fatal(wins)
	}
	if s.Run(policy.Request{Op: "request-change", Name: "y", Change: "delete"}).Code != 0 {
		t.Fatal("request")
	}
	s.Close()
	s = open()
	defer s.Close()
	if s.Run(policy.Request{Op: "delete", Name: "x"}).Code != 3 {
		t.Fatal("delete")
	}
	now = now.Add(48 * time.Hour)
	v := s.Run(policy.Request{Op: "status"})
	if v.Engine != "UNAVAILABLE" || len(v.Sessions) != 1 || v.States["x"] != "LOCKED" || len(v.Desired) != 1 {
		t.Fatal(v)
	}
}
