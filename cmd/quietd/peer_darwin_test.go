package main

import (
	"net"
	"os"
	"testing"
)

func TestDarwinPeer(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "quiet-peer-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	a := &net.UnixAddr{Name: dir + "/sock", Net: "unix"}
	l, e := net.ListenUnix("unix", a)
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	c, e := net.DialUnix("unix", nil, a)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	peer, e := l.AcceptUnix()
	if e != nil {
		t.Fatal(e)
	}
	defer peer.Close()
	if !authorized(peer, os.Geteuid()) || authorized(peer, os.Geteuid()+1) {
		t.Fatal("peer authorization failed")
	}
}
