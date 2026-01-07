test-db-up:
	./scripts/start-test-db.sh

test-migrate:
	./scripts/apply-migrations.sh

test-db-down:
	docker rm -f geoalert-test-db 2>/dev/null || true

test-repository: test-db-up test-migrate
	go test -v ./internal/repository/pg/...

test-redis-up:
	./scripts/start-test-redis.sh

test-redis-down:
	docker rm -f geoalert-test-redis 2>/dev/null || true

test-health-handler: test-db-up test-redis-up test-migrate
	go test -v ./internal/handler -run TestHealthHandler

test-worker: test-redis-up
	go test -v -tags=integration ./internal/worker

test-cleanup:
	docker rm -f geoalert-test-db geoalert-test-redis 2>/dev/null || true

test-all: test-db-up test-redis-up test-migrate
	go clean -testcache && go test -v ./...
	go clean -testcache && go test -v -tags=integration ./internal/worker
	$(MAKE) test-cleanup

.PHONY: test-db-up test-redis-up test-migrate test-db-down test-redis-down test-repository test-all