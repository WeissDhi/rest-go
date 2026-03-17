package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"go-test/internal/config"
	"go-test/internal/database"
	"go-test/internal/httpapi"
	"go-test/internal/truck"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	db, err := database.OpenMySQL(cfg)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer db.Close()

	repo := truck.NewRepository(db)
	service := truck.NewService(repo, truck.ServiceOptions{
		CacheTTL:        cfg.TruckCacheTTL,
		CacheStaleTTL:   cfg.TruckCacheStaleTTL,
		RefreshTimeout:  cfg.TruckCacheRefreshTimeout,
		CacheMaxEntries: cfg.TruckCacheMaxEntries,
	})
	handler := truck.NewHandler(service, cfg.QueryTimeout)
	router := httpapi.NewRouter(handler)

	server := &http.Server{
		Addr:              cfg.HTTPAddress(),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("server listening on %s", cfg.HTTPAddress())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Print("server stopped")
}
