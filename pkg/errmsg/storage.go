package errmsg

// SQLite storage, migration, and investigation lifecycle error messages.
const (
	StorageCreateDirFailed       = "unable to create database directory %q: %w"
	StorageOpenFailed            = "unable to open sqlite database %q: %w"
	StoragePragmaFailed          = "unable to configure sqlite pragmas: %w"
	StorageMigrationFailed       = "sqlite migration %d failed: %w"
	StorageInvalidStatus         = "invalid investigation status %q"
	StorageInvestigationNotFound = "investigation %q not found"
	StorageMarshalPayloadFailed  = "unable to marshal investigation payload: %w"
	StorageUnmarshalPayload      = "unable to unmarshal investigation payload: %w"
	StorageQueryFailed           = "database query failed: %w"
	StorageTxBeginFailed         = "unable to begin database transaction: %w"
	StorageTxCommitFailed        = "unable to commit database transaction: %w"
)

