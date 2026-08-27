package main

import (
	"context"
	"errors"
	"example.com/wildlifeatlas/internal/catalog"
	"example.com/wildlifeatlas/internal/config"
	"example.com/wildlifeatlas/internal/httpapi"
	"example.com/wildlifeatlas/internal/observability"
	"example.com/wildlifeatlas/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load(os.Args[1:])
	logger := observability.NewLogger()
	metrics := &observability.Metrics{}
	repo := storage.NewJSONStore(cfg.DataPath)
	if cfg.Seed {
		if err := storage.Seed(repo, time.Now().UTC()); err != nil {
			log.Fatal(err)
		}
	}
	service := catalog.NewService(repo)
	server := &http.Server{Addr: cfg.Address, Handler: httpapi.NewServer(service, logger, metrics).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Event("server_started", map[string]any{"address": cfg.Address, "data": cfg.DataPath})
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
