package preview

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/thomaschiari/quiet/internal/policy"
)

type Reply struct {
	Code     int
	Error    string
	Engine   string
	Sessions policy.State
	States   map[string]string
	Desired  []string
}
type Store struct {
	mu  sync.Mutex
	db  *sql.DB
	now func() time.Time
}

func Directory() (string, error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(home, ".quiet-preview"), nil
}
func Open(path string, now func() time.Time) (*Store, error) {
	db, e := sql.Open("sqlite3", path)
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	_, e = db.Exec("CREATE TABLE IF NOT EXISTS snapshot(id INTEGER PRIMARY KEY CHECK(id=1), data TEXT NOT NULL); INSERT OR IGNORE INTO snapshot VALUES(1,'{}')")
	if e != nil {
		db.Close()
		return nil, e
	}
	return &Store{db: db, now: now}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Run(r policy.Request) Reply {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := Reply{Engine: "UNAVAILABLE", Code: 1, Error: "cannot load or commit preview database"}
	tx, e := s.db.Begin()
	if e != nil {
		return fail
	}
	defer tx.Rollback()
	var raw string
	var state policy.State
	if tx.QueryRow("SELECT data FROM snapshot WHERE id=1").Scan(&raw) != nil || json.Unmarshal([]byte(raw), &state) != nil || state == nil {
		return fail
	}
	now := s.now()
	dirty := state.Advance(now)
	switch r.Op {
	case "status", "list", "doctor", "tick":
	case "show", "domains", "pending", "schedule-list":
		if _, ok := state[r.Name]; !ok {
			e = policy.Missing
		}
	default:
		e = state.Apply(r, now)
		dirty = dirty || e == nil
	}
	if e != nil {
		code := 2
		switch {
		case errors.Is(e, policy.Locked):
			code = 3
		case errors.Is(e, policy.Missing):
			code = 4
		case errors.Is(e, policy.Conflict):
			code = 8
		}
		return Reply{Engine: "UNAVAILABLE", Code: code, Error: e.Error()}
	}
	if dirty {
		b, e := json.Marshal(state)
		if e != nil {
			return fail
		}
		if _, e = tx.Exec("UPDATE snapshot SET data=? WHERE id=1", string(b)); e != nil {
			return fail
		}
	}
	if tx.Commit() != nil {
		return fail
	}
	out := Reply{Engine: "UNAVAILABLE", States: map[string]string{}, Desired: state.Union(now), Sessions: policy.State{}}
	for name, sess := range state {
		if r.Name == "" || name == r.Name {
			out.Sessions[name] = sess
			out.States[name] = sess.Status(now)
		}
	}
	return out
}
