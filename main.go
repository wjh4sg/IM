package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"

	"go-im/internal/buildinfo"
	"go-im/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(shutdownCtx, cfg); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfg config.Config) error {
	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return err
	}

	return serve(ctx, listener, cfg)
}

func serve(ctx context.Context, listener net.Listener, cfg config.Config) error {
	app := NewServer(cfg.HistoryLimit)
	httpServer := &http.Server{
		Handler: app.Handler(),
	}

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		log.Printf("shutdown signal received, stopping server")
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}()

	info := buildinfo.Current()
	log.Printf("starting %s version=%s commit=%s builtAt=%s", info.Name, info.Version, info.Commit, info.BuiltAt)
	log.Printf("%s listening on http://%s", info.Name, listener.Addr().String())

	err := httpServer.Serve(listener)
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
