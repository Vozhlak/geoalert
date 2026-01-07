#!/bin/bash
set -e

docker rm -f geoalert-test-redis 2>/dev/null || true

docker run -d \
  --name geoalert-test-redis \
  -p 6380:6379 \
  redis:7-alpine

echo "✅ Test Redis started on localhost:6380"