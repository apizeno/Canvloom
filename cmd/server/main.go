package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/apizeno/Canvloom/internal/app"
	"github.com/apizeno/Canvloom/internal/config"
)

func main() {
	ctx := context.Background()
	cfg := config.Load()

	application, err := app.New(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to initialize canvloom: %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Canvloom server listening on http://%s", cfg.Addr)
		if err := application.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Fatalf("server error: %v", err)
	case sig := <-sigCh:
		log.Printf("received signal %s, shutting down...", sig)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := application.Close(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown error: %v", err)
	}
	log.Println("Canvloom server stopped")
}
