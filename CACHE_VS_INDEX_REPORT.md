# Cache Vs Index Report

## Goal

This report explains why caching produced a much larger performance gain than adding a database index for this project's simple repeated product search request.

## Request Being Measured

The benchmark repeatedly calls the product search endpoint with the same search pattern:

- filter by one category
- sort by newest `id`
- limit the result set
- in benchmark mode, often omit the full product list with `include_products=false`

This is a simple and highly repetitive read-heavy request.

## Benchmark Results

Observed results:

- Before indexing: about `845 req/s`
- After indexing: about `831 req/s`
- With caching: about `15,539 req/s`

## Main Finding

Caching beats indexing here because indexing only makes the database query somewhat cheaper, while caching avoids doing most of the repeated work at all.

In other words:

- an index helps PostgreSQL find rows faster
- a cache reuses an already prepared answer for the exact same request

For a repeated simple request, skipping work is much more powerful than doing the same work slightly faster.

## Why The Index Helped Very Little

The database query in this project is already simple:

```sql
SELECT id, sku, name, category, price_cents, description, created_at
FROM products
WHERE category = $1
ORDER BY id DESC
LIMIT $2;
```

The added index improves one part of the request path: row lookup inside PostgreSQL.

That means the indexed version still has to do all of the following on every request:

- receive the HTTP request
- run application code
- send a query to PostgreSQL
- execute the query
- scan rows into Go structs
- build the response
- encode JSON
- send the HTTP response

So the index only optimizes one layer of the stack. If that database lookup was not the main bottleneck, total throughput will not improve much.

In this project, the before and after index results are close enough that they should be treated as roughly the same outcome for this workload.

## Why Caching Helped A Lot

Caching changes the request path much more aggressively.

For a cache hit, the application can avoid most of the repeated backend work:

- no database round trip
- no SQL execution
- no row scanning from PostgreSQL
- no rebuilding the same result from scratch

Because the benchmark sends the same request shape again and again, the cache hit rate is very high. That makes the cache especially effective.

This is why caching reached about `15,539 req/s` while indexing stayed around the same level as the raw database path.

## Conclusion

Caching beat indexing in this project because the workload is a best-case scenario for cache effectiveness:

- same request repeated many times
- read-heavy traffic
- simple response shape
- high reuse of identical results

The index was still valid, but its impact was limited because it only improved the database lookup step. The cache won because it turned repeated requests into cheap lookups of already prepared data.
