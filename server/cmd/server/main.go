package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"slurm-web/server/internal/config"
	"slurm-web/server/internal/pkg/collector"
	dbpkg "slurm-web/server/internal/repository"
	"slurm-web/server/internal/router"
)

func main() {
	// Load config
	cfgPath := "config/config.yaml"
	if v := os.Getenv("CONFIG_PATH"); v != "" {
		cfgPath = v
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Init database
	if err := dbpkg.Init(&cfg.Database); err != nil {
		log.Fatalf("Failed to init database: %v", err)
	}
	log.Println("Database connected")

	// Start resource collector
	collector.StartCollector(cfg)

	// Setup router
	r := router.Setup(cfg)

	// Graceful shutdown
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		log.Printf("Server starting on %s", addr)
		if err := r.Run(addr); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")
	time.Sleep(time.Second)
}
