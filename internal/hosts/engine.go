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

// Names expands only the two explicitly documented service lists. Every
// other input is exact. No DNS lookups or shared address blocking.
func Names(domains []string) ([]string, error) {
	set := map[string]bool{}
	for _, d := range domains {
		if !valid(d) {
			return nil, errors.New("invalid hosts name")
		}
		set[d] = true
		switch d {
		case "instagram.com", "youtube.com":
			set["www."+d] = true
			set["m."+d] = true
			if d == "youtube.com" {
				set["youtu.be"] = true
			}
		}
	}
	if len(set) > 4096 {
		return nil, errors.New("hosts policy exceeds 4096 names")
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

type Engine struct{ Path string }

func (h Engine) Sync(domains []string, apply bool) ([]string, error) {
	names, e := Names(domains)
	if e != nil {
		return nil, e
	}
	edit := func(b []byte) ([]byte, error) { return render(b, names) }
	if apply {
		if e = Rewrite(h.Path, edit); e != nil {
			return nil, e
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
	return names, nil
}
