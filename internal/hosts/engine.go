// Package hosts manages exact names only. Each tagged record is independently
// removable, even if an unrelated editor inserts lines between records.
package hosts

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

const Path = "/private/etc/hosts"
const tag = " # quiet-managed-v1"

var label = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func valid(name string) bool {
	if len(name) > 253 || !strings.Contains(name, ".") || strings.Trim(name, "0123456789.") == "" {
		return false
	}
	for _, part := range strings.Split(name, ".") {
		if !label.MatchString(part) {
			return false
		}
	}
	return true
}

// Common hostnames are included even when they do not currently resolve.
// DNS does not provide a general inventory of subdomains. Do not send
// private blocklists to a discovery service or depend on network availability.
var commonPrefixes = []string{"www", "m", "mobile", "app", "web", "api", "login", "accounts", "auth", "about"}

// Names expands registrable domains, keeps explicitly supplied subdomains
// exact, and preserves the known YouTube alias. No shared IP blocking.
func Names(domains []string) ([]string, error) {
	set := map[string]bool{}
	for _, d := range domains {
		if !valid(d) {
			return nil, errors.New("invalid hosts name")
		}
		set[d] = true
		if root, err := publicsuffix.EffectiveTLDPlusOne(d); err == nil && root == d {
			for _, prefix := range commonPrefixes {
				if candidate := prefix + "." + d; valid(candidate) {
					set[candidate] = true
				}
			}
		}
		if d == "youtube.com" {
			set["youtu.be"] = true
		}
		if len(set) > 4096 {
			return nil, errors.New("hosts policy exceeds 4096 names")
		}
	}
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out, nil
}

func render(before []byte, names []string) ([]byte, error) {
	if len(before) == 0 || before[len(before)-1] != '\n' {
		return nil, errors.New("expected newline-terminated hosts file")
	}
	wanted := map[string]bool{}
	for _, n := range names {
		wanted[n] = true
	}
	var out bytes.Buffer
	for _, line := range strings.Split(string(before[:len(before)-1]), "\n") {
		if strings.Contains(line, "# quiet-managed-v1") {
			ip, tail, _ := strings.Cut(line, " ")
			name, ok := strings.CutSuffix(tail, tag)
			if !ok || !valid(name) || (ip != "0.0.0.0" && ip != "::") {
				return nil, errors.New("ambiguous Quiet record; inspect hosts")
			}
			continue
		}
		text, _, _ := strings.Cut(line, "#")
		for _, word := range strings.Fields(text) {
			if wanted[strings.ToLower(strings.TrimSuffix(word, "."))] {
				return nil, fmt.Errorf("existing hosts mapping for %s", word)
			}
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	if out.Len() == 0 {
		return nil, errors.New("missing original hosts content")
	}
	for _, n := range names {
		fmt.Fprintf(&out, "0.0.0.0 %s%s\n:: %s%s\n", n, tag, n, tag)
	}
	if out.Len() > 4<<20 {
		return nil, errors.New("hosts output too large")
	}
	return out.Bytes(), nil
}

// Engine is used serially under the Store mutex (or by the offline admin).
type Engine struct {
	Path         string
	flushDNS     func() error
	flushPending bool
	cacheError   string
	lastFlush    time.Time
}

func NewSystemEngine() *Engine {
	// Flush once at startup even if the file already matches: a previous
	// daemon could have stopped after writing hosts but before flushing.
	return &Engine{Path: Path, flushDNS: flushSystemDNS, flushPending: true}
}

// DNSCacheStatus reports the last flush attempt, not the state of every
// browser cache. A failed attempt remains pending for the next apply.
func (h *Engine) DNSCacheStatus() (state, detail string, last time.Time) {
	switch {
	case h.flushDNS == nil:
		return "NOT_CONFIGURED", "", time.Time{}
	case h.cacheError != "":
		return "FAILED", h.cacheError, h.lastFlush
	case h.flushPending:
		return "PENDING", "", h.lastFlush
	default:
		return "FLUSHED", "", h.lastFlush
	}
}

// CheckPlan verifies that a candidate policy can be rendered onto the current
// file. Unlike Sync(false), it permits the live file to contain another
// compatible release's rules. It never rewrites or flushes anything.
func (h *Engine) CheckPlan(domains []string) error {
	names, err := Names(domains)
	if err != nil {
		return err
	}
	_, data, err := Read(h.Path)
	if err != nil {
		return err
	}
	_, err = render(data, names)
	return err
}

func (h *Engine) Sync(domains []string, apply bool) ([]string, error) {
	names, e := Names(domains)
	if e != nil {
		return nil, e
	}
	edit := func(b []byte) ([]byte, error) { return render(b, names) }
	if apply {
		changed := false
		if e = Rewrite(h.Path, func(b []byte) ([]byte, error) {
			after, err := edit(b)
			changed = err == nil && !bytes.Equal(b, after)
			return after, err
		}); e != nil {
			return nil, e
		}
		if changed && h.flushDNS != nil {
			h.flushPending = true
		}
	}
	_, data, e := Read(h.Path)
	if e != nil {
		return nil, e
	}
	expected, e := edit(data)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(expected, data) {
		return nil, errors.New("hosts entries differ from desired policy")
	}
	if apply && h.flushPending {
		if e = h.flushDNS(); e != nil {
			h.cacheError = e.Error()
		} else {
			h.flushPending = false
			h.cacheError = ""
			h.lastFlush = time.Now().UTC()
		}
	}
	if h.cacheError != "" {
		return names, fmt.Errorf("hosts verified; DNS cache flush failed: %s", h.cacheError)
	}
	return names, nil
}
