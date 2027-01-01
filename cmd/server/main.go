package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/andrearcaina/andrearcaina.github.io/internal/api"
	"github.com/andrearcaina/andrearcaina.github.io/internal/config"
	"github.com/andrearcaina/andrearcaina.github.io/internal/logger"
	"github.com/andrearcaina/andrearcaina.github.io/internal/web"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/sync/errgroup"
)

func newServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	appLogger := logger.New()
	cfg := config.New()

	apiHandler := api.NewHandler(cfg, appLogger)
	defer apiHandler.Close()
	server := newServer(cfg.Port, web.NewHandler(cfg).ServeRoutes(appLogger, apiHandler))
	metricsServer := newServer(cfg.MetricsPort, promhttp.Handler())

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		appLogger.Info(ctx, "andrearcaina site listening", "port", cfg.Port, "static_dir", cfg.StaticDir)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	})

	g.Go(func() error {
		appLogger.Info(ctx, "metrics server listening", "port", cfg.MetricsPort)
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	})

	g.Go(func() error {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdown); err != nil {
			return err
		}

		return metricsServer.Shutdown(shutdown)
	})

	if err := g.Wait(); err != nil {
		appLogger.Error(context.Background(), "site server exited with error", "error", err)
		os.Exit(1)
	}

	appLogger.Info(context.Background(), "site server exited cleanly")
}
