# Demo 3：Vue 3 + Spring Boot + MySQL + Redis

这是完整可运行的 Vue/Vite、Spring Boot、MySQL 与带密码 Redis 示例。API 从 MySQL 读取数据，并用 Redis 记录请求次数。

## 最低配置

- Linux x86_64/arm64；2 CPU；3 GB 内存；12 GB 可用磁盘；Docker 24+；Compose v2。

## 本地启动

```bash
cp .env.example .env
# 分别替换 DB_PASSWORD 与 REDIS_PASSWORD
docker compose up -d --build --wait
curl -fsS http://127.0.0.1:18083/api/health
```

浏览器访问 `http://127.0.0.1:18083`；使用 `docker compose down -v` 清理。

## Doctor

`ai-deploy doctor --project . --local --format all`。Golden 报告位于本目录，部署和访问截图位于 `docs/`。

## 已知限制与常见错误

- 仅演示 Linux 单机 Compose，不含 TLS、MySQL/Redis 备份或高可用。
- 端口冲突：修改 `.env` 的 `APP_PORT`。
- Redis `NOAUTH`：确认后端与 Redis 使用同一 `REDIS_PASSWORD`，不要把密码写入源码。
- MySQL 初始化未执行：演示卷已有旧数据时执行 `docker compose down -v` 后重试。
- 生产环境不得暴露 3306/6379，也不得复用示例密码。

