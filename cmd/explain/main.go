package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/thien/go-product-bench/internal/config"
	"github.com/thien/go-product-bench/internal/product"
)

func main() {
	category := flag.String("category", "electronics", "category to explain")
	limit := flag.Int("limit", 20, "query limit")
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

	plan, err := repo.ExplainSearch(*category, *limit)
	if err != nil {
		log.Fatalf("explain query: %v", err)
	}

	fmt.Println(plan)
}
