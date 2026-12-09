package main

import (
	"bytes"
	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
	"strings"
	"testing"
	"time"
)

func TestStatus(t *testing.T) {
	now := time.Date(2026, 12, 9, 13, 5, 0, 0, time.UTC)
	sessions := policy.State{}
	for _, r := range []policy.Request{
		{Op: "create", Name: "afternoons", Kind: "recurring", Days: "daily", From: "2pm", To: "4pm", Zone: "UTC", Domains: []string{"example.org"}, Enable: true},
		{Op: "create", Name: "focus", Kind: "manual", Domains: []string{"example.com"}, Enable: true},
		{Op: "start", Name: "focus", Duration: "5m"},
	} {
		if e := sessions.Apply(r, now); e != nil {
			t.Fatal(e)
		}
	}
	out := preview.Reply{Sessions: sessions, Now: now, States: map[string]string{"afternoons": "INACTIVE", "focus": "LOCKED"}, Engine: "HEALTHY", Verified: []string{"example.com"}}
	var b bytes.Buffer
	render(&b, &b, out, policy.Request{Op: "status"}, true, "quietly")
	t.Log(b.String())
	for _, part := range []string{"Starts Today 14:00 UTC", "5m 00s left", "1 verified"} {
		if !strings.Contains(b.String(), part) {
			t.Fatal(part)
		}
	}
	if strings.Contains(b.String(), "\033") {
		t.Fatal("ANSI in pipe")
	}
}
