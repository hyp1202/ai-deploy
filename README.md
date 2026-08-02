# AI-Deploy Doctor

[English](README.en.md) · [支持范围](docs/SUPPORTED.md) · [隐私说明](docs/PRIVACY.md) · [故障排查](docs/TROUBLESHOOTING.md)

AI 生成的项目，部署到你自己的服务器。

**检测项目 → 修复兼容问题 → 执行部署命令 → 运行在自己的 VPS**

AI-Deploy Doctor 是一个默认离线、只读的部署体检工具。它在本机识别项目技术栈、容器化状态和 V1 部署边界，生成 JSON 与 Markdown 报告；不会构建项目、拉取镜像、执行项目脚本，也不会读取 `.env`、私钥或凭据目录。

![Doctor 检测与 Demo 部署演示](assets/doctor-deploy-demo.gif)

> A 级只代表符合“Linux 单机 + 已有 Dockerfile/Compose”的当前回归基线，不代表所有业务场景都能无条件上线。

## 安装

从 [Releases](https://github.com/hyp1202/ai-deploy/releases) 下载与你系统匹配的二进制和 `checksums.txt`，先校验 SHA-256，再安装：

```bash
./scripts/install.sh 1.0.0
```

脚本会下载到临时目录、核对校验和后再写入 `${HOME}/.local/bin`。它不会使用 `curl | bash`，也不会请求 sudo。

也可以从源码构建：

```bash
go test ./...
go build -trimpath -o ./bin/ai-deploy ./cmd/aideploy-doctor
```

## 使用

在项目外选择报告目录，避免报告进入源码仓库：

```bash
ai-deploy doctor \
  -project /path/to/project \
  -output "$HOME/.local/share/aideploy/reports/project.json" \
  -markdown "$HOME/.local/share/aideploy/reports/project.md"
```

报告分级：

- A：符合已回归的 Linux 单机容器基线；
- B：技术栈可识别，但需要补充或调整部署配置；
- C：包含 V1 暂不支持的技术栈；
- D：信息不足，无法可靠判断。

## 当前真实支持范围

- Vue 3、React；
- Spring Boot、Node.js；
- MySQL、Redis；
- Linux 单机 VPS、Docker Compose；
- Doctor 本地扫描支持 Linux 与 macOS 的 amd64/arm64。

“识别到技术栈”不等于无条件支持上线。域名、TLS、备份、容量和业务数据迁移仍需单独验证，权威边界见 [支持范围](docs/SUPPORTED.md)。

## 当前暂不支持

Windows Server、Kubernetes、多机集群、复杂微服务、GPU 大模型、特殊私有依赖、无法在本地正常运行的项目，以及未进入回归矩阵的数据服务，当前不会被标记为可直接部署。详见 [不支持范围](docs/UNSUPPORTED.md)。

## 本地与私密在线报告

默认只生成本地报告，不进行网络请求。需要私密在线报告时必须显式同意当前隐私版本；只上传结构化白名单摘要，网络失败不影响已经生成的本地报告：

```bash
ai-deploy doctor --project /path/to/project --online

# 自动化环境必须明确记录同意版本
ai-deploy doctor --project /path/to/project --online --non-interactive \
  --accept-privacy-version 2026-08-01
```

在线报告默认不公开、禁止搜索引擎收录，并生成权限为 `0600` 的认领/删除凭证文件。

## 示例报告

- [Vue 3 + Spring Boot + MySQL JSON 报告](examples/vue-springboot-mysql/doctor-report.json)
- [Vue 3 + Spring Boot + MySQL Markdown 报告](examples/vue-springboot-mysql/doctor-report.md)
- [Doctor 终端效果](assets/doctor-report-terminal.svg)

## 隐私边界

- 默认不联网，不上传完整源码或配置原文；
- 跳过 `.env*`、私钥、证书、凭据目录、依赖和构建产物；
- 不跟随符号链接；
- 20,000 文件、单文件 2 MiB、60 秒扫描预算；
- 本地报告权限为 `0600`。

完整字段与保留策略见 [隐私说明](docs/PRIVACY.md)。提交 Issue 前请阅读 [安全说明](SECURITY.md)，不要粘贴授权码、Token、`.env`、私钥或完整商业源码。

## Demo 与 CI

仓库包含任务书指定的三套完整可运行 Demo，每套都有源码、环境变量示例、初始化 SQL、健康检查、`deploy.yaml`、最低配置、Doctor 报告、截图、已知限制和常见错误：

- `examples/vue-springboot-mysql`：Vue 3 + Spring Boot + MySQL
- `examples/react-node-mysql`：React + Node.js + MySQL
- `examples/vue-springboot-mysql-redis`：Vue 3 + Spring Boot + MySQL + Redis

CI 会实际构建、启动、执行数据库初始化检查、健康检查、Doctor 扫描、golden 报告比对并清理容器。运行本地回归：

```bash
./scripts/test-doctor.sh
./scripts/test-demos.sh
```

静态终端截图见 [`assets/doctor-report-terminal.svg`](assets/doctor-report-terminal.svg)，动画由 `scripts/render-demo-gif.py` 可重复生成。

## 共创与贡献

误判、漏判或真实项目部署问题，请优先提交脱敏后的兼容性反馈。商业源码、生产数据和真实密钥不属于 Issue 材料。共创申请和案例公开是两个独立授权动作，详见 [共创说明](docs/CO_CREATION.md)。

首批真实项目共创申请入口：[https://www.leshengtongpro.cn/beta](https://www.leshengtongpro.cn/beta)。

Doctor 源码采用 Apache-2.0；AI-Deploy 商业 SaaS、支付、授权和部署控制面不在本仓库中。
