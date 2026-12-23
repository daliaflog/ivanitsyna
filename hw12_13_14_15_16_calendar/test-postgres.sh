#!/bin/sh
set -eu

container=$(docker run -d --rm -e POSTGRES_PASSWORD=test -p 127.0.0.1::5432 postgres:16-alpine)
trap 'docker stop "$container" >/dev/null' EXIT

for i in $(seq 1 60); do
    if docker exec "$container" pg_isready -h 127.0.0.1 -U postgres; then
        port=$(docker port "$container" 5432/tcp | cut -d: -f2)
        export CALENDAR_TEST_DSN="postgres://postgres:test@127.0.0.1:$port/postgres?sslmode=disable"
        go test -race -count=1 ./...
        exit 0
    fi
    sleep 1
done

docker logs "$container"
exit 1
