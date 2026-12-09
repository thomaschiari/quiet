package preview

import (
	"database/sql"
	"errors"
	"time"
)

type sampleFunc func() (string, int64, error)

// ProtectClock initializes a shared boot anchor for the daemon and offline
// admin checks. Never fall back to wall time on a failed elapsed-time read.
func (s *Store) ProtectClock() error { return s.protect(bootSample) }
func (s *Store) protect(sample sampleFunc) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.Exec("CREATE TABLE IF NOT EXISTS clock_anchor(id INTEGER PRIMARY KEY CHECK(id=1), boot TEXT NOT NULL, elapsed INTEGER NOT NULL, wall INTEGER NOT NULL)"); e != nil {
		return e
	}
	boot, ticks, e := sample()
	if e != nil {
		return e
	}
	if boot == "" || ticks < 0 {
		return errors.New("invalid boot clock")
	}
	var old string
	var base, wall int64
	e = tx.QueryRow("SELECT boot,elapsed,wall FROM clock_anchor WHERE id=1").Scan(&old, &base, &wall)
	if e != nil && e != sql.ErrNoRows {
		return e
	}
	if old != boot {
		base = ticks
		wall = s.now().UnixNano()
		if _, e = tx.Exec("INSERT OR REPLACE INTO clock_anchor VALUES(1,?,?,?)", boot, base, wall); e != nil {
			return e
		}
	}
	if base < 0 || ticks < base {
		return errors.New("boot clock regressed")
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	s.guarded = func() (time.Time, error) {
		id, current, err := sample()
		if err != nil || id != boot || current < base {
			return time.Time{}, errors.New("boot clock unavailable")
		}
		return time.Unix(0, wall).UTC().Add(time.Duration(current - base)), nil
	}
	return nil
}
