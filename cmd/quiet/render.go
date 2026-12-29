package main

import (
	"fmt"
	"github.com/thomaschiari/quiet/internal/policy"
	"github.com/thomaschiari/quiet/internal/preview"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

var descriptions = map[string]string{
	"create":          "Create a manual, permanent or recurring session",
	"schedule-create": "Create a recurring session with one or more domains",
	"schedule-list":   "Show numbered windows and their time zone",
	"schedule-add":    "Add a window to an inactive schedule",
	"schedule-set":    "Replace a numbered window", "schedule-remove": "Remove a numbered window",
	"enable": "Turn on a configured session", "disable": "Turn off an unlocked session",
	"delete": "Delete an unlocked session", "add": "Add domains", "remove": "Remove domains",
	"start": "Start a manual timer", "extend": "Add time to a running timer",
	"list": "List all sessions", "status": "See active blocks and upcoming changes",
	"show": "Inspect a session", "doctor": "Check enforcement and clock health",
	"domains": "Show configured domains", "pending": "Inspect a delayed change",
	"request-change": "Schedule a permanent change after 48 hours", "cancel-change": "Keep the existing permanent block",
}

func days(w policy.Window) string {
	var a []string
	for _, i := range []int{1, 2, 3, 4, 5, 6, 0} {
		if w.Days[i] {
			a = append(a, time.Weekday(i).String()[:3])
		}
	}
	s := strings.Join(a, ", ")
	switch s {
	case "Mon, Tue, Wed, Thu, Fri":
		return "Weekdays"
	case "Sat, Sun":
		return "Weekends"
	case "Mon, Tue, Wed, Thu, Fri, Sat, Sun":
		return "Daily"
	}
	return s
}
func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }
func when(now, t time.Time) string {
	here := now.In(t.Location())
	day := t.Format("Mon 02 Jan")
	if here.Format("2006-01-02") == t.Format("2006-01-02") {
		day = "Today"
	} else if here.AddDate(0, 0, 1).Format("2006-01-02") == t.Format("2006-01-02") {
		day = "Tomorrow"
	}
	return day + " " + t.Format("15:04 MST")
}
func remaining(d time.Duration) string {
	d = max(time.Second, d.Round(time.Second))
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %02ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh %02dm", int(d.Hours()), int(d.Minutes())%60)
}
func summary(s policy.Session, state string, now time.Time) string {
	if !s.Enabled {
		return "Disabled"
	}
	if s.Pending != nil {
		return "Change " + when(now, s.Pending.Due.Local())
	}
	if s.Kind == "always" {
		return "Permanent"
	}
	if s.Kind == "manual" {
		if state == "LOCKED" {
			return remaining(s.Until.Sub(now)) + " left · " + s.Until.Local().Format("15:04:05")
		}
		return "Ready to start"
	}
	t, ok := s.NextChange(now)
	if !ok {
		return "Continuous"
	}
	verb := "Starts"
	if state == "LOCKED" {
		verb = "Ends"
	}
	return verb + " " + when(now, t)
}

