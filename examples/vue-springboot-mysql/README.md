# Demo 1：Vue 3 + Spring Boot + MySQL

这是完整可运行的前后端示例：Vue 3/Vite 页面调用 Spring Boot API，API 读取 MySQL 初始化数据。

## 最低配置

- Linux x86_64/arm64；2 CPU；2 GB 内存；10 GB 可用磁盘；Docker 24+；Compose v2。

## 本地启动

```bash
cp .env.example .env
# 将 DB_PASSWORD 改为随机值
docker compose up -d --build --wait
curl -fsS http://127.0.0.1:18081/api/health
```

浏览器访问 `http://127.0.0.1:18081`。停止并删除演示数据：`docker compose down -v`。

## 体检与部署

```bash
ai-deploy doctor --project . --local --format all
```

`deploy.yaml` 描述部署入口和最低资源；`doctor-report.json`、`doctor-report.md` 是本目录的 golden 报告。成功证据位于 `docs/deploy-success.svg` 和 `docs/site-success.svg`。

## 已知限制与常见错误

- 仅用于 Linux 单机 Compose 教学，不包含域名、TLS、备份和高可用。
- `port is already allocated`：修改 `.env` 的 `APP_PORT`。
- MySQL 健康检查失败：确认 `DB_PASSWORD` 非空，执行 `docker compose down -v` 后重试。
- Maven/npm 拉取超时：先检查服务器访问 Maven Central 和 npm Registry 的网络。
- 生产环境不要暴露 3306，也不要使用示例密码。

