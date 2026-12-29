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
	"strconv"
	"strings"
	"time"
)

func zone() string {
	link, _ := os.Readlink("/etc/localtime")
	resolved, _ := filepath.EvalSymlinks("/etc/localtime")
	for _, path := range []string{link, resolved} {
		if _, name, ok := strings.Cut(path, "/zoneinfo/"); ok {
			if _, e := time.LoadLocation(name); e == nil && name != "" {
				return name
			}
		}
	}
	return ""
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
		fail.Error += ": " + e.Error()
		return fail
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(6 * time.Second))
	if e = json.NewEncoder(c).Encode(r); e != nil {
		fail.Error += ": " + e.Error()
		return fail
	}
	if e = c.(*net.UnixConn).CloseWrite(); e != nil {
		fail.Error += ": " + e.Error()
		return fail
	}
	var out preview.Reply
	if e = json.NewDecoder(c).Decode(&out); e != nil {
		fail.Error += ": " + e.Error()
		return fail
	}
	return out
}
func main() {
	name := filepath.Base(os.Args[0])
	installed := name == "quietly"
	root := &cobra.Command{Use: name, Short: "Manage website blocks and weekly schedules", SilenceUsage: true, Args: cobra.NoArgs}
	root.Example = fmt.Sprintf("  %[1]s create afternoons example.org --days daily --from 2pm --to 4pm --enable\n  %[1]s create work example.net --days weekdays --from 10am --to 1pm --enable\n  %[1]s schedule list work", name)
	root.CompletionOptions.DisableDefaultCmd = !installed
	var machine, system bool
	system = installed
	if !installed {
		root.PersistentFlags().BoolVar(&system, "system", false, "use the installed system daemon")
	}
	root.PersistentFlags().BoolVar(&machine, "json", false, "JSON output")
	root.AddCommand(&cobra.Command{Use: "version", Short: "Print the CLI version", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) {
		if preview.BuildID == "" {
			fmt.Println(name, "0.3.0-alpha")
		} else {
			fmt.Println(name, "0.3.0-alpha build", preview.BuildID)
		}
	}})
	schedule := &cobra.Command{Use: "schedule", Short: "List, add, replace or remove recurring windows"}
	root.AddCommand(schedule)
	code := 0
	// Used only by the privileged updater, executed as the installing user.
	// Query status instead of doctor: resolver probes are not daemon health.
	root.AddCommand(&cobra.Command{
		Use: "maintenance-health", Hidden: true, Args: cobra.NoArgs,
		Run: func(_ *cobra.Command, _ []string) {
			if !system || preview.BuildID == "" {
				fmt.Fprintln(os.Stderr, "Maintenance health requires a system release built with make build.")
				code = 2
				return
			}
			out := call(policy.Request{Op: "status"}, true)
			if err := checkDaemon(out, preview.BuildID); err != nil {
				fmt.Fprintln(os.Stderr, err)
				code = 7
			}
		},
	})
	for _, op := range strings.Fields("create enable disable delete add remove start extend list status show doctor domains request-change cancel-change pending schedule-create schedule-add schedule-list schedule-set schedule-remove") {
		var r policy.Request
		r.Op = op
		parent := root
		if strings.HasPrefix(op, "schedule-") {
			parent = schedule
		}
		cmd := &cobra.Command{Short: descriptions[op], Use: strings.TrimPrefix(op, "schedule-") + " NAME", Args: cobra.ExactArgs(1)}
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
		case "schedule-remove":
			cmd.Use += " NUMBER"
			cmd.Args = cobra.ExactArgs(2)
		case "create", "schedule-create":
			cmd.Use += " [DOMAIN...]"
			cmd.Args = cobra.MinimumNArgs(1)
			f.BoolVar(&r.Enable, "enable", false, "enable immediately after validating all domains")
			if op == "create" {
				f.BoolVar(&always, "always", false, "permanent")
				f.BoolVar(&manual, "manual", false, "manual timer")
				cmd.MarkFlagsMutuallyExclusive("always", "manual")
			}
			f.StringVar(&r.Zone, "timezone", "", "IANA time zone")
			fallthrough
		case "schedule-add", "schedule-set":
			if op == "schedule-set" {
				cmd.Use += " NUMBER"
				cmd.Args = cobra.ExactArgs(2)
			}
			f.StringVar(&r.From, "from", "", "start, e.g. 2pm or 14:00")
			f.StringVar(&r.To, "to", "", "end, e.g. 4pm or 16:00")
			f.StringVar(&r.Days, "days", "", "daily, weekdays, weekends, mon-fri or mon,wed")
		}
		cmd.Run = func(c *cobra.Command, args []string) {
			if len(args) > 0 {
				r.Name = args[0]
				r.Domains = args[1:]
			}
			if op == "schedule-set" || op == "schedule-remove" {
				r.WindowID, _ = strconv.Atoi(args[1])
				r.Domains = nil
			}
			if (op == "schedule-add" || op == "schedule-set") && r.Days == "" {
				r.Days = "daily"
			}
			if op == "create" || op == "schedule-create" {
				r.Op = "create"
				switch {
				case always:
					r.Kind = "always"
				case manual:
					r.Kind = "manual"
				default:
					r.Kind = "recurring"
					if r.Days == "" && r.From != "" && r.To != "" {
						r.Days = "daily"
					}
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
			if system && op == "doctor" {
				diagnose(&out)
			}
			code = out.Code
			if machine {
				json.NewEncoder(os.Stdout).Encode(out)
				return
			}
			render(os.Stdout, os.Stderr, out, r, system, name)
		}
		if op == "status" {
			root.Run = cmd.Run
		}
		parent.AddCommand(cmd)
	}
	if root.Execute() != nil {
		os.Exit(2)
	}
	os.Exit(code)
}
