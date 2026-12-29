package main

import (
	"bytes"
	"encoding/json"
	"github.com/thomaschiari/quiet/internal/hosts"
	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	reply.DaemonPID = os.Getpid()
	reply.DaemonBuildID = preview.BuildID
	json.NewEncoder(out).Encode(reply)
}
func main() {
	system := len(os.Args) == 2 && os.Args[1] == "--system"
	uid := os.Geteuid()
	dir, e := preview.Directory()
	if system {
		if uid != 0 || runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
			log.Fatal("system mode requires launchd on arm64 macOS")
		}
		syscall.Umask(0077)
		dir = preview.SystemDir + "/state"
	} else {
		if uid == 0 || len(os.Args) != 1 {
			log.Fatal("preview requires an ordinary user and no arguments")
		}
		if e != nil {
			log.Fatal(e)
		}
		if e = os.MkdirAll(dir, 0700); e != nil {
			log.Fatal(e)
		}
	}
	info, e := os.Lstat(dir)
	if e != nil || !info.IsDir() || info.Mode().Perm() != 0700 || int(info.Sys().(*syscall.Stat_t).Uid) != os.Geteuid() {
		log.Fatal("unsafe state directory")
	}
	endStartupLog := func() {}
	if system {
		endStartupLog = beginUpdateStartupLog(dir)
		log.Printf("system daemon startup pid=%d build=%s", os.Getpid(), preview.BuildID)
		raw, err := os.ReadFile(dir + "/uid")
		if err != nil {
			log.Fatal(err)
		}
		uid, e = strconv.Atoi(strings.TrimSpace(string(raw)))
		if e != nil || uid < 1 {
			log.Fatal("invalid authorized UID")
		}
	}
	lock, e := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil || syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		log.Fatal("cannot acquire preview lock")
	}
	defer lock.Close()
	open := preview.Open
	if system {
		open = preview.OpenExisting
	}
	s, e := open(filepath.Join(dir, "quiet.db"), time.Now)
	if e != nil {
		log.Fatal(e)
	}
	defer s.Close()
	sock := filepath.Join(dir, "quiet.sock")
	if system {
		if e = s.ProtectClock(); e != nil {
			log.Fatal(e)
		}
		sock = preview.SystemSocket
		s.Attach(hosts.NewSystemEngine())
		r := s.Run(policy.Request{Op: "tick"})
		log.Printf("initial reconciliation: engine=%s code=%d verified=%d DNS=%s", r.Engine, r.Code, len(r.Verified), r.DNSCacheStatus)
		if r.Code != 0 {
			log.Print(r.Error)
		}
	}
	if e = os.Remove(sock); e != nil && !os.IsNotExist(e) {
		log.Fatal(e)
	}
	l, e := net.Listen("unix", sock)
	if e != nil {
		log.Fatal(e)
	}
	defer l.Close()
	if system {
		if e = os.Chmod(sock, 0600); e != nil {
			log.Fatal(e)
		}
		if e = os.Chown(sock, uid, -1); e != nil {
			log.Fatal(e)
		}
		log.Print("system socket ready")
		endStartupLog()
	} else {
		log.Print("preview only — network enforcement unavailable")
	}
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
		if system && !authorized(c.(*net.UnixConn), uid) {
			c.Close()
			continue
		}
		slots <- struct{}{}
		go func() { defer func() { <-slots }(); serve(c, s) }()
	}
}
