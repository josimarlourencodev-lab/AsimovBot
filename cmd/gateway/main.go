package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"asimovbot/internal/config"
	"asimovbot/internal/core"
	"asimovbot/internal/httpapi"
	"asimovbot/internal/plugins"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		log.Fatal(err)
	}

	manager := plugins.NewManager(cfg)
	if err := manager.Load(); err != nil {
		log.Fatal(err)
	}
	defer manager.Close()

	engine := core.New(cfg, manager)
	server := &http.Server{
		Addr:    cfg.Listen,
		Handler: httpapi.New(cfg, engine, manager).Handler(),
	}

	go func() {
		log.Printf("gateway Go em %s", cfg.Listen)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeouts.ShutdownSeconds)*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}
