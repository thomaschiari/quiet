package main

import (
	"bytes"
	"encoding/json"
	"github.com/thomaschiari/quiet/internal/preview"
	"strings"
	"os"
	"testing"
	"time"
)

func TestProtocol(t *testing.T) {
	s, e := preview.Open(":memory:", time.Now)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	send := func(body string, code int) {
		t.Helper()
		var b bytes.Buffer
		exchange(strings.NewReader(body), &b, s)
		var r preview.Reply
		if json.Unmarshal(b.Bytes(), &r) != nil || r.Code != code || r.Engine != "UNAVAILABLE" || r.DaemonPID != os.Getpid() || r.DaemonBuildID != preview.BuildID {
			t.Fatal(b.String())
		}
	}
	for _, bad := range []string{`{"Op":"status","force":true}`, `{"Op":"status"}{}`, `{"Op":"override","Name":"a"}`, strings.Repeat(" ", 65536) + `{"Op":"status"}`} {
		send(bad, 2)
	}
	send(`{"Op":"create","Name":"a","Kind":"always"}`, 0)
	send(`{"Op":"add","Name":"a","Domains":["x.com"]}`, 0)
	send(`{"Op":"enable","Name":"a"}`, 0)
	send(`{"Op":"remove","Name":"a","Domains":["x.com"]}`, 3)
}
