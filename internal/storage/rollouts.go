package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

func (s *SQLiteStore) RecordRolloutChange(ctx context.Context, cluster string, wl diagnostic.WorkloadInfo, observedAt time.Time) error {
	imagesJSON, err := json.Marshal(wl.Images)
	if err != nil {
		imagesJSON = []byte("[]")
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT OR IGNORE INTO rollout_snapshots (
			cluster, namespace, kind, name, revision, images_json, replicas, observed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		cluster, wl.Namespace, wl.Kind, wl.Name,
		wl.Revision, string(imagesJSON), wl.Desired,
		observedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	return nil
}

func (s *SQLiteStore) ListRolloutHistory(ctx context.Context, cluster, namespace, kind, name string) ([]diagnostic.RolloutSnapshot, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, namespace, kind, name, revision, images_json, replicas, observed_at
		FROM rollout_snapshots
		WHERE cluster = ? AND namespace = ? AND LOWER(kind) = LOWER(?) AND name = ?
		ORDER BY observed_at DESC, id DESC`,
		cluster, namespace, kind, name,
	)
	if err != nil {
		return nil, fmt.Errorf(errmsg.StorageQueryFailed, err)
	}
	defer rows.Close()

	var out []diagnostic.RolloutSnapshot
	for rows.Next() {
		var rs diagnostic.RolloutSnapshot
		var imagesJSON, tsStr string
		if err := rows.Scan(&rs.ID, &rs.Namespace, &rs.Kind, &rs.Name, &rs.Revision, &imagesJSON, &rs.Replicas, &tsStr); err != nil {
			continue
		}
		_ = json.Unmarshal([]byte(imagesJSON), &rs.Images)
		rs.ObservedAt, _ = time.Parse(time.RFC3339, tsStr)
		out = append(out, rs)
	}
	return out, nil
}

