package main

import (
	"context"
	"errors"
	"net/http"

	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/solotonium/messagebox/internal/config"
	"github.com/solotonium/messagebox/internal/gcp"
	"github.com/solotonium/messagebox/internal/handler"
	"github.com/solotonium/messagebox/internal/service"
)

func main() {
	// Load config and logging
	cfg := config.MustLoad()
	setupLogging(cfg)

	ctx := context.Background()
	cloud := gcp.MustCreateClient(ctx, cfg.ProjectID)

	svc := service.New(cloud.Firestore())
	restAPI := handler.New(svc)

	srv := newHTTPServer(cfg, restAPI)

	killSig := make(chan os.Signal, 1)
	signal.Notify(killSig, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	errCh := make(chan error, 1)
	go func() {
		slog.Info("Service listening", "address", cfg.ServiceAddress)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	// Wait for signal or server error
	select {
	case <-killSig:
		slog.Info("shutting down service")
	case err := <-errCh:
		if err != nil {
			slog.Error("server error", "error", err)
		}
	}

	// Graceful shutdown
	cxlCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(cxlCtx); err != nil {
		slog.Error("server shutdown error", "error", err)
	}

	cloud.Shutdown(cxlCtx)
	slog.Info("shutdown complete")
}

func setupLogging(cfg *config.Config) {
	level := slog.LevelInfo
	if cfg.Debug {
		level = slog.LevelDebug
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	if cfg.Debug {
		slog.Debug("debug mode enabled")
	}
}

func newHTTPServer(cfg *config.Config, h *handler.Handler) *http.Server {
	mux := http.NewServeMux()

	// App routes
	h.RegisterRoutes(mux)

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("I'm healthy"))
	})

	return &http.Server{
		Addr:         cfg.ServiceAddress,
		Handler:      mux,
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
		// Optional: harden slowloris protection if available in config
		// ReadHeaderTimeout: time.Second * 5,
	}
}
