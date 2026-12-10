package app

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/apizeno/Canvloom/internal/api"
	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/scheduler"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// App encapsulates the core Canvloom server dependencies.
type App struct {
	Config    config.Config
	DB        *sql.DB
	Scheduler *scheduler.Scheduler
	Server    *http.Server
}

// New initializes storage, migrations, credential store, persistent scheduler, and the HTTP server.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	if err := os.MkdirAll(cfg.AssetsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create assets dir: %w", err)
	}

	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}

	if err := sqlite.Migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}

	creds, err := credential.NewStore(db, cfg.DataDir, cfg.MasterKey)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init credential store: %w", err)
	}

	providerSvc := provider.NewService(db, creds)
	assetSvc := asset.NewService(db, cfg.AssetsDir)
	sched := scheduler.New(db, providerSvc, assetSvc, nil)
	if err := sched.Start(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("start task scheduler: %w", err)
	}

	router := api.NewRouter(cfg, db, creds, sched)
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return &App{
		Config:    cfg,
		DB:        db,
		Scheduler: sched,
		Server:    srv,
	}, nil
}

// Close shuts down the HTTP server, background scheduler, and database handles.
func (a *App) Close(ctx context.Context) error {
	var firstErr error
	if a.Server != nil {
		if err := a.Server.Shutdown(ctx); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if a.Scheduler != nil {
		a.Scheduler.Stop()
	}
	if a.DB != nil {
		if err := a.DB.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
