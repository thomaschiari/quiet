package main

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/thomaschiari/quiet/internal/preview"
)

func TestBundleExchange(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("atomic directory exchange is macOS-specific")
	}
	dir := t.TempDir()
	live := filepath.Join(dir, "live")
	stage := filepath.Join(dir, "stage")
	makeBundle := func(path, content string) {
		t.Helper()
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
		for _, app := range []string{"quiet", "quietly", "quietd", "quiet-admin"} {
			if err := os.WriteFile(filepath.Join(path, app), []byte(content), 0755); err != nil {
				t.Fatal(err)
			}
		}
	}
	makeBundle(live, "old")
	makeBundle(stage, "new")
	verify := func(path, content string) {
		t.Helper()
		for _, app := range []string{"quiet", "quietly", "quietd", "quiet-admin"} {
			b, err := os.ReadFile(filepath.Join(path, app))
			if err != nil || string(b) != content {
				t.Fatalf("%s: %q %v", app, b, err)
			}
		}
	}
	if err := swapBundles(live, stage); err != nil {
		t.Fatal(err)
	}
	verify(live, "new")
	verify(stage, "old")
	if err := swapBundles(live, stage); err != nil {
		t.Fatal(err)
	}
	verify(live, "old")
	verify(stage, "new")
	// An incomplete or symlinked bundle must not be published.
	if err := os.Remove(filepath.Join(stage, "quietd")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(live, "quietd"), filepath.Join(stage, "quietd")); err != nil {
		t.Fatal(err)
	}
	if err := swapBundles(live, stage); err == nil {
		t.Fatal("unsafe bundle exchanged")
	}
	verify(live, "old")
}

func TestUpdateDoesNotAuthorizeRemoval(t *testing.T) {
	for _, state := range []string{"LOCKED", "CHANGE_PENDING"} {
		r := preview.Reply{ClockProtected: true, States: map[string]string{"focus": state}}
		if err := validateMaintenance("update-check", r, io.Discard); err != nil {
			t.Fatal(err)
		}
		for _, op := range []string{"check", "remove", "offline"} {
			if err := validateMaintenance(op, r, io.Discard); err == nil {
				t.Fatal("active lock permitted", op)
			}
		}
	}
	for _, r := range []preview.Reply{
		{ClockProtected: false},
		{ClockProtected: true, Code: 1, Error: "damaged snapshot"},
	} {
		if err := validateMaintenance("update-check", r, io.Discard); err == nil {
			t.Fatal("invalid state permitted")
		}
	}
}
