# Go Product Bench

This project benchmarks three variants of the same product search workload:

1. Raw database reads before adding an index.
2. Raw database reads after adding a database index.
3. Cached reads backed by Redis after the index exists.

The app exposes two endpoints:

- `GET /products/search?category=electronics&limit=20`
- `GET /products/search/cached?category=electronics&limit=20`

For benchmarking, both endpoints also accept `include_products=false` to omit the product array from the response so you can isolate lookup latency from JSON payload cost.

The workload uses 1000 generated product rows stored in PostgreSQL. The indexed query is:

```sql
SELECT id, sku, name, category, price_cents, description, created_at
FROM products
WHERE category = $1
ORDER BY id DESC
LIMIT $2;
```

The index added later is:

```sql
CREATE INDEX IF NOT EXISTS idx_products_category_id
ON products (category, id DESC);
```

## Prerequisites

- Go 1.26+
- Docker and Docker Compose
- `k6` on your host machine, or Docker for the automatic `grafana/k6` fallback used by `make bench-raw` and `make bench-cached`

## Quick Start

1. Review the config file:

   ```bash
   cat config.yaml
   ```

2. Start PostgreSQL and Redis:

   ```bash
   docker compose up -d
   ```

   The stack binds PostgreSQL to `localhost:15432` and Redis to `localhost:16379` to avoid colliding with any local services already using the default ports.

3. Download Go dependencies:

   ```bash
   go mod tidy
   ```

4. Start the API:

   ```bash
   make run
   ```

5. Seed 1000 products:

   ```bash
   make seed
   ```

6. Capture the pre-index query plan:

   ```bash
   make explain
   ```

7. Run the raw benchmark before indexing:

   ```bash
   make bench-raw
   ```

   If `k6` is not installed locally, the Make target will run the benchmark through the `grafana/k6` Docker image instead.

8. Create the index:

   ```bash
   make index
   ```

9. Capture the post-index query plan:

   ```bash
   make explain
   ```

10. Re-run the raw benchmark after indexing:

   ```bash
   make bench-raw
   ```

11. Run the cached benchmark:

   ```bash
   make bench-cached
   ```

## Notes

- If you want to repeat the full before/after sequence, drop the index first:

  ```bash
  make drop-index
  ```

- The cached benchmark warms Redis in the k6 `setup()` phase before the main run.
- The bundled k6 scripts now default to `LIMIT=1000`, `INCLUDE_PRODUCTS=false`, and `SLEEP_MS=0` so the benchmark focuses on backend lookup work instead of HTTP response size or client-side think time.
- Responses include a `Server-Timing` header, and the k6 summary reports that backend lookup time as `backend_search_ms`.
- When `k6` runs in Docker, the benchmark defaults `BASE_URL` to `http://host.docker.internal:8080`. Override it explicitly if your API is exposed somewhere else, for example: `BASE_URL=http://localhost:8080 make bench-raw`.
- `VUS`, `DURATION`, `CATEGORY`, `LIMIT`, `INCLUDE_PRODUCTS`, and `SLEEP_MS` now pass through the `make bench-raw` and `make bench-cached` targets.
- The application reads runtime settings from `config.yaml`. Set `CONFIG_PATH` if you want to point the app at a different YAML config file.
