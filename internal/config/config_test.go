package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := `
http:
  addr: ":9090"
database:
  url: "postgres://postgres:postgres@localhost:15432/productbench?sslmode=disable"
redis:
  addr: "localhost:16379"
  password: ""
  db: 3
cache:
  ttl: 45s
`

	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	cfg, err := loadFile(path)
	if err != nil {
		t.Fatalf("load file: %v", err)
	}

	if cfg.HTTP.Addr != ":9090" {
		t.Fatalf("expected http addr to be :9090, got %q", cfg.HTTP.Addr)
	}

	if cfg.Database.URL == "" {
		t.Fatalf("expected database url to be loaded")
	}

	if cfg.Redis.DB != 3 {
		t.Fatalf("expected redis db to be 3, got %d", cfg.Redis.DB)
	}

	if cfg.Cache.TTL.Duration != 45*time.Second {
		t.Fatalf("expected cache ttl to be 45s, got %s", cfg.Cache.TTL.Duration)
	}
}

func TestLoadFileRejectsInvalidDuration(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	content := `
http:
  addr: ":8080"
database:
  url: "postgres://postgres:postgres@localhost:15432/productbench?sslmode=disable"
redis:
  addr: "localhost:16379"
  password: ""
  db: 0
cache:
  ttl: "later"
`

	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	if _, err := loadFile(path); err == nil {
		t.Fatalf("expected invalid duration error")
	}
}
