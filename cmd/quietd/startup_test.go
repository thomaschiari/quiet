package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdateStartupLog(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "state")
	bin := filepath.Join(root, "bin")
	stage := filepath.Join(state, "update-staged")
	for _, dir := range []string{bin, state, stage} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(stage, "startup.log")
	stop := beginUpdateStartupLog(state)
	stop()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("normal startup must not create an update log")
	}
	if err := os.WriteFile(filepath.Join(bin, ".quiet-update-candidate"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	stop = beginUpdateStartupLog(state)
	log.Print("test initial reconciliation")
	stop()
	b, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(b), "test initial reconciliation") {
		t.Fatal(string(b), err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("startup log not private", err)
	}
	stop = beginUpdateStartupLog(state)
	log.Print("test later startup")
	stop()
	b, err = os.ReadFile(path)
	if err != nil || strings.Contains(string(b), "test initial reconciliation") || !strings.Contains(string(b), "test later startup") {
		t.Fatal("startup log should capture only latest attempt", string(b), err)
	}
}
