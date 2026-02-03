package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"smokeping-go/internal/api"
	"smokeping-go/internal/config"
	"smokeping-go/internal/metrics"
	"smokeping-go/internal/probe"
	"smokeping-go/internal/scheduler"
	"smokeping-go/internal/store"
)

const defaultHTTPAddr = ":8080"

func main() {
	configPath := flag.String("config", "config.yaml", "Path to config YAML")
	httpAddr := flag.String("http", defaultHTTPAddr, "HTTP listen address")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	storeBackend := store.RRDToolStore{DataDir: cfg.DataDir, StepValue: cfg.Interval}
	for _, target := range cfg.Targets {
		if err := storeBackend.InitTarget(target.Name); err != nil {
			logger.Error("failed to init rrd", "target", target.Name, "error", err)
			os.Exit(1)
		}
	}

	probeRunner := probe.PingProbe{}
	runner := &targetRunner{
		Targets: cfg.Targets,
		Probe:   probeRunner,
		Store:   storeBackend,
		Logger:  logger,
	}

	registry := metrics.NewRegistry()
	runner.Metrics = registry
	metricsHandler := registry.Handler()

	mux := http.NewServeMux()
	apiServer := api.Server{Store: storeBackend, Targets: cfg.Targets}
	apiServer.Register(mux)
	mux.Handle("/metrics", metricsHandler)

	server := &http.Server{Addr: *httpAddr, Handler: mux}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	go func() {
		logger.Info("http server listening", "addr", *httpAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "error", err)
		}
	}()

	schedulerRunner := scheduler.Scheduler{Interval: cfg.Interval, Runner: runner}
	logger.Info("starting scheduler", "interval", cfg.Interval.String())
	schedulerRunner.Start(ctx)
}

type targetRunner struct {
	Targets []config.Target
	Probe   probe.Probe
	Store   store.Store
	Logger  *slog.Logger
	Metrics *metrics.Registry
}

func (r *targetRunner) RunOnce(ctx context.Context) {
	sem := make(chan struct{}, len(r.Targets))
	var wg sync.WaitGroup
	for _, target := range r.Targets {
		sem <- struct{}{}
		t := target
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			r.runTarget(ctx, t)
		}()
	}
	wg.Wait()
}

func (r *targetRunner) runTarget(ctx context.Context, target config.Target) {
	r.Metrics.IncProbe(target.Name)
	probeTarget := probe.Target{
		Name:     target.Name,
		Host:     target.Host,
		Count:    target.Count,
		Timeout:  target.Timeout,
		Interval: target.Interval,
	}
	maxDuration := time.Duration(target.Count)*target.Timeout + time.Duration(target.Count)*target.Interval
	if maxDuration <= 0 {
		maxDuration = r.Store.Step()
	}
	probeCtx, cancel := context.WithTimeout(ctx, maxDuration)
	defer cancel()

	resultCh := make(chan probe.Result, 1)
	go func() {
		resultCh <- r.Probe.Run(probeTarget)
	}()

	var result probe.Result
	select {
	case <-probeCtx.Done():
		result = probe.Result{Err: probeCtx.Err(), Duration: maxDuration, LossPct: 100}
	case result = <-resultCh:
	}

	r.Metrics.ObserveDuration(target.Name, result.Duration.Seconds())
	if result.Err != nil {
		r.Metrics.IncFailure(target.Name)
	}

	loss := result.LossPct
	timestamp := time.Now().Unix()
	if err := r.Store.Update(target.Name, timestamp, result.RTTMillis, loss); err != nil {
		r.Logger.Error("rrd update failed", "target", target.Name, "error", err)
	}

	r.Logger.Info("probe result",
		"target", target.Name,
		"host", target.Host,
		"rtt_ms", result.RTTMillis,
		"loss_pct", loss,
		"duration_ms", result.Duration.Milliseconds(),
		"error", result.Err,
	)
}
