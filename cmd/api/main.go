package main

import (
	"log"
	"net/http"
	"time"

	"github.com/thien/go-product-bench/internal/cache"
	"github.com/thien/go-product-bench/internal/config"
	httpapi "github.com/thien/go-product-bench/internal/httpapi"
	"github.com/thien/go-product-bench/internal/product"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	repo, err := product.NewPostgresRepository(cfg.Database.URL)
	if err != nil {
		log.Fatalf("create repository: %v", err)
	}
	defer repo.Close()

	if err := repo.EnsureSchema(); err != nil {
		log.Fatalf("ensure schema: %v", err)
	}

	cacheStore, err := cache.NewRedisStore(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		log.Fatalf("create redis client: %v", err)
	}
	defer cacheStore.Close()

	service := product.NewService(repo, cacheStore, cfg.Cache.TTL.Duration)
	handler := httpapi.NewHandler(service)

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s", cfg.HTTP.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve http: %v", err)
	}
}
