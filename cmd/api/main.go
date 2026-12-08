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

	"github.com/RKS-ai-coder/flowforge/internal/api"
	"github.com/RKS-ai-coder/flowforge/internal/config"
	"github.com/RKS-ai-coder/flowforge/internal/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	log := logger.New(cfg.Environment)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", api.HealthHandler)

	server := &http.Server{
		Addr:              cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Info("FlowForge API starting",
			"port", cfg.Port,
			"environment", cfg.Environment,
		)

		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
			return
		}
		serverErrors <- nil
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case err := <-serverErrors:
		if err != nil {
			log.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
		return

	case sig := <-stop:
		log.Info("Shutdown signal received", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("Graceful shutdown failed", "error", err)

		if closeErr := server.Close(); closeErr != nil {
			log.Error("Forced shutdown failed", "error", closeErr)
		}
	}

	<-serverErrors
	log.Info("FlowForge API stopped")
}
