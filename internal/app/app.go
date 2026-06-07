package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"maiscont/internal/config"
	"maiscont/internal/conversion"
	"maiscont/internal/database"
	httpdelivery "maiscont/internal/delivery/http"
	"maiscont/internal/repository"
	"maiscont/internal/service"
)

func Run(ctx context.Context, logger *slog.Logger) error {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Warn("database unavailable at startup; readiness will fail until it is available", "error", err)
	}
	if pool != nil {
		defer pool.Close()
		if err := database.Migrate(ctx, pool, "migrations"); err != nil {
			return err
		}
	}

	storage, err := service.NewLocalStorage(cfg.UploadDir, cfg.StorageDir)
	if err != nil {
		return err
	}

	handler := httpdelivery.NewHandler(httpdelivery.Dependencies{
		Config:    cfg,
		Logger:    logger,
		DB:        pool,
		Storage:   storage,
		Processor: service.NewProcessor(cfg.StorageDir),
		Converter: conversion.NewManager(cfg.StorageDir),
		Files:     repository.NewFileRepository(pool),
	})

	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%s", cfg.AppHost, cfg.AppPort),
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       5 * time.Minute,
		WriteTimeout:      5 * time.Minute,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("starting server", "addr", server.Addr, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		logger.Info("shutting down server")
		return server.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}
