#!/usr/bin/env bash
# Measures image size, startup time and memory of the Java and Go services on this machine.
# Startup = from `docker compose up` of the service to the first HTTP 200 on its health endpoint
# (the schema already exists, so both run their idempotent start-up path). Repeated RUNS times.
set -euo pipefail
cd "$(dirname "$0")/.."
COMPOSE="docker compose -f docker-compose.side-by-side.yml -p petclinic-measure"
RUNS=${RUNS:-5}
LOAD=${LOAD:-5000}

ms() { date +%s%3N; }
wait200() { until [ "$(curl -s -o /dev/null -w '%{http_code}' "$1")" = 200 ]; do sleep 0.05; done; }
mem() { docker stats --no-stream --format '{{.MemUsage}}' "$($COMPOSE ps -q "$1")" | cut -d/ -f1 | tr -d ' '; }

echo "## image size (docker image inspect .Size)"
for img in springcommunity/spring-petclinic-rest:latest petclinic-go:latest; do
  echo "$img $(docker image inspect "$img" --format '{{.Size}}' | awk '{printf "%.1f MB", $1/1e6}')"
done

$COMPOSE down -v >/dev/null 2>&1 || true
$COMPOSE up -d --wait java >/dev/null   # starts postgres + java once so the schema exists

for svc in java go; do
  port=$([ $svc = java ] && echo 9966 || echo 9977)
  health="http://localhost:$port/petclinic/actuator/health"
  echo "## $svc startup (ms, $RUNS runs)"
  for i in $(seq "$RUNS"); do
    $COMPOSE stop "$svc" >/dev/null 2>&1; $COMPOSE rm -f "$svc" >/dev/null 2>&1
    t0=$(ms); $COMPOSE up -d --no-deps "$svc" >/dev/null 2>&1; wait200 "$health"; echo $(( $(ms) - t0 ))
  done
  sleep 30
  echo "## $svc memory idle (30 s after ready): $(mem $svc)"
  python3 docker/load.py "http://localhost:$port/petclinic" "$LOAD" 8
  sleep 5
  echo "## $svc memory after $LOAD requests: $(mem $svc)"
done
$COMPOSE down -v >/dev/null 2>&1
