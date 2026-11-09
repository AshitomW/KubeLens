package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AshitomW/KubeLens/pkg/diagnostic"
)

func TestSQLiteStore_InvestigationLifecycleNoAutoClose(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenSQLite(filepath.Join(dir, "test.db"), 24*time.Hour)
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer store.Close()

	now := time.Now().UTC().Truncate(time.Second)
	inv := diagnostic.Investigation{
		SchemaVersion: diagnostic.SchemaVersion,
		ID:            "INV-TEMP1",
		Fingerprint:   "fp-oom-api",
		Cluster:       "prod",
		Target:        diagnostic.ResourceRef{Kind: "Deployment", Namespace: "production", Name: "api-service"},
		Status:        diagnostic.StatusOpen,
		Severity:      diagnostic.SeverityCritical,
		HealthStatus:  diagnostic.HealthDegraded,
		Title:         "OOMKilled detected",
		DetectedAt:    now.Add(-5 * time.Minute),
		UpdatedAt:     now,
	}

	ctx := context.Background()
	saved, err := store.UpsertInvestigation(ctx, inv)
	if err != nil {
		t.Fatalf("UpsertInvestigation failed: %v", err)
	}
	if saved.ID != "INV-0001" {
		t.Fatalf("expected INV-0001, got %q", saved.ID)
	}

	// Re-upserting same fingerprint updates without duplicating.
	inv.UpdatedAt = now.Add(time.Minute)
	inv.Title = "OOMKilled detected (updated)"
	saved2, err := store.UpsertInvestigation(ctx, inv)
	if err != nil {
		t.Fatalf("second UpsertInvestigation failed: %v", err)
	}
	if saved2.ID != saved.ID {
		t.Fatalf("expected dedup ID %q, got %q", saved.ID, saved2.ID)
	}

	// Symptom disappearance records SymptomClearedAt but MUST NOT auto-close status.
	if err := store.MarkMissingSymptomsCleared(ctx, "prod", map[string]bool{}, now.Add(2*time.Minute)); err != nil {
		t.Fatalf("MarkMissingSymptomsCleared failed: %v", err)
	}
	fetched, err := store.GetInvestigation(ctx, saved.ID)
	if err != nil {
		t.Fatalf("GetInvestigation failed: %v", err)
	}
	if fetched.Status != diagnostic.StatusOpen {
		t.Fatalf("investigation must not auto-close; got status %q", fetched.Status)
	}
	if fetched.SymptomClearedAt == nil {
		t.Fatal("expected SymptomClearedAt to be set")
	}

	// Explicit status transition records audit history.
	updated, err := store.TransitionStatus(ctx, saved.ID, diagnostic.StatusInvestigating, "alice", "checking memory profile")
	if err != nil {
		t.Fatalf("TransitionStatus failed: %v", err)
	}
	if updated.Status != diagnostic.StatusInvestigating {
		t.Fatalf("expected investigating, got %q", updated.Status)
	}
	if len(updated.StatusHistory) != 1 || updated.StatusHistory[0].Actor != "alice" {
		t.Fatalf("expected audit history entry, got %+v", updated.StatusHistory)
	}
}

func TestSQLiteStore_EventsAndRollouts(t *testing.T) {
	store, err := OpenSQLite(":memory:", 24*time.Hour)
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	err = store.UpsertEvents(ctx, "prod", []diagnostic.EventInfo{
		{
			ID: "ev-1", Namespace: "production", Type: "Warning", Reason: "OOMKilled",
			Message:        "Container killed",
			InvolvedObject: diagnostic.ResourceRef{Kind: "Pod", Namespace: "production", Name: "api-1"},
			Count:          2, FirstTimestamp: now.Add(-10 * time.Minute), LastTimestamp: now,
		},
	})
	if err != nil {
		t.Fatalf("UpsertEvents failed: %v", err)
	}

	events, meta, err := store.QueryEvents(ctx, EventFilter{Cluster: "prod", Namespace: "production", Reason: "OOMKilled"})
	if err != nil {
		t.Fatalf("QueryEvents failed: %v", err)
	}
	if len(events) != 1 || events[0].Reason != "OOMKilled" {
		t.Fatalf("unexpected events: %+v", events)
	}
	if meta.OldestStoredAt == nil {
		t.Fatal("expected RetentionMeta.OldestStoredAt")
	}

	wl := diagnostic.WorkloadInfo{Kind: "Deployment", Namespace: "production", Name: "api-service", Revision: "3", Images: []string{"api:v3"}, Desired: 3}
	if err := store.RecordRolloutChange(ctx, "prod", wl, now); err != nil {
		t.Fatalf("RecordRolloutChange failed: %v", err)
	}
	// Duplicate identical revision should be ignored by UNIQUE constraint.
	if err := store.RecordRolloutChange(ctx, "prod", wl, now.Add(time.Minute)); err != nil {
		t.Fatalf("duplicate RecordRolloutChange failed: %v", err)
	}
	hist, err := store.ListRolloutHistory(ctx, "prod", "production", "Deployment", "api-service")
	if err != nil {
		t.Fatalf("ListRolloutHistory failed: %v", err)
	}
	if len(hist) != 1 {
		t.Fatalf("expected 1 deduplicated rollout snapshot, got %d", len(hist))
	}
}

