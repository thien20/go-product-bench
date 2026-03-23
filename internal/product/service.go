package product

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Repository interface {
	SearchByCategory(ctx context.Context, category string, limit int) ([]Product, error)
}

type Cache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
}

type Service struct {
	repo  Repository
	cache Cache
	ttl   time.Duration
}

type SearchResult struct {
	Count    int       `json:"count"`
	Products []Product `json:"products,omitempty"`
}

func NewService(repo Repository, cache Cache, ttl time.Duration) *Service {
	return &Service{
		repo:  repo,
		cache: cache,
		ttl:   ttl,
	}
}

func (s *Service) SearchRaw(ctx context.Context, category string, limit int) ([]Product, error) {
	return s.repo.SearchByCategory(ctx, strings.ToLower(category), limit)
}

func (s *Service) SearchCached(ctx context.Context, category string, limit int, includeProducts bool) (SearchResult, string, error) {
	key := cacheKey(category, limit, includeProducts)

	cached, err := s.cache.Get(ctx, key)
	if err == nil && cached != "" {
		var result SearchResult
		if err := json.Unmarshal([]byte(cached), &result); err == nil {
			return result, "cache", nil
		}
	}

	products, err := s.repo.SearchByCategory(ctx, strings.ToLower(category), limit)
	if err != nil {
		return SearchResult{}, "", err
	}

	result := SearchResult{Count: len(products)}
	if includeProducts {
		result.Products = products
	}

	payload, err := json.Marshal(result)
	if err == nil {
		_ = s.cache.Set(ctx, key, string(payload), s.ttl)
	}

	return result, "db", nil
}

func cacheKey(category string, limit int, includeProducts bool) string {
	return fmt.Sprintf(
		"products:category:%s:limit:%d:include_products:%t",
		strings.ToLower(category),
		limit,
		includeProducts,
	)
}
