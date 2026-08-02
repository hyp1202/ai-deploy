# V1 支持范围 / Supported scope

V1 的 A 级基线限定为：Linux 单机、已有 Dockerfile 或 Compose、可识别的应用栈，且没有命中明确不支持项。

| 类别 | 已识别并纳入回归 |
|---|---|
| 前端 | Vue、React |
| 后端 | Node.js（原生 `node` 启动、Express/Nest）、Spring Boot、Go、非 Django Python |
| 数据 | MySQL、PostgreSQL、Redis |
| 容器 | Dockerfile、Compose |
| 平台 | Linux amd64/arm64；Doctor 本地检测支持 macOS amd64/arm64 |

“可识别”不等于“自动生成生产配置”。TLS、备份、容量、域名、支付回调和业务数据迁移仍需要独立验证。
