package policy

import (
	"errors"
	"golang.org/x/net/idna"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
)

type Request struct {
	Op, Name, Kind, Days, From, To, Zone, Duration, Change string
	Domains                                                []string
	WindowID                                               int
	Enable                                                 bool
}
type Change struct {
	Action, Domain string
	Due            time.Time
}
type Session struct {
	Kind, Zone     string
	Enabled        bool
	Domains        []string
	Windows        []Window
	Started, Until time.Time
	Pending        *Change
}
type State map[string]Session

var (
	Locked   = errors.New("session is locked")
	Missing  = errors.New("session not found")
	Conflict = errors.New("configuration conflict")
	invalid  = errors.New("invalid session or operation")
	nameRE   = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$")
)

func domain(raw string) (string, error) {
	d, e := idna.Lookup.ToASCII(raw)
	d = strings.ToLower(strings.TrimSuffix(d, "."))
	_, ip := netip.ParseAddr(d)
	if e != nil || ip == nil || len(d) > 253 || !strings.Contains(d, ".") || strings.Trim(d, "0123456789.") == "" {
		return "", errors.New("expected a DNS name")
	}
	for _, l := range strings.Split(d, ".") {
		if len(l) == 0 || len(l) > 63 {
			return "", invalid
		}
	}
	return d, nil
}
func Matches(host, rule string) bool {
	h, e := domain(host)
	if e != nil {
		return false
	}
	r, e := domain(rule)
	return e == nil && (h == r || strings.HasSuffix(h, "."+r))
}
func (s Session) Status(now time.Time) string {
	if !s.Enabled {
		return "DISABLED"
	}
	if s.Pending != nil {
		return "CHANGE_PENDING"
	}
	switch s.Kind {
	case "always":
		return "LOCKED"
	case "manual":
		if now.Before(s.Until) {
			return "LOCKED"
		}
	case "recurring":
		loc, e := time.LoadLocation(s.Zone)
		if e != nil {
			return "LOCKED"
		}
		for _, w := range s.Windows {
			if w.contains(now.In(loc)) {
				return "LOCKED"
			}
		}
	}
	return "INACTIVE"
}
func (s Session) active(t time.Time) bool {
	v := s.Status(t)
	return v == "LOCKED" || v == "CHANGE_PENDING"
}
func (db State) Union(t time.Time) []string {
	out := []string{}
	for _, s := range db {
		if s.active(t) {
			out = append(out, s.Domains...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}
func (db State) Advance(t time.Time) bool {
	changed := false
	for name, s := range db {
		p := s.Pending
		if p == nil || t.Before(p.Due) {
			continue
		}
		changed = true
		s.Pending = nil
		switch p.Action {
		case "delete":
			delete(db, name)
			continue
		case "disable":
			s.Enabled = false
		case "remove":
			s.Domains = slices.DeleteFunc(s.Domains, func(d string) bool { return d == p.Domain })
		}
		db[name] = s
	}
	return changed
}

// Apply runs on a private transaction snapshot after due changes are applied.
func (db State) Apply(r Request, t time.Time) error {
	switch r.Op {
	case "create", "delete", "enable", "disable", "add", "remove", "schedule-add", "schedule-set", "schedule-remove", "start", "extend", "request-change", "cancel-change":
	default:
		return invalid
	}
	if !nameRE.MatchString(r.Name) {
		return invalid
	}
	s, ok := db[r.Name]
	if r.Op == "create" {
		if ok {
			return Conflict
		}
		s.Kind = r.Kind
		switch r.Kind {
		case "always", "manual":
			if r.Days+r.From+r.To+r.Zone != "" {
				return invalid
			}
		case "recurring":
			if r.Zone == "" || r.Zone == "Local" {
				return errors.New("could not detect your time zone. Use --timezone America/Sao_Paulo or another IANA zone")
			}
			if _, e := time.LoadLocation(r.Zone); e != nil {
				return invalid
			}
			w, e := window(r.Days, r.From, r.To)
			if e != nil {
				return e
			}
			s.Zone = r.Zone
			s.Windows = []Window{w}
		default:
			return invalid
		}
		// Build the entire proposal privately so a bad domain cannot leave
		// an enabled or partially populated session behind.
		candidate := State{r.Name: s}
		if len(r.Domains) > 0 {
			if e := candidate.Apply(Request{Op: "add", Name: r.Name, Domains: r.Domains}, t); e != nil {
				return e
			}
		}
		if r.Enable {
			if e := candidate.Apply(Request{Op: "enable", Name: r.Name}, t); e != nil {
				return e
			}
		}
		db[r.Name] = candidate[r.Name]
		return nil
	}
	if !ok {
		return Missing
	}
	active := s.active(t)
	if active {
		switch r.Op {
		case "extend":
			if s.Kind != "manual" {
				return Locked
			}
		case "request-change", "cancel-change":
			if s.Kind != "always" {
				return Locked
			}
		default:
			return Locked
		}
	}
	switch r.Op {
	case "delete":
		delete(db, r.Name)
		return nil
	case "enable":
		if len(s.Domains) == 0 {
			return Conflict
		}
		s.Enabled = true
	case "disable":
		s.Enabled = false
	case "add", "remove":
		if len(r.Domains) == 0 {
			return invalid
		}
		s.Domains = slices.Clone(s.Domains)
		for _, raw := range r.Domains {
			d, e := domain(raw)
			if e != nil {
				return e
			}
			idx := slices.Index(s.Domains, d)
			if r.Op == "add" {
				if idx < 0 {
					s.Domains = append(s.Domains, d)
				}
			} else {
				if idx < 0 {
					return Conflict
				}
				s.Domains = slices.Delete(s.Domains, idx, idx+1)
			}
		}
		if s.Enabled && len(s.Domains) == 0 {
			return Conflict
		}
		slices.Sort(s.Domains)
	case "schedule-remove":
		if s.Kind != "recurring" || r.WindowID < 1 || r.WindowID > len(s.Windows) {
			return errors.New("choose an existing window number")
		}
		if len(s.Windows) == 1 {
			return errors.New("use schedule set to replace the only window")
		}
		s.Windows = slices.Delete(slices.Clone(s.Windows), r.WindowID-1, r.WindowID)
	case "schedule-add", "schedule-set":
		if s.Kind != "recurring" {
			return invalid
		}
		w, e := window(r.Days, r.From, r.To)
		if e != nil {
			return e
		}
		if r.Op == "schedule-set" {
			if r.WindowID < 1 || r.WindowID > len(s.Windows) {
				return errors.New("choose an existing window number")
			}
			s.Windows = slices.Clone(s.Windows)
			s.Windows[r.WindowID-1] = w
		} else {
			if slices.Contains(s.Windows, w) {
				return Conflict
			}
			s.Windows = append(s.Windows, w)
		}
	case "start", "extend":
		if s.Kind != "manual" || !s.Enabled {
			return Conflict
		}
		d, e := duration(r.Duration)
		if e != nil {
			return e
		}
		if r.Op == "start" {
			s.Started = t.UTC()
			s.Until = t.UTC()
		} else if !active {
			return Conflict
		}
		end := s.Until.Add(d)
		if end.Year() > 9999 {
			return invalid
		}
		s.Until = end
	case "request-change":
		if !active {
			return Conflict
		}
		p := &Change{Action: r.Change, Due: t.UTC().Add(48 * time.Hour)}
		switch r.Change {
		case "disable", "delete":
			if len(r.Domains) != 0 {
				return invalid
			}
		case "remove":
			if len(r.Domains) != 1 {
				return invalid
			}
			d, e := domain(r.Domains[0])
			if e != nil {
				return e
			}
			if !slices.Contains(s.Domains, d) {
				return Conflict
			}
			p.Domain = d
		default:
			return invalid
		}
		s.Pending = p
	case "cancel-change":
		if s.Pending == nil {
			return Conflict
		}
		s.Pending = nil
	default:
		return invalid
	}
	db[r.Name] = s
	return nil
}
