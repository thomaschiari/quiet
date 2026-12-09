package main

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func zone() string {
	path, _ := filepath.EvalSymlinks("/etc/localtime")
	_, name, _ := strings.Cut(path, "/zoneinfo/")
	return name
}
func call(r policy.Request, system bool) preview.Reply {
	fail := preview.Reply{Code: 5, Error: "preview daemon unavailable", Engine: "UNAVAILABLE"}
	dir, e := preview.Directory()
	if system {
		dir = preview.SystemDir
		e = nil
		fail.Error = "system daemon unavailable"
	}
	if e != nil {
		return fail
	}
	c, e := net.DialTimeout("unix", filepath.Join(dir, "quiet.sock"), 2*time.Second)
	if e != nil {
		return fail
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if json.NewEncoder(c).Encode(r) != nil || c.(*net.UnixConn).CloseWrite() != nil {
		return fail
	}
	var out preview.Reply
	if json.NewDecoder(c).Decode(&out) != nil {
		return fail
	}
	return out
}
func main() {
	root := &cobra.Command{Use: "quiet", Short: "Quiet session manager (preview by default)", SilenceUsage: true}
	root.CompletionOptions.DisableDefaultCmd = true
	var machine, system bool
	root.PersistentFlags().BoolVar(&system, "system", false, "use the installed system daemon")
	root.PersistentFlags().BoolVar(&machine, "json", false, "JSON output")
	root.AddCommand(&cobra.Command{Use: "version", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { fmt.Println("quiet 0.2-dev") }})
	schedule := &cobra.Command{Use: "schedule"}
	root.AddCommand(schedule)
	code := 0
	for _, op := range strings.Fields("create enable disable delete add remove start extend list status show doctor domains request-change cancel-change pending schedule-add schedule-list") {
		var r policy.Request
		r.Op = op
		parent := root
		if strings.HasPrefix(op, "schedule-") {
			parent = schedule
		}
		cmd := &cobra.Command{Use: strings.TrimPrefix(op, "schedule-") + " NAME", Args: cobra.ExactArgs(1)}
		f := cmd.Flags()
		var always, manual, disable, del bool
		var remove string
		switch op {
		case "doctor", "list", "status":
			cmd.Use = op
			cmd.Args = cobra.NoArgs
		case "add", "remove":
			cmd.Use += " DOMAIN..."
			cmd.Args = cobra.MinimumNArgs(2)
		case "start", "extend":
			f.StringVar(&r.Duration, "duration", "", "positive duration, e.g. 1h30m")
		case "request-change":
			f.BoolVar(&disable, "disable", false, "disable after 48h")
			f.BoolVar(&del, "delete", false, "delete after 48h")
			f.StringVar(&remove, "remove", "", "domain to remove after 48h")
			cmd.MarkFlagsMutuallyExclusive("disable", "delete", "remove")
		case "create":
			f.BoolVar(&always, "always", false, "permanent")
			f.BoolVar(&manual, "manual", false, "manual timer")
			cmd.MarkFlagsMutuallyExclusive("always", "manual")
			f.StringVar(&r.Zone, "timezone", "", "IANA time zone")
			fallthrough
		case "schedule-add":
			f.StringVar(&r.From, "from", "", "start HH:MM")
			f.StringVar(&r.To, "to", "", "end HH:MM")
			f.StringVar(&r.Days, "days", "", "e.g. mon-fri")
		}
		cmd.Run = func(c *cobra.Command, args []string) {
			if len(args) > 0 {
				r.Name = args[0]
				r.Domains = args[1:]
			}
			if op == "create" {
				switch {
				case always:
					r.Kind = "always"
				case manual:
					r.Kind = "manual"
				default:
					r.Kind = "recurring"
					if r.Zone == "" {
						r.Zone = zone()
					}
				}
			}
			switch {
			case disable:
				r.Change = "disable"
			case del:
				r.Change = "delete"
			case remove != "":
				r.Change = "remove"
				r.Domains = []string{remove}
			}
			out := call(r, system)
			code = out.Code
			if machine {
				json.NewEncoder(os.Stdout).Encode(out)
				return
			}
			if code != 0 {
				fmt.Fprintln(os.Stderr, out.Error)
				if code != 7 {
					return
				}
			}
			if system {
				fmt.Printf("SYSTEM    Hosts %s    Verified entries: %s\n", out.Engine, strings.Join(out.Verified, ", "))
			} else {
				fmt.Println("PREVIEW    Enforcement UNAVAILABLE    Preview makes no network changes")
			}
			names := []string{}
			for n := range out.Sessions {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				s := out.Sessions[n]
				fmt.Printf("%-20s %-16s %s  %s\n", n, out.States[n], s.Kind, strings.Join(s.Domains, ", "))
				if s.Pending != nil {
					fmt.Printf("  %s %s at %s\n", s.Pending.Action, s.Pending.Domain, s.Pending.Due.Local().Format(time.RFC3339))
				}
				if s.Kind == "manual" && out.States[n] == "LOCKED" {
					fmt.Printf("  Until %s (%s remaining)\n", s.Until.Local().Format(time.RFC3339), max(time.Duration(0), time.Until(s.Until).Round(time.Second)))
				}
				if op == "show" || op == "schedule-list" {
					for i, w := range s.Windows {
						fmt.Printf("  %d %s Sun–Sat %v %02d:%02d–%02d:%02d\n", i+1, s.Zone, w.Days, w.Start/60, w.Start%60, w.End/60, w.End%60)
					}
				}
			}
			fmt.Println("Desired policy:", strings.Join(out.Desired, ", "))
		}
		parent.AddCommand(cmd)
	}
	if root.Execute() != nil {
		os.Exit(2)
	}
	os.Exit(code)
}
