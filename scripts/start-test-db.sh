#!/bin/bash
set -e

# Остановить старый контейнер (если есть)
docker rm -f geoalert-test-db 2>/dev/null || true

# Запустить новую БД
docker run -d \
  --name geoalert-test-db \
  -e POSTGRES_DB=geoalert \
  -e POSTGRES_USER=geoalert \
  -e POSTGRES_PASSWORD=geoalert \
  -p 5433:5432 \
  postgis/postgis:15-3.4

# Ждём готовности с хоста (не внутри контейнера!)
echo "Waiting for test DB to be ready..."
until docker run --rm --network host postgres:15-alpine pg_isready -h localhost -p 5433 -U geoalert -d geoalert; do
  sleep 1
done

echo "✅ Test DB started on localhost:5433"