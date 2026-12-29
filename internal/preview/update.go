package preview

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/thomaschiari/quiet/internal/policy"
)

// PrepareCompatibleUpdate is a read-only preflight for the current on-disk
// format (SQLite user_version 0). Future incompatible versions need an
// explicit migration and a rollback plan; never silently discard unknown
// session fields or reinitialize the boot anchor during a routine upgrade.
func (s *Store) PrepareCompatibleUpdate() error {
	return s.prepareCompatibleUpdate(bootSample)
}

func (s *Store) prepareCompatibleUpdate(sample sampleFunc) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 0 {
		return errors.New("incompatible database version; migration required")
	}
	var raw string
	var sessions policy.State
	if tx.QueryRow("SELECT data FROM snapshot WHERE id=1").Scan(&raw) != nil {
		return errors.New("missing session snapshot")
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&sessions) != nil || dec.Decode(new(any)) != io.EOF || sessions == nil {
		return errors.New("incompatible session snapshot; migration required")
	}
	var boot string
	var base, wall int64
	if tx.QueryRow("SELECT boot,elapsed,wall FROM clock_anchor WHERE id=1").Scan(&boot, &base, &wall) != nil {
		return errors.New("missing protected clock anchor")
	}
	id, elapsed, err := sample()
	if err != nil || boot == "" || id != boot || base < 0 || elapsed < base {
		return errors.New("current protected clock anchor unavailable")
	}
	if err = tx.Commit(); err != nil {
		return err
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
