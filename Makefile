APP_NAME=product-bench
K6_IMAGE ?= grafana/k6:latest
K6_FLAGS ?=
UNAME_S := $(shell uname -s)
K6_DOCKER_HOST_ARGS := $(if $(filter Linux,$(UNAME_S)),--add-host=host.docker.internal:host-gateway,)
K6_LOCAL_BASE_URL ?= http://localhost:8080
K6_DOCKER_BASE_URL ?= http://host.docker.internal:8080

.PHONY: run seed index drop-index explain test bench-raw bench-cached

define run_k6
	@if command -v k6 >/dev/null 2>&1; then \
		BASE_URL="$${BASE_URL:-$(K6_LOCAL_BASE_URL)}" \
		VUS="$(VUS)" \
		DURATION="$(DURATION)" \
		CATEGORY="$(CATEGORY)" \
		LIMIT="$(LIMIT)" \
		INCLUDE_PRODUCTS="$(INCLUDE_PRODUCTS)" \
		SLEEP_MS="$(SLEEP_MS)" \
		k6 run $(K6_FLAGS) $(1); \
	else \
		BASE_URL="$${BASE_URL:-$(K6_DOCKER_BASE_URL)}"; \
		TTY_FLAG=""; \
		if [ -t 0 ] && [ -t 1 ]; then \
			TTY_FLAG="-t"; \
		fi; \
		docker run --rm -i $(K6_DOCKER_HOST_ARGS) \
			$$TTY_FLAG \
			-v "$(CURDIR)/scripts/k6:/scripts" \
			-w /scripts \
			-e BASE_URL="$$BASE_URL" \
			-e VUS="$(VUS)" \
			-e DURATION="$(DURATION)" \
			-e CATEGORY="$(CATEGORY)" \
			-e LIMIT="$(LIMIT)" \
			-e INCLUDE_PRODUCTS="$(INCLUDE_PRODUCTS)" \
			-e SLEEP_MS="$(SLEEP_MS)" \
			$(K6_IMAGE) run $(K6_FLAGS) /scripts/$(notdir $(1)); \
	fi
endef

run:
	go run ./cmd/api

seed:
	go run ./cmd/seed -count 200000

index:
	go run ./cmd/indexer

drop-index:
	go run ./cmd/deindexer

explain:
	go run ./cmd/explain -category electronics -limit 20

test:
	go test ./...

bench-raw:
	$(call run_k6,scripts/k6/raw.js,-q)

bench-cached:
	$(call run_k6,scripts/k6/cached.js,-q)
