#!/bin/bash
set -e

# Применяем миграции через dockerized migrate
docker run --rm \
  -v "$(pwd)/migrations:/migrations" \
  --network host \
  migrate/migrate \
  -path=/migrations \
  -database "postgresql://geoalert:geoalert@localhost:5433/geoalert?sslmode=disable" up