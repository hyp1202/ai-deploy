# Doctor 故障排查

## 找不到项目或结果为 D

- 确认 `--project` 指向项目根目录；
- 确认目录包含 `package.json`、`pom.xml`、`go.mod`、Python 依赖清单、Dockerfile 或 Compose；
- 检查当前用户是否有读取权限；
- 不要把 `node_modules`、`target`、`dist` 或 `build` 当作项目根目录。

## 结果为 B

按报告中的阻断项补充 Dockerfile、Compose、健康检查或环境变量名称，再执行同一命令重复检测。B 级不应直接引导购买。

## 结果为 C

当前技术栈不在 V1 真实回归矩阵中。先阅读 [不支持范围](UNSUPPORTED.md)，再提交脱敏兼容性需求或申请共创；不要通过删除依赖等方式伪造 A 级。

## 扫描达到上限或超时

排除生成目录、日志和大型归档后重试。Doctor 不会为了完成扫描而突破 60 秒、文件数或单文件大小预算，大型项目每 5 秒显示进度。

## 在线报告失败

本地 JSON/Markdown 已先写入，不会因网络错误丢失。确认网络和 `--server` 地址后重试；官网地址使用 `https://www.leshengtongpro.cn`，无需手写 `/api`。自动化环境需要同时提供：

```bash
--online --non-interactive --accept-privacy-version 2026-08-01
```

## 报告无法删除或认领

使用首次在线创建时保存在 `online-report-access.json` 的 `deleteToken` 或 `claimToken`。该文件权限为 `0600`；凭证丢失后服务端不会返回明文，只能等待匿名报告自动过期或联系支持进行脱敏核验。

## 提交反馈前

只提供 Doctor 版本、问题码、操作系统、CPU 架构、技术栈、是否可在本地运行以及脱敏日志。务必删除授权码、数据库密码、Token、API Key、完整 `.env`、SSH 私钥、生产数据和商业源码。
