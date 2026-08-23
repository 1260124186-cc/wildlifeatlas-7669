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

func buildServer(args []string, logger *observability.Logger, metrics *observability.Metrics) (*http.Server, error) {
	cfg := config.Load(args)
	repo := storage.OpenRepository(context.Background(), cfg.DataPath)
	if cfg.Seed {
		if err := storage.Seed(repo, time.Now().UTC()); err != nil {
			return nil, err
		}
	}
	service, err := catalog.OpenService(context.Background(), repo)
	if err != nil {
		service = catalog.NewService(repo)
	}
	return &http.Server{Addr: cfg.Address, Handler: httpapi.NewServer(service, logger, metrics).Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}, nil
}

func main() {
	logger := observability.NewLogger()
	metrics := &observability.Metrics{}
	server, err := buildServer(os.Args[1:], logger, metrics)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Event("server_started", map[string]any{"address": server.Addr})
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
