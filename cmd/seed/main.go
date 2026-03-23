package main

import (
	"flag"
	"log"

	"github.com/thien/go-product-bench/internal/config"
	"github.com/thien/go-product-bench/internal/product"
)

func main() {
	count := flag.Int("count", 1000, "number of products to seed")
	flag.Parse()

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

	if err := repo.Seed(*count); err != nil {
		log.Fatalf("seed products: %v", err)
	}

	log.Printf("seeded %d products", *count)
}
