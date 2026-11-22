package commands

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/AshitomW/KubeLens/internal/api"
	"github.com/AshitomW/KubeLens/internal/collector"
	"github.com/AshitomW/KubeLens/internal/config"
	"github.com/AshitomW/KubeLens/internal/kubernetes"
	"github.com/AshitomW/KubeLens/internal/metrics"
	"github.com/AshitomW/KubeLens/internal/storage"
	"github.com/AshitomW/KubeLens/pkg/diagnostic"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/rules"
	"github.com/AshitomW/KubeLens/pkg/diagnostic/timeline"
	"github.com/AshitomW/KubeLens/pkg/errmsg"
)

type runtimeController struct {
	mu           sync.RWMutex
	kubeconfig   string
	prometheusURL string
	informer     *collector.InformerManager
	store        storage.Store
	engine       *diagnostic.Engine
	hub          *collector.Hub
	ctxCancel    context.CancelFunc
	syncInterval time.Duration
	retention    time.Duration
}

func (rc *runtimeController) Latest() *diagnostic.ClusterSnapshot {
	rc.mu.RLock()
	inf := rc.informer
	rc.mu.RUnlock()
	if inf == nil {
		return nil
	}
	return inf.Latest()
}

func (rc *runtimeController) Refresh(ctx context.Context) (*diagnostic.ClusterSnapshot, error) {
	rc.mu.RLock()
	inf := rc.informer
	rc.mu.RUnlock()
	if inf == nil {
		return nil, nil
	}
	return inf.Refresh(ctx)
}

func (rc *runtimeController) ListContexts() ([]kubernetes.ContextInfo, string, error) {
	ctxs, cur, err := kubernetes.ListContexts(rc.kubeconfig)
	rc.mu.RLock()
	if inf := rc.informer; inf != nil {
		if snap := inf.Latest(); snap != nil && snap.ContextName != "" {
			cur = snap.ContextName
		}
	}
	rc.mu.RUnlock()
	return ctxs, cur, err
}

func (rc *runtimeController) SelectContext(ctx context.Context, contextName string) error {
	bundle, err := kubernetes.NewClient(rc.kubeconfig, contextName)
	if err != nil {
		return err
	}
	var mp metrics.Provider = metrics.UnavailableProvider{Reason: errmsg.MetricsServerNotInitialized}
	if bundle.MetricsClient != nil {
		mp = metrics.NewMetricsServerProvider(bundle.MetricsClient)
	}
	newInf := collector.NewInformerManager(bundle.Clientset, mp, bundle.ClusterName, bundle.ContextName, bundle.APIServer)
	if err := newInf.Start(ctx); err != nil {
		return err
	}

	rc.mu.Lock()
	old := rc.informer
	rc.informer = newInf
	rc.mu.Unlock()
	if old != nil {
		old.Stop()
	}
	rc.reconcile(ctx)
	return nil
}

func (rc *runtimeController) reconcile(ctx context.Context) {
	snap, err := rc.Refresh(ctx)
	if err != nil || snap == nil {
		return
	}
	now := time.Now().UTC()
	if rc.store != nil {
		_ = rc.store.UpsertEvents(ctx, snap.ClusterName, snap.Events)
		_ = rc.store.PruneOldEvents(ctx, rc.retention)
		for _, wl := range snap.Workloads {
			_ = rc.store.RecordRolloutChange(ctx, snap.ClusterName, wl, now)
		}
	}
	invs, _ := rc.engine.InvestigateAll(ctx, snap)
	activeFPs := make(map[string]bool, len(invs))
	for _, inv := range invs {
		activeFPs[inv.Fingerprint] = true
		if rc.store != nil {
			_, _ = rc.store.UpsertInvestigation(ctx, inv)
		}
	}
	if rc.store != nil {
		_ = rc.store.MarkMissingSymptomsCleared(ctx, snap.ClusterName, activeFPs, now)
	}
	rc.hub.Publish(collector.DeltaEvent{
		Type:      "snapshot_updated",
		Timestamp: now.Format(time.RFC3339),
	})
}

func newServeCommand(opts *RootOptions) *cobra.Command {
	defaults := config.Default()
	var listenAddr, dbPath, prometheusURL string
	var syncInterval, retention time.Duration

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the KubeLens REST API and SSE server for the Web UI and remote CLI",
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger := config.NewLogger(opts.Debug, os.Stderr)

			store, err := storage.OpenSQLite(dbPath, retention)
			if err != nil {
				return err
			}
			defer store.Close()

			bundle, err := kubernetes.NewClient(opts.Kubeconfig, opts.Context)
			if err != nil {
				return err
			}

			var mp metrics.Provider = metrics.UnavailableProvider{Reason: errmsg.MetricsServerNotInitialized}
			if bundle.MetricsClient != nil {
				mp = metrics.NewMetricsServerProvider(bundle.MetricsClient)
			}

			var tsProvider metrics.TimeSeriesProvider
			if prometheusURL != "" {
				tsProvider = metrics.NewPrometheusProvider(prometheusURL)
			}

			hub := collector.NewHub()
			eng := diagnostic.NewEngine(rules.DefaultRegistry(), 15*time.Minute, timeline.Build)
			inf := collector.NewInformerManager(bundle.Clientset, mp, bundle.ClusterName, bundle.ContextName, bundle.APIServer)

			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancel()

			if err := inf.Start(ctx); err != nil {
				return err
			}
			defer inf.Stop()

			rc := &runtimeController{
				kubeconfig:    opts.Kubeconfig,
				prometheusURL: prometheusURL,
				informer:      inf,
				store:         store,
				engine:        eng,
				hub:           hub,
				ctxCancel:     cancel,
				syncInterval:  syncInterval,
				retention:     retention,
			}
			rc.reconcile(ctx)

			go func() {
				ticker := time.NewTicker(syncInterval)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						rc.reconcile(ctx)
					}
				}
			}()

			srv := api.NewServer(api.Options{
				Snapshot:       rc,
				Engine:         eng,
				Store:          store,
				Hub:            hub,
				Switcher:       rc,
				TimeSeries:     tsProvider,
				Logger:         logger,
				EventRetention: retention,
				Kubeconfig:     opts.Kubeconfig,
			})

			httpSrv := &http.Server{
				Addr:              listenAddr,
				Handler:           srv,
				ReadHeaderTimeout: 10 * time.Second,
			}

			errCh := make(chan error, 1)
			go func() {
				logger.Info("kubelens api server starting", "addr", listenAddr, "cluster", bundle.ClusterName, "readOnly", true)
				if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					errCh <- fmt.Errorf(errmsg.APIServerListenFailed, listenAddr, err)
				}
				close(errCh)
			}()

			select {
			case <-ctx.Done():
				shutdownCtx, sCancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer sCancel()
				_ = httpSrv.Shutdown(shutdownCtx)
				return nil
			case err := <-errCh:
				return err
			}
		},
	}

	cmd.Flags().StringVar(&listenAddr, "addr", defaults.ListenAddr, "HTTP listen address")
	cmd.Flags().StringVar(&dbPath, "db", defaults.DBPath, "SQLite database path for event retention and investigations")
	cmd.Flags().StringVar(&prometheusURL, "prometheus-url", "", "Optional Prometheus base URL for time-series charts")
	cmd.Flags().DurationVar(&syncInterval, "sync-interval", defaults.SyncInterval, "Diagnostic reconciliation interval")
	cmd.Flags().DurationVar(&retention, "event-retention", defaults.EventRetention, "Local event retention window")
	return cmd
}

