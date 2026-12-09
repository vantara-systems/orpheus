package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/hiroshiyoka/orpheus/internal/api"
	"github.com/hiroshiyoka/orpheus/internal/collector"
	"github.com/hiroshiyoka/orpheus/internal/config"
	"github.com/hiroshiyoka/orpheus/internal/storage"
)

func main() {
	cfg := config.Load()
	db, err := storage.Open(cfg.DBPath, "migrations/0001_init.sql")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go collector.Run(ctx, db, collector.Ping, cfg.FailureThreshold, cfg.TelegramBotToken, cfg.TelegramChatID, nil, 10*time.Second)
	go collector.StartCloudflareCollector(ctx, db, cfg.CloudflareAPIToken, time.Hour, cfg.TelegramBotToken, cfg.TelegramChatID, nil)

	go collector.StartHeartbeat(ctx, cfg.HeartbeatURL, time.Minute)
	go collector.StartRetention(ctx, db, time.Duration(cfg.RetentionDays)*24*time.Hour, time.Hour)

	router := api.NewRouter(db, cfg.CloudflareAPIToken)
	srv := &http.Server{Addr: ":8080", Handler: router}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(shutdownCtx)
}
