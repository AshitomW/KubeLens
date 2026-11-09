package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

// InvestigationFilter narrows stored investigation queries.
type InvestigationFilter struct {
	Cluster   string
	Namespace string
	Severity  string
	Status    string
	Kind      string
	Since     time.Duration
}

// EventFilter narrows stored event queries.
type EventFilter struct {
	Cluster   string
	Namespace string
	Type      string
	Kind      string
	Reason    string
	Query     string
	Since     time.Duration
	Limit     int
}

// Store persists KubeLens's own state while keeping Kubernetes strictly read-only.
type Store interface {
	UpsertInvestigation(ctx context.Context, inv diagnostic.Investigation) (diagnostic.Investigation, error)
	MarkMissingSymptomsCleared(ctx context.Context, cluster string, activeFingerprints map[string]bool, observedAt time.Time) error
	GetInvestigation(ctx context.Context, id string) (diagnostic.Investigation, error)
	ListInvestigations(ctx context.Context, filter InvestigationFilter) ([]diagnostic.Investigation, error)
	TransitionStatus(ctx context.Context, id string, to diagnostic.InvestigationStatus, actor, note string) (diagnostic.Investigation, error)

	UpsertEvents(ctx context.Context, cluster string, events []diagnostic.EventInfo) error
	QueryEvents(ctx context.Context, filter EventFilter) ([]diagnostic.EventInfo, diagnostic.RetentionMeta, error)
	PruneOldEvents(ctx context.Context, retention time.Duration) error

	RecordRolloutChange(ctx context.Context, cluster string, wl diagnostic.WorkloadInfo, observedAt time.Time) error
	ListRolloutHistory(ctx context.Context, cluster, namespace, kind, name string) ([]diagnostic.RolloutSnapshot, error)

	Close() error
}

// SQLiteStore implements Store using pure-Go modernc.org/sqlite.
type SQLiteStore struct {
	db        *sql.DB
	retention time.Duration
}

// OpenSQLite opens (or creates) a SQLite database in WAL mode with single-writer serialization.
func OpenSQLite(path string, retention time.Duration) (*SQLiteStore, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf(errmsg.StorageCreateDirFailed, dir, err)
			}
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf(errmsg.StorageOpenFailed, path, err)
	}
	// SQLite allows a single writer; serializing via MaxOpenConns(1) prevents SQLITE_BUSY.
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf(errmsg.StoragePragmaFailed, err)
		}
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf(errmsg.StorageMigrationFailed, 0, err)
	}

	for idx, stmt := range migrations {
		version := idx + 1
		var exists int
		if err := db.QueryRow(`SELECT COUNT(1) FROM schema_migrations WHERE version = ?`, version).Scan(&exists); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf(errmsg.StorageMigrationFailed, version, err)
		}
		if exists > 0 {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf(errmsg.StorageMigrationFailed, version, err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, version, time.Now().UTC().Format(time.RFC3339)); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf(errmsg.StorageMigrationFailed, version, err)
		}
	}

	if retention <= 0 {
		retention = 7 * 24 * time.Hour
	}
	return &SQLiteStore{db: db, retention: retention}, nil
}

func (s *SQLiteStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