func render(w, errw io.Writer, out preview.Reply, r policy.Request, system bool, cli string) {
	color := false
	if f, ok := w.(*os.File); ok {
		info, e := f.Stat()
		_, off := os.LookupEnv("NO_COLOR")
		color = e == nil && info.Mode()&os.ModeCharDevice != 0 && !off && os.Getenv("TERM") != "dumb"
	}
	paint := func(c, s string) string {
		if !color {
			return s
		}
		return "\033[" + c + "m" + s + "\033[0m"
	}
	now := out.Now
	if now.IsZero() {
		now = time.Now()
	}
	if out.Code != 0 {
		msg := out.Error
		switch out.Code {
		case 3:
			msg = fmt.Sprintf("%s is locked. %s.", r.Name, summary(out.Sessions[r.Name], out.States[r.Name], now))
		case 4:
			msg = fmt.Sprintf("No session named %q. Run %s list.", r.Name, cli)
		case 5:
			if system {
				msg = "Can't reach Quiet. Check the system installation."
			}
		case 8:
			msg = "Configuration conflict. Check the session name, domains and enabled state."
		}
		fmt.Fprintln(errw, "  "+msg)
		if out.Code != 7 {
			return
		}
	}
	health := "Preview · no network changes"
	tint := "33"
	if system {
		health = fmt.Sprintf("Hosts file %s · %d verified", strings.ToLower(out.Engine), len(out.Verified))
		tint = "32"
		if out.Engine != "HEALTHY" {
			tint = "31"
		}
	}
	fmt.Fprintf(w, "\n  %s    %s\n", paint("1;36", "Quiet"), paint(tint, health))
	if out.ClockSkewSeconds > 5 || out.ClockSkewSeconds < -5 {
		fmt.Fprintf(w, "  Clock changed by %+ds · using protected time %s\n", out.ClockSkewSeconds, now.Local().Format("15:04:05"))
	}
	if r.Op == "doctor" {
		fmt.Fprintf(w, "  Daemon running · clock protection %s\n", map[bool]string{true: "on", false: "off"}[out.ClockProtected])
		if system {
			fmt.Fprintf(w, "  Configured active domains: %d · verified hostnames: %d\n", len(out.Desired), len(out.Verified))
			if len(out.Desired) > 0 {
				fmt.Fprintln(w, "    Configured: "+strings.Join(out.Desired, ", "))
			}
			if len(out.Verified) > 0 {
				fmt.Fprintln(w, "    Hosts file: "+strings.Join(out.Verified, ", "))
			}
			switch out.DNSCacheStatus {
			case "FLUSHED":
				fmt.Fprintf(w, "  System DNS cache: last flush succeeded (%s)\n", out.DNSCacheFlushedAt.Local().Format("2006-01-02 15:04:05 MST"))
			case "FAILED":
				fmt.Fprintln(w, "  System DNS cache: flush failed; daemon will retry")
			case "PENDING":
				fmt.Fprintln(w, "  System DNS cache: flush pending")
			default:
				fmt.Fprintln(w, "  System DNS cache: status unavailable")
			}
			if report := out.Resolver; report != nil && report.Checked > 0 {
				fmt.Fprintf(w, "  Local resolver: %d/%d returned only blocking addresses\n", report.Sinkholed, report.Checked)
				if len(report.Unexpected) > 0 {
					fmt.Fprintln(w, "    Non-blocking addresses: "+strings.Join(report.Unexpected, ", "))
				}
				if len(report.Inconclusive) > 0 {
					fmt.Fprintln(w, "    Inconclusive: "+strings.Join(report.Inconclusive, ", "))
				}
				if report.Skipped > 0 {
					fmt.Fprintf(w, "    %d additional hostnames not tested (probe limit)\n", report.Skipped)
				}
			} else if len(out.Desired) == 0 && out.Engine == "HEALTHY" {
				fmt.Fprintln(w, "  Local resolver: no active hostnames to test")
			} else {
				fmt.Fprintln(w, "  Local resolver: not checked")
			}
			fmt.Fprintln(w, "  Browser connections, caches and unlisted subdomains are not verified.")
		}
	}
	names := []string{}
	width := 12
	for n := range out.Sessions {
		names = append(names, n)
		width = max(width, len(n))
	}
	sort.Strings(names)
	if len(names) == 0 {
		if r.Op == "delete" {
			fmt.Fprintf(w, "\n  Deleted %s.\n\n", r.Name)
		} else {
			fmt.Fprintf(w, "\n  No sessions yet. Try %s create --help.\n\n", cli)
		}
		return
	}
	fmt.Fprintln(w)
	for _, n := range names {
		s := out.Sessions[n]
		state := out.States[n]
		label := map[string]string{"DISABLED": "Disabled", "INACTIVE": "Inactive", "LOCKED": "Locked", "CHANGE_PENDING": "Pending"}[state]
		shade := map[string]string{"DISABLED": "2", "INACTIVE": "36", "LOCKED": "1;33", "CHANGE_PENDING": "35"}[state]
		detail := summary(s, state, now)
		if !s.Enabled {
			detail = "Run " + cli + " enable " + n
			if len(s.Domains) == 0 {
				detail = "Add domains with " + cli + " add " + n + " DOMAIN"
			}
		}
		fmt.Fprintf(w, "  %s  %s  %s\n", paint("1", fmt.Sprintf("%-*s", width, n)), paint(shade, fmt.Sprintf("%-9s", label)), detail)
		if r.Name != "" {
			if len(s.Domains) > 0 {
				fmt.Fprintln(w, "    "+strings.Join(s.Domains, ", "))
			}
			if len(s.Windows) > 0 {
				fmt.Fprintln(w, "    "+s.Zone)
			}
			for i, v := range s.Windows {
				extra := ""
				if v.End < v.Start {
					extra = " (+1 day)"
				}
				fmt.Fprintf(w, "    %d  %s  %s–%s%s\n", i+1, days(v), clock(v.Start), clock(v.End), extra)
			}
			if s.Pending != nil {
				fmt.Fprintln(w, "    Pending", s.Pending.Action, s.Pending.Domain)
			}
		}
	}
	fmt.Fprintln(w)
}
