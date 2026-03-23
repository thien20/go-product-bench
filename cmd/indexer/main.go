package main

import (
	"log"

	"github.com/thien/go-product-bench/internal/config"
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

	if err := repo.CreateCategoryIndex(); err != nil {
		log.Fatalf("create index: %v", err)
	}

	log.Printf("created index idx_products_category_id")
}
