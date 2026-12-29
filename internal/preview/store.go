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

const SystemDir = "/private/var/db/quiet"
const SystemSocket = SystemDir + "/quiet.sock"

// BuildID is injected into every binary by make build. Keep the identity
// independent of the executable's on-disk path: a running old daemon can
// survive an atomic directory exchange, and launchd may retry with a new PID.
var BuildID = ""

type Backend interface {
	Sync([]string, bool) ([]string, error)
}
type Reply struct {
	DaemonPID         int
	DaemonBuildID     string
	Now               time.Time
	ClockProtected    bool
	ClockSkewSeconds  int64
	Verified          []string
	DNSCacheStatus    string
	DNSCacheError     string
	DNSCacheFlushedAt time.Time
	Resolver          *ResolverReport `json:",omitempty"`
	Code              int
	Error             string
	Engine            string
	Sessions          policy.State
	States            map[string]string
	Desired           []string
}

// ResolverReport is filled by the CLI on doctor requests. It tests the
// local resolver only, not browser or network reachability.
type ResolverReport struct {
	Checked      int
	Sinkholed    int
	Unexpected   []string
	Inconclusive []string
	Skipped      int
}

type Store struct {
	guarded func() (time.Time, error)
	backend Backend
	mu      sync.Mutex
	db      *sql.DB
	now     func() time.Time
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

// Attach is called before serving clients. A nil backend means preview.
func (s *Store) Attach(b Backend) { s.backend = b }
func (s *Store) Close() error     { return s.db.Close() }
func (s *Store) Run(r policy.Request) Reply {
	s.mu.Lock()
	defer s.mu.Unlock()
	fail := Reply{Engine: "UNAVAILABLE", Code: 1, Error: "cannot load or commit session database"}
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
	wall := s.now()
	now := wall
	if s.guarded != nil {
		now, e = s.guarded()
		if e != nil {
			fail.Error = e.Error()
			return fail
		}
	}
	meta := Reply{Now: now.UTC(), ClockProtected: s.guarded != nil, ClockSkewSeconds: int64(wall.Sub(now) / time.Second), Engine: "UNAVAILABLE", States: map[string]string{}, Sessions: policy.State{}}
	mutation := false
	dirty := state.Advance(now)
	switch r.Op {
	case "status", "list", "doctor", "tick":
	case "show", "domains", "pending", "schedule-list":
		if _, ok := state[r.Name]; !ok {
			e = policy.Missing
		}
	default:
		mutation = true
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
		meta.Code = code
		meta.Error = e.Error()
		if sess, ok := state[r.Name]; ok {
			meta.Sessions[r.Name] = sess
			meta.States[r.Name] = sess.Status(now)
		}
		return meta
	}
	if dirty && (mutation || r.Op == "tick") {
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
	out := meta
	out.Desired = state.Union(now)
	// Commit intent before network I/O. Startup and ticks replay committed
	// intent if a write failed or the process exited between phases.
	if s.backend != nil {
		out.Verified, e = s.backend.Sync(out.Desired, mutation || r.Op == "tick")
		if b, ok := s.backend.(interface {
			DNSCacheStatus() (string, string, time.Time)
		}); ok {
			out.DNSCacheStatus, out.DNSCacheError, out.DNSCacheFlushedAt = b.DNSCacheStatus()
		}
		out.Engine = "HEALTHY"
		if e != nil {
			out.Engine = "DEGRADED"
			out.Code = 7
			out.Error = e.Error()
			if mutation {
				out.Error = "Session change saved. Enforcement failed and will retry: " + out.Error
			}
		}
	}
	for name, sess := range state {
		if r.Name == "" || name == r.Name {
			out.Sessions[name] = sess
			out.States[name] = sess.Status(now)
		}
	}
	return out
}

// OpenExisting fails closed on a missing or damaged system snapshot. Never
// run the preview initializer when a previously installed daemon restarts.
func OpenExisting(path string, now func() time.Time) (*Store, error) {
	db, e := sql.Open("sqlite3", "file:"+path+"?mode=rw&_busy_timeout=2000")
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	var result string
	if db.QueryRow("PRAGMA quick_check").Scan(&result) != nil || result != "ok" {
		db.Close()
		return nil, errors.New("system database missing or damaged")
	}
	return &Store{db: db, now: now}, nil
}
