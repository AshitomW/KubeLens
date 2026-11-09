package storage

// Schema migrations run strictly in order on startup.
var migrations = []string{
	`CREATE TABLE IF NOT EXISTS events (
		id TEXT PRIMARY KEY,
		cluster TEXT NOT NULL,
		namespace TEXT NOT NULL,
		uid TEXT,
		involved_kind TEXT NOT NULL,
		involved_name TEXT NOT NULL,
		type TEXT NOT NULL,
		reason TEXT NOT NULL,
		message TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 1,
		first_seen TEXT NOT NULL,
		last_seen TEXT NOT NULL,
		source TEXT,
		recorded_at TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_events_cluster_last ON events (cluster, last_seen DESC);
	CREATE INDEX IF NOT EXISTS idx_events_involved ON events (cluster, namespace, involved_kind, involved_name);

	CREATE TABLE IF NOT EXISTS rollout_snapshots (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cluster TEXT NOT NULL,
		namespace TEXT NOT NULL,
		kind TEXT NOT NULL,
		name TEXT NOT NULL,
		revision TEXT NOT NULL,
		images_json TEXT NOT NULL,
		replicas INTEGER NOT NULL,
		observed_at TEXT NOT NULL,
		UNIQUE(cluster, namespace, kind, name, revision, images_json, replicas)
	);
	CREATE INDEX IF NOT EXISTS idx_rollouts_lookup ON rollout_snapshots (cluster, namespace, kind, name, observed_at DESC);

	CREATE TABLE IF NOT EXISTS investigations (
		id TEXT PRIMARY KEY,
		fingerprint TEXT NOT NULL,
		cluster TEXT NOT NULL,
		target_kind TEXT NOT NULL,
		target_namespace TEXT NOT NULL,
		target_name TEXT NOT NULL,
		status TEXT NOT NULL,
		severity TEXT NOT NULL,
		health_status TEXT NOT NULL,
		title TEXT NOT NULL,
		payload_json TEXT NOT NULL,
		detected_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		symptom_cleared_at TEXT,
		UNIQUE(cluster, fingerprint)
	);
	CREATE INDEX IF NOT EXISTS idx_investigations_status ON investigations (cluster, status, updated_at DESC);

	CREATE TABLE IF NOT EXISTS investigation_status_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		investigation_id TEXT NOT NULL,
		from_status TEXT NOT NULL,
		to_status TEXT NOT NULL,
		actor TEXT,
		note TEXT,
		created_at TEXT NOT NULL,
		FOREIGN KEY (investigation_id) REFERENCES investigations(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_inv_hist ON investigation_status_history (investigation_id, created_at ASC);`,
}

