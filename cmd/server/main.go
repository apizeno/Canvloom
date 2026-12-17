package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/apizeno/Canvloom/internal/app"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print Canvloom build version information and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version.Current().String())
		return
	}

	ctx := context.Background()
	cfg := config.Load()

	application, err := app.New(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to initialize canvloom: %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("%s listening on http://%s", version.Current().String(), cfg.Addr)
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
