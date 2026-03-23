package product

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	calls    int
	products []Product
	err      error
}

func (f *fakeRepo) SearchByCategory(_ context.Context, _ string, _ int) ([]Product, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.products, nil
}

type fakeCache struct {
	values map[string]string
	err    error
}

func (f *fakeCache) Get(_ context.Context, key string) (string, error) {
	if f.err != nil {
		return "", f.err
	}

	value, ok := f.values[key]
	if !ok {
		return "", errors.New("cache miss")
	}

	return value, nil
}

func (f *fakeCache) Set(_ context.Context, key, value string, _ time.Duration) error {
	if f.values == nil {
		f.values = map[string]string{}
	}
	f.values[key] = value
	return nil
}

func TestSearchCachedMissThenHit(t *testing.T) {
	repo := &fakeRepo{
		products: []Product{
			{ID: 1, SKU: "SKU-000001", Category: "electronics"},
		},
	}
	cache := &fakeCache{values: map[string]string{}}
	service := NewService(repo, cache, 10*time.Second)

	first, firstSource, err := service.SearchCached(context.Background(), "electronics", 20, true)
	if err != nil {
		t.Fatalf("first search: %v", err)
	}

	second, secondSource, err := service.SearchCached(context.Background(), "electronics", 20, true)
	if err != nil {
		t.Fatalf("second search: %v", err)
	}

	if firstSource != "db" {
		t.Fatalf("expected first source to be db, got %s", firstSource)
	}

	if secondSource != "cache" {
		t.Fatalf("expected second source to be cache, got %s", secondSource)
	}

	if repo.calls != 1 {
		t.Fatalf("expected repo to be called once, got %d", repo.calls)
	}

	if len(first.Products) != 1 || len(second.Products) != 1 {
		t.Fatalf("expected one product from each call")
	}

	if first.Count != 1 || second.Count != 1 {
		t.Fatalf("expected one counted product from each call")
	}
}

func TestSearchRawAlwaysHitsRepository(t *testing.T) {
	repo := &fakeRepo{
		products: []Product{
			{ID: 7, SKU: "SKU-000007", Category: "books"},
		},
	}
	cache := &fakeCache{values: map[string]string{}}
	service := NewService(repo, cache, 10*time.Second)

	if _, err := service.SearchRaw(context.Background(), "books", 10); err != nil {
		t.Fatalf("first raw search: %v", err)
	}

	if _, err := service.SearchRaw(context.Background(), "books", 10); err != nil {
		t.Fatalf("second raw search: %v", err)
	}

	if repo.calls != 2 {
		t.Fatalf("expected repo to be called twice, got %d", repo.calls)
	}
}

func TestSearchCachedSummaryMissThenHit(t *testing.T) {
	repo := &fakeRepo{
		products: []Product{
			{ID: 1, SKU: "SKU-000001", Category: "electronics"},
			{ID: 2, SKU: "SKU-000002", Category: "electronics"},
		},
	}
	cache := &fakeCache{values: map[string]string{}}
	service := NewService(repo, cache, 10*time.Second)

	first, firstSource, err := service.SearchCached(context.Background(), "electronics", 20, false)
	if err != nil {
		t.Fatalf("first summary search: %v", err)
	}

	second, secondSource, err := service.SearchCached(context.Background(), "electronics", 20, false)
	if err != nil {
		t.Fatalf("second summary search: %v", err)
	}

	if firstSource != "db" {
		t.Fatalf("expected first summary source to be db, got %s", firstSource)
	}

	if secondSource != "cache" {
		t.Fatalf("expected second summary source to be cache, got %s", secondSource)
	}

	if repo.calls != 1 {
		t.Fatalf("expected repo to be called once, got %d", repo.calls)
	}

	if first.Count != 2 || second.Count != 2 {
		t.Fatalf("expected two counted products from each call")
	}

	if len(first.Products) != 0 || len(second.Products) != 0 {
		t.Fatalf("expected summary responses to omit products")
	}
}
