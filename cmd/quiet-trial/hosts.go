package main

import (
	"bytes"
	"errors"
	"fmt"
	hostfile "github.com/thomaschiari/quiet/internal/hosts"

	"strings"
)

const marker = "quiet-trial-v1"
const hosts = "/private/etc/hosts"

var names = []string{
	"instagram.com", "www.instagram.com", "m.instagram.com",
	"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be",
}

func block() []byte {
	var b strings.Builder
	fmt.Fprintln(&b, "# BEGIN", marker)
	for _, name := range names {
		fmt.Fprintln(&b, "0.0.0.0", name)
		fmt.Fprintln(&b, "::", name)
	}
	fmt.Fprintln(&b, "# END", marker)
	return []byte(b.String())
}

// Reject ambiguous ownership. In particular, never delete a range between
// markers if someone has inserted an unrelated line inside the range.
func edit(original []byte, remove bool) ([]byte, error) {
	part := block()
	count := bytes.Count(original, []byte(marker))
	if count != 0 {
		if count != 2 || !bytes.Contains(original, part) || !bytes.HasPrefix(original, part) && !bytes.Contains(original, append([]byte{'\n'}, part...)) {
			return nil, errors.New("unexpected trial markers; inspect hosts manually")
		}
		if !remove {
			return nil, errors.New("trial already present")
		}
		return bytes.Replace(original, part, nil, 1), nil
	}
	if remove {
		return original, nil
	}
	if len(original) == 0 || original[len(original)-1] != '\n' {
		return nil, errors.New("expected a nonempty newline-terminated hosts file")
	}
	for _, line := range strings.Split(string(original), "\n") {
		text, _, _ := strings.Cut(line, "#")
		for _, word := range strings.Fields(text) {
			for _, name := range names {
				if strings.EqualFold(strings.TrimSuffix(word, "."), name) {
					return nil, fmt.Errorf("existing mapping for %s", name)
				}
			}
		}
	}
	return append(bytes.Clone(original), part...), nil
}

var read = hostfile.Read

func update(path string, remove bool) error {
	return hostfile.Rewrite(path, func(b []byte) ([]byte, error) { return edit(b, remove) })
}
