package hosts

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFlushOnReconcile(t *testing.T) {
	base := []byte("127.0.0.1 localhost\n")
	path := filepath.Join(t.TempDir(), "hosts")
	write := func(b []byte) {
		t.Helper()
		if err := os.WriteFile(path, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	write(base)
	calls := 0
	fail := false
	h := &Engine{Path: path, flushPending: true, flushDNS: func() error {
		calls++
		if fail {
			return errors.New("simulated cache failure")
		}
		return nil
	}}
	check := func(domains []string, apply bool, wantCalls int, wantStatus string, wantErr bool) {
		t.Helper()
		names, err := h.Sync(domains, apply)
		state, _, last := h.DNSCacheStatus()
		if calls != wantCalls || state != wantStatus || (err != nil) != wantErr {
			t.Fatalf("calls=%d status=%s names=%v err=%v", calls, state, names, err)
		}
		if state == "FLUSHED" && last.IsZero() {
			t.Fatal("missing flush timestamp")
		}
		if state == "FAILED" && names == nil {
			t.Fatal("verified names lost after cache failure")
		}
	}
	check(nil, false, 0, "PENDING", false)
	check(nil, true, 1, "FLUSHED", false) // restart
	domains := []string{"example.org"}
	check(domains, true, 2, "FLUSHED", false)
	check(domains, true, 2, "FLUSHED", false)
	check(domains, false, 2, "FLUSHED", false)
	write(base) // external deletion; verify-only must not repair or flush
	check(domains, false, 2, "FLUSHED", true)
	check(domains, true, 3, "FLUSHED", false)
	fail = true
	check(nil, true, 4, "FAILED", true) // expiry/removal
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, base) {
		t.Fatal("failed flush must not undo verified hosts change", err)
	}
	check(nil, false, 4, "FAILED", true)
	fail = false
	check(nil, true, 5, "FLUSHED", false) // retry even with no hosts change
	check(nil, true, 5, "FLUSHED", false)
	write(append(bytes.Clone(base), []byte("192.0.2.1 www.example.org\n")...))
	check(domains, true, 5, "FLUSHED", true) // conflict: no flush
}

func TestFlushCommands(t *testing.T) {
	var calls []string
	err := flushDNSCommands(context.Background(), func(_ context.Context, path string, args ...string) error {
		calls = append(calls, path+" "+strings.Join(args, " "))
		if len(calls) == 1 {
			return errors.New("failed")
		}
		return nil
	})
	want := []string{
		"/usr/bin/dscacheutil -flushcache",
		"/usr/bin/killall -HUP mDNSResponder",
	}
	if err == nil || !reflect.DeepEqual(calls, want) {
		t.Fatal(calls, err)
	}
}
