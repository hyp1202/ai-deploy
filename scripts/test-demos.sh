#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cleanup() {
  for demo in vue-springboot-mysql react-node-mysql vue-springboot-mysql-redis; do
    docker compose -f "$ROOT/examples/$demo/compose.yml" down -v --remove-orphans >/dev/null 2>&1 || true
  done
}
trap cleanup EXIT HUP INT TERM

wait_health() {
  local url="$1"
  for _ in $(seq 1 60); do curl -fsS "$url" >/dev/null && return 0; sleep 1; done
  return 1
}

docker compose -f "$ROOT/examples/vue-springboot-mysql/compose.yml" up -d --build --wait
wait_health http://127.0.0.1:18081/api/health
curl -fsS http://127.0.0.1:18081/ | grep -q '<div id="app">'
docker compose -f "$ROOT/examples/vue-springboot-mysql/compose.yml" exec -T db mysql -udemo -pdemo-local-only demo -Nse 'select count(*) from demo_item' | grep -qx '1'
docker compose -f "$ROOT/examples/vue-springboot-mysql/compose.yml" down -v --remove-orphans

docker compose -f "$ROOT/examples/react-node-mysql/compose.yml" up -d --build --wait
wait_health http://127.0.0.1:18082/api/health
curl -fsS http://127.0.0.1:18082/ | grep -q '<div id="root">'
docker compose -f "$ROOT/examples/react-node-mysql/compose.yml" exec -T db mysql -udemo -pdemo-local-only demo -Nse 'select count(*) from demo_item' | grep -qx '1'
docker compose -f "$ROOT/examples/react-node-mysql/compose.yml" down -v --remove-orphans

docker compose -f "$ROOT/examples/vue-springboot-mysql-redis/compose.yml" up -d --build --wait
wait_health http://127.0.0.1:18083/api/health
curl -fsS http://127.0.0.1:18083/ | grep -q '<div id="app">'
docker compose -f "$ROOT/examples/vue-springboot-mysql-redis/compose.yml" exec -T db mysql -udemo -pdemo-local-only demo -Nse 'select count(*) from demo_item' | grep -qx '1'
docker compose -f "$ROOT/examples/vue-springboot-mysql-redis/compose.yml" exec -T redis redis-cli -a redis-local-only get demo:health | grep -qx 'UP'
docker compose -f "$ROOT/examples/vue-springboot-mysql-redis/compose.yml" down -v --remove-orphans

echo "三套 Demo 的构建、启动、初始化、健康检查与清理全部通过"
