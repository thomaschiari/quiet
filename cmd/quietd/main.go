package main

import (
	"bytes"
	"encoding/json"
	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func serve(c net.Conn, s *preview.Store) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	exchange(c, c, s)
}

func exchange(in io.Reader, out io.Writer, s *preview.Store) {
	data, e := io.ReadAll(io.LimitReader(in, 65537))
	reply := preview.Reply{Engine: "UNAVAILABLE", Code: 2, Error: "invalid or oversized request"}
	var r policy.Request
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if e == nil && len(data) <= 65536 && dec.Decode(&r) == nil && dec.Decode(new(any)) == io.EOF && r.Op != "" {
		reply = s.Run(r)
	}
	json.NewEncoder(out).Encode(reply)
}
func main() {
	if os.Geteuid() == 0 {
		log.Fatal("never run preview as root")
	}
	dir, e := preview.Directory()
	if e != nil {
		log.Fatal(e)
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		log.Fatal(e)
	}
	info, e := os.Lstat(dir)
	if e != nil || !info.IsDir() || info.Mode().Perm() != 0700 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		log.Fatal("expected private preview directory owned by current user")
	}
	lock, e := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil || syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		log.Fatal("cannot acquire preview lock")
	}
	defer lock.Close()
	s, e := preview.Open(filepath.Join(dir, "quiet.db"), time.Now)
	if e != nil {
		log.Fatal(e)
	}
	defer s.Close()
	sock := filepath.Join(dir, "quiet.sock")
	if e = os.Remove(sock); e != nil && !os.IsNotExist(e) {
		log.Fatal(e)
	}
	l, e := net.Listen("unix", sock)
	if e != nil {
		log.Fatal(e)
	}
	defer l.Close()
	log.Print("preview only — network enforcement unavailable")
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if r := s.Run(policy.Request{Op: "tick"}); r.Code != 0 {
				log.Print(r.Error)
			}
		}
	}()
	slots := make(chan struct{}, 16)
	for {
		c, e := l.Accept()
		if e != nil {
			log.Fatal(e)
		}
		slots <- struct{}{}
		go func() { defer func() { <-slots }(); serve(c, s) }()
	}
}
