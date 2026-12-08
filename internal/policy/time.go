package policy

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var durationRE = regexp.MustCompile("^([1-9][0-9]*d)?([1-9][0-9]*h)?([1-9][0-9]*m)?$")

func duration(raw string) (time.Duration, error) {
	err := errors.New("expected a positive duration such as 30m, 1h30m or 7d")
	m := durationRE.FindStringSubmatch(raw)
	if raw == "" || m == nil {
		return 0, err
	}
	var total time.Duration
	for i, unit := range []time.Duration{24 * time.Hour, time.Hour, time.Minute} {
		part := m[i+1]
		if part == "" {
			continue
		}
		n, e := strconv.ParseInt(part[:len(part)-1], 10, 64)
		if e != nil || n > int64((1<<63-1-total)/unit) {
			return 0, err
		}
		total += time.Duration(n) * unit
	}
	return total, nil
}

type Window struct {
	Days       [7]bool
	Start, End int
}

func window(days, from, to string) (Window, error) {
	var w Window
	invalid := errors.New("expected days like mon-fri or sat,sun and distinct HH:MM boundaries")
	day := func(s string) int {
		for i, d := range []string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"} {
			if d == s {
				return i
			}
		}
		return -1
	}
	for _, group := range strings.Split(days, ",") {
		pair := strings.Split(group, "-")
		a, b := day(pair[0]), day(pair[len(pair)-1])
		if len(pair) > 2 || a < 0 || b < 0 {
			return w, invalid
		}
		for i := a; ; i = (i + 1) % 7 {
			w.Days[i] = true
			if i == b {
				break
			}
		}
	}
	minute := func(s string) int {
		t, e := time.Parse("15:04", s)
		if e != nil || len(s) != 5 {
			return -1
		}
		return t.Hour()*60 + t.Minute()
	}
	w.Start, w.End = minute(from), minute(to)
	if to == "24:00" {
		w.End = 1440
	}
	if w.Start < 0 || w.End < 0 || w.Start == w.End {
		return w, invalid
	}
	return w, nil
}

// Weekdays refer to the start of a window. Evaluate real instants in local
// civil time, including both occurrences of a repeated DST minute.
func (w Window) contains(t time.Time) bool {
	d := int(t.Weekday())
	m := 60*t.Hour() + t.Minute()
	if w.Start < w.End {
		return w.Days[d] && m >= w.Start && m < w.End
	}
	return (w.Days[d] && m >= w.Start) || (w.Days[(d+6)%7] && m < w.End)
}
