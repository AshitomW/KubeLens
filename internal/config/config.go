package config

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// Config holds shared runtime configuration for both CLI and server modes.
type Config struct {
	Kubeconfig     string
	Context        string
	Namespace      string
	AllNamespaces  bool
	ServerURL      string
	ListenAddr     string
	DBPath         string
	MetricsSource  string
	PrometheusURL  string
	Since          time.Duration
	NoColor        bool
	Debug          bool
	EventRetention time.Duration
	SyncInterval   time.Duration
}

// Default returns baseline configuration values.
func Default() Config {
	home, _ := os.UserHomeDir()
	dbPath := "kubelens.db"
	if home != "" {
		dbPath = filepath.Join(home, ".kubelens", "kubelens.db")
	}

	return Config{
		AllNamespaces:  true,
		ListenAddr:     ":8080",
		DBPath:         dbPath,
		MetricsSource:  "auto",
		Since:          time.Hour,
		NoColor:        os.Getenv("NO_COLOR") != "",
		EventRetention: 7 * 24 * time.Hour,
		SyncInterval:   15 * time.Second,
	}
}

// NewLogger constructs a structured slog logger writing to w (typically os.Stderr)
// so stdout remains clean for tables, JSON, and YAML output.
func NewLogger(debug bool, w io.Writer) *slog.Logger {
	if w == nil {
		w = os.Stderr
	}
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

