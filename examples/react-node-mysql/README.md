# Demo 2：React + Node.js + MySQL

这是完整可运行的 React/Vite 页面、Express API 和 MySQL 示例。

## 最低配置

- Linux x86_64/arm64；1 CPU；1 GB 内存；8 GB 可用磁盘；Docker 24+；Compose v2。

## 本地启动

```bash
cp .env.example .env
# 将 DB_PASSWORD 改为随机值
docker compose up -d --build --wait
curl -fsS http://127.0.0.1:18082/api/health
```

浏览器访问 `http://127.0.0.1:18082`；使用 `docker compose down -v` 清理。

## Doctor

`ai-deploy doctor --project . --local --format all`。Golden 报告位于本目录，部署和访问截图位于 `docs/`。

## 已知限制与常见错误

- 仅演示 Linux 单机 Compose，不含 TLS、备份或高可用。
- 端口冲突：修改 `.env` 中 `APP_PORT`。
- `ECONNREFUSED db:3306`：等待 MySQL 健康检查，必要时 `docker compose down -v` 后重试。
- npm 超时：检查 npm Registry 网络；不要用 `latest` 依赖或跳过 lockfile。
- 生产环境不得暴露 3306，不得使用示例密码。

