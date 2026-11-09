package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *SQLiteStore) UpsertInvestigation(ctx context.Context, inv diagnostic.Investigation) (diagnostic.Investigation, error) {
	if inv.Cluster == "" {
		inv.Cluster = "default"
	}
	var existingID, existingStatus, existingDetected string
	err := s.db.QueryRowContext(ctx,
		`SELECT id, status, detected_at FROM investigations WHERE cluster = ? AND fingerprint = ?`,
		inv.Cluster, inv.Fingerprint,
	).Scan(&existingID, &existingStatus, &existingDetected)

	if err == nil {
		inv.ID = existingID
		inv.Status = diagnostic.InvestigationStatus(existingStatus)
		if t, parseErr := time.Parse(time.RFC3339, existingDetected); parseErr == nil {
			inv.DetectedAt = t
		}
		inv.SymptomClearedAt = nil
		hist, _ := s.loadStatusHistory(ctx, inv.ID)
		inv.StatusHistory = hist
	} else if !errors.Is(err, sql.ErrNoRows) {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	} else {
		// Assign sequential human-friendly ID (INV-0001...) when inserting a new row.
		var count int
		_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM investigations`).Scan(&count)
		if inv.ID == "" || strings.HasPrefix(inv.ID, "INV-") {
			inv.ID = fmt.Sprintf("INV-%04d", count+1)
		}
		if inv.Status == "" {
			inv.Status = diagnostic.StatusOpen
		}
	}

	payload, err := json.Marshal(inv)
	if err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageMarshalPayloadFailed, err)
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO investigations (
			id, fingerprint, cluster, target_kind, target_namespace, target_name,
			status, severity, health_status, title, payload_json,
			detected_at, updated_at, symptom_cleared_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)
		ON CONFLICT(cluster, fingerprint) DO UPDATE SET
			severity = excluded.severity,
			health_status = excluded.health_status,
			title = excluded.title,
			payload_json = excluded.payload_json,
			updated_at = excluded.updated_at,
			symptom_cleared_at = NULL`,
		inv.ID, inv.Fingerprint, inv.Cluster,
		inv.Target.Kind, inv.Target.Namespace, inv.Target.Name,
		string(inv.Status), string(inv.Severity), string(inv.HealthStatus),
		inv.Title, string(payload),
		inv.DetectedAt.UTC().Format(time.RFC3339),
		inv.UpdatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}

	return inv, nil
}

// MarkMissingSymptomsCleared records symptom_cleared_at when a previously active
// investigation's rules stop firing, WITHOUT automatically closing its status.
func (s *SQLiteStore) MarkMissingSymptomsCleared(ctx context.Context, cluster string, activeFingerprints map[string]bool, observedAt time.Time) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, fingerprint, payload_json FROM investigations WHERE cluster = ? AND status IN ('open', 'investigating') AND symptom_cleared_at IS NULL`,
		cluster,
	)
	if err != nil {
		return fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	defer rows.Close()

	type candidate struct {
		id      string
		payload string
	}
	var toMark []candidate
	for rows.Next() {
		var id, fp, payload string
		if err := rows.Scan(&id, &fp, &payload); err != nil {
			continue
		}
		if !activeFingerprints[fp] {
			toMark = append(toMark, candidate{id: id, payload: payload})
		}
	}
	_ = rows.Close()

	ts := observedAt.UTC()
	tsStr := ts.Format(time.RFC3339)
	for _, c := range toMark {
		var inv diagnostic.Investigation
		if json.Unmarshal([]byte(c.payload), &inv) == nil {
			inv.SymptomClearedAt = &ts
			inv.UpdatedAt = ts
			if b, err := json.Marshal(inv); err == nil {
				_, _ = s.db.ExecContext(ctx,
					`UPDATE investigations SET symptom_cleared_at = ?, updated_at = ?, payload_json = ? WHERE id = ?`,
					tsStr, tsStr, string(b), c.id,
				)
				continue
			}
		}
		_, _ = s.db.ExecContext(ctx,
			`UPDATE investigations SET symptom_cleared_at = ?, updated_at = ? WHERE id = ?`,
			tsStr, tsStr, c.id,
		)
	}
	return nil
}

func (s *SQLiteStore) GetInvestigation(ctx context.Context, id string) (diagnostic.Investigation, error) {
	var payload, status, clearedStr string
	var cleared sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT payload_json, status, symptom_cleared_at FROM investigations WHERE id = ?`,
		id,
	).Scan(&payload, &status, &cleared)
	if errors.Is(err, sql.ErrNoRows) {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageInvestigationNotFound, id)
	}
	if err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	var inv diagnostic.Investigation
	if err := json.Unmarshal([]byte(payload), &inv); err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageUnmarshalPayload, err)
	}
	inv.Status = diagnostic.InvestigationStatus(status)
	if cleared.Valid {
		clearedStr = cleared.String
		if t, parseErr := time.Parse(time.RFC3339, clearedStr); parseErr == nil {
			inv.SymptomClearedAt = &t
		}
	}
	hist, err := s.loadStatusHistory(ctx, id)
	if err == nil {
		inv.StatusHistory = hist
	}
	return inv, nil
}

