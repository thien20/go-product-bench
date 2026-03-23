package product

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const createTableSQL = `
CREATE TABLE IF NOT EXISTS products (
    id BIGSERIAL PRIMARY KEY,
    sku TEXT NOT NULL,
    name TEXT NOT NULL,
    category TEXT NOT NULL,
    price_cents INTEGER NOT NULL,
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

const createCategoryIndexSQL = `
CREATE INDEX IF NOT EXISTS idx_products_category_id
ON products (category, id DESC);`

const dropCategoryIndexSQL = `
DROP INDEX IF EXISTS idx_products_category_id;`

const seedBatchSize = 1000

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(databaseURL string) (*PostgresRepository, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Close() error {
	return r.db.Close()
}

func (r *PostgresRepository) EnsureSchema() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, createTableSQL)
	return err
}

func (r *PostgresRepository) SearchByCategory(ctx context.Context, category string, limit int) ([]Product, error) {
	const query = `
SELECT id, sku, name, category, price_cents, description, created_at
FROM products
WHERE category = $1
ORDER BY id DESC
LIMIT $2;`

	rows, err := r.db.QueryContext(ctx, query, strings.ToLower(category), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := make([]Product, 0, limit)
	for rows.Next() {
		var product Product
		if err := rows.Scan(
			&product.ID,
			&product.SKU,
			&product.Name,
			&product.Category,
			&product.PriceCents,
			&product.Description,
			&product.CreatedAt,
		); err != nil {
			return nil, err
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *PostgresRepository) Seed(count int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `TRUNCATE TABLE products RESTART IDENTITY;`); err != nil {
		return err
	}

	categories := []string{
		"electronics",
		"books",
		"home",
		"fitness",
		"beauty",
		"grocery",
		"outdoors",
		"fashion",
		"office",
		"toys",
	}

	for start := 1; start <= count; start += seedBatchSize {
		end := min(start+seedBatchSize-1, count)
		query, args := buildSeedInsertBatch(start, end, categories)
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresRepository) CreateCategoryIndex() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, createCategoryIndexSQL)
	return err
}

func (r *PostgresRepository) DropCategoryIndex() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.db.ExecContext(ctx, dropCategoryIndexSQL)
	return err
}

func (r *PostgresRepository) ExplainSearch(category string, limit int) (string, error) {
	const explainSQL = `
EXPLAIN ANALYZE
SELECT id, sku, name, category, price_cents, description, created_at
FROM products
WHERE category = $1
ORDER BY id DESC
LIMIT $2;`

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, explainSQL, strings.ToLower(category), limit)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return "", err
		}
		lines = append(lines, line)
	}

	if err := rows.Err(); err != nil {
		return "", err
	}

	return strings.Join(lines, "\n"), nil
}

func titleCase(value string) string {
	if value == "" {
		return value
	}

	return strings.ToUpper(value[:1]) + value[1:]
}

func buildSeedInsertBatch(start, end int, categories []string) (string, []any) {
	var query strings.Builder
	args := make([]any, 0, (end-start+1)*6)

	query.WriteString(`
INSERT INTO products (sku, name, category, price_cents, description, created_at)
VALUES `)

	param := 1
	for i := start; i <= end; i++ {
		if i > start {
			query.WriteString(", ")
		}

		category := categories[(i-1)%len(categories)]
		createdAt := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(i) * time.Minute)

		query.WriteString(fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)", param, param+1, param+2, param+3, param+4, param+5))
		args = append(args,
			fmt.Sprintf("SKU-%06d", i),
			fmt.Sprintf("%s product %04d", titleCase(category), i),
			category,
			999+(i*37)%50000,
			fmt.Sprintf("Seeded product %04d in category %s", i, category),
			createdAt,
		)
		param += 6
	}

	query.WriteString(";")
	return query.String(), args
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
