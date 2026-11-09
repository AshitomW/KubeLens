package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *SQLiteStore) UpsertEvents(ctx context.Context, cluster string, events []diagnostic.EventInfo) error {
	if len(events) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf(errmsg.StorageTxBeginFailed, err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO events (
			id, cluster, namespace, uid, involved_kind, involved_name,
			type, reason, message, count, first_seen, last_seen, source, recorded_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			count = excluded.count,
			last_seen = excluded.last_seen,
			message = excluded.message,
			recorded_at = excluded.recorded_at`)
	if err != nil {
		return fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	defer stmt.Close()

	now := time.Now().UTC().Format(time.RFC3339)
	for _, ev := range events {
		first := ev.FirstTimestamp
		if first.IsZero() {
			first = ev.LastTimestamp
		}
		if _, err := stmt.ExecContext(ctx,
			ev.ID, cluster, ev.Namespace, ev.UID,
			ev.InvolvedObject.Kind, ev.InvolvedObject.Name,
			ev.Type, ev.Reason, ev.Message, ev.Count,
			first.UTC().Format(time.RFC3339),
			ev.LastTimestamp.UTC().Format(time.RFC3339),
			ev.Source, now,
		); err != nil {
			return fmt.Errorf(errmsg.StorageQueryFailed, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(errmsg.StorageTxCommitFailed, err)
	}
	return nil
}

func (s *SQLiteStore) QueryEvents(ctx context.Context, filter EventFilter) ([]diagnostic.EventInfo, diagnostic.RetentionMeta, error) {
	var where []string
	var args []any
	if filter.Cluster != "" {
		where = append(where, "cluster = ?")
		args = append(args, filter.Cluster)
	}
	if filter.Namespace != "" && filter.Namespace != "all" {
		where = append(where, "namespace = ?")
		args = append(args, filter.Namespace)
	}
	if filter.Type != "" {
		where = append(where, "LOWER(type) = LOWER(?)")
		args = append(args, filter.Type)
	}
	if filter.Kind != "" {
		where = append(where, "LOWER(involved_kind) = LOWER(?)")
		args = append(args, filter.Kind)
	}
	if filter.Reason != "" {
		where = append(where, "LOWER(reason) = LOWER(?)")
		args = append(args, filter.Reason)
	}
	if filter.Query != "" {
		like := "%" + filter.Query + "%"
		where = append(where, "(LOWER(message) LIKE LOWER(?) OR LOWER(reason) LIKE LOWER(?) OR LOWER(involved_name) LIKE LOWER(?))")
		args = append(args, like, like, like)
	}
	if filter.Since > 0 {
		where = append(where, "last_seen >= ?")
		args = append(args, time.Now().UTC().Add(-filter.Since).Format(time.RFC3339))
	}

	limit := filter.Limit
	if limit <= 0 || limit > 1000 {
		limit = 250
	}

	query := `SELECT id, namespace, uid, involved_kind, involved_name, type, reason, message, count, first_seen, last_seen, source FROM events`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += fmt.Sprintf(" ORDER BY last_seen DESC LIMIT %d", limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, diagnostic.RetentionMeta{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	defer rows.Close()

	var events []diagnostic.EventInfo
	for rows.Next() {
		var ev diagnostic.EventInfo
		var firstStr, lastStr string
		var uid, src sql.NullString
		if err := rows.Scan(
			&ev.ID, &ev.Namespace, &uid,
			&ev.InvolvedObject.Kind, &ev.InvolvedObject.Name,
			&ev.Type, &ev.Reason, &ev.Message, &ev.Count,
			&firstStr, &lastStr, &src,
		); err != nil {
			continue
		}
		ev.UID = uid.String
		ev.Source = src.String
		ev.InvolvedObject.Namespace = ev.Namespace
		ev.FirstTimestamp, _ = time.Parse(time.RFC3339, firstStr)
		ev.LastTimestamp, _ = time.Parse(time.RFC3339, lastStr)
		events = append(events, ev)
	}

	meta := diagnostic.RetentionMeta{
		RetentionWindow: s.retention.String(),
		Note:            "Kubernetes natively garbage-collects Events after ~1h; KubeLens retains observed events locally within this window.",
	}
	var oldestStr sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT MIN(last_seen) FROM events WHERE cluster = ?`, filter.Cluster).Scan(&oldestStr); err == nil && oldestStr.Valid {
		if t, parseErr := time.Parse(time.RFC3339, oldestStr.String); parseErr == nil {
			meta.OldestStoredAt = &t
		}
	}

	return events, meta, nil
}

func (s *SQLiteStore) PruneOldEvents(ctx context.Context, retention time.Duration) error {
	if retention <= 0 {
		retention = s.retention
	}
	cutoff := time.Now().UTC().Add(-retention).Format(time.RFC3339)
	if _, err := s.db.ExecContext(ctx, `DELETE FROM events WHERE last_seen < ?`, cutoff); err != nil {
		return fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	return nil
}