func (s *SQLiteStore) ListInvestigations(ctx context.Context, filter InvestigationFilter) ([]diagnostic.Investigation, error) {
	var where []string
	var args []any
	if filter.Cluster != "" {
		where = append(where, "cluster = ?")
		args = append(args, filter.Cluster)
	}
	if filter.Namespace != "" && filter.Namespace != "all" {
		where = append(where, "target_namespace = ?")
		args = append(args, filter.Namespace)
	}
	if filter.Severity != "" {
		where = append(where, "LOWER(severity) = LOWER(?)")
		args = append(args, filter.Severity)
	}
	if filter.Status != "" {
		where = append(where, "LOWER(status) = LOWER(?)")
		args = append(args, filter.Status)
	}
	if filter.Kind != "" {
		where = append(where, "LOWER(target_kind) = LOWER(?)")
		args = append(args, filter.Kind)
	}
	if filter.Since > 0 {
		where = append(where, "updated_at >= ?")
		args = append(args, time.Now().UTC().Add(-filter.Since).Format(time.RFC3339))
	}

	query := `SELECT id, payload_json, status, symptom_cleared_at FROM investigations`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += ` ORDER BY updated_at DESC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	defer rows.Close()

	var out []diagnostic.Investigation
	for rows.Next() {
		var id, payload, status string
		var cleared sql.NullString
		if err := rows.Scan(&id, &payload, &status, &cleared); err != nil {
			continue
		}
		var inv diagnostic.Investigation
		if err := json.Unmarshal([]byte(payload), &inv); err != nil {
			continue
		}
		inv.Status = diagnostic.InvestigationStatus(status)
		if cleared.Valid {
			if t, parseErr := time.Parse(time.RFC3339, cleared.String); parseErr == nil {
				inv.SymptomClearedAt = &t
			}
		}
		out = append(out, inv)
	}
	return out, nil
}

func (s *SQLiteStore) TransitionStatus(ctx context.Context, id string, to diagnostic.InvestigationStatus, actor, note string) (diagnostic.Investigation, error) {
	if !diagnostic.ValidInvestigationStatus(to) {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageInvalidStatus, to)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageTxBeginFailed, err)
	}
	defer func() { _ = tx.Rollback() }()

	var current string
	err = tx.QueryRowContext(ctx, `SELECT status FROM investigations WHERE id = ?`, id).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageInvestigationNotFound, id)
	}
	if err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx,
		`UPDATE investigations SET status = ?, updated_at = ? WHERE id = ?`,
		string(to), now, id,
	); err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO investigation_status_history (investigation_id, from_status, to_status, actor, note, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		id, current, string(to), actor, note, now,
	); err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	if err := tx.Commit(); err != nil {
		return diagnostic.Investigation{}, fmt.Errorf(errmsg.StorageTxCommitFailed, err)
	}

	return s.GetInvestigation(ctx, id)
}

func (s *SQLiteStore) loadStatusHistory(ctx context.Context, id string) ([]diagnostic.StatusTransition, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT from_status, to_status, actor, note, created_at FROM investigation_status_history WHERE investigation_id = ? ORDER BY created_at ASC, id ASC`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	defer rows.Close()

	var hist []diagnostic.StatusTransition
	for rows.Next() {
		var from, to, tsStr string
		var actor, note sql.NullString
		if err := rows.Scan(&from, &to, &actor, &note, &tsStr); err != nil {
			continue
		}
		ts, _ := time.Parse(time.RFC3339, tsStr)
		hist = append(hist, diagnostic.StatusTransition{
			From:      diagnostic.InvestigationStatus(from),
			To:        diagnostic.InvestigationStatus(to),
			Actor:     actor.String,
			Note:      note.String,
			Timestamp: ts,
		})
	}
	return hist, nil
}

