package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GoArmGo/number-service/internal/config"
	handlerhttp "github.com/GoArmGo/number-service/internal/handler/handlerhttp"
	"github.com/GoArmGo/number-service/internal/repository"
	"github.com/GoArmGo/number-service/internal/service"
	"github.com/GoArmGo/number-service/pkg/db"
	"github.com/GoArmGo/number-service/pkg/logger"
)

// main
func main() {
	cfg := config.Load()

	// setup logger
	log := logger.New().Logger
	log.Info("starting", "port", cfg.AppPort)

	pgCfg := db.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	}

	sqlDB, err := db.NewPostgresDB(pgCfg)
	if err != nil {
		log.Error("failed to connect to db", "err", err)
		os.Exit(1)
	}

	repo := repository.NewPostgresNumberRepository(sqlDB)
	svc := service.NewNumberService(repo, log)
	h := handlerhttp.NewNumberHandler(svc, log)
	router := handlerhttp.NewRouter(h)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	idleConnsClosed := make(chan struct{})
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Info("shutdown signal received")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Error("server shutdown failed", "err", err)
		}

		if err := sqlDB.Close(); err != nil {
			log.Error("db close failed", "err", err)
		}
		close(idleConnsClosed)
	}()

	log.Info("http server listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}

	<-idleConnsClosed
	log.Info("server stopped gracefully")
}
