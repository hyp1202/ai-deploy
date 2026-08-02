# AI-Deploy 项目部署体检报告

- **检测编号**：scn_sQFYdYIumvOrNeidTATzeJS0GgwuLwrx6ityCuQkYvY
- **检测时间**：2026-08-01 20:49:16 UTC
- **Doctor 版本**：1.0.0
- **规则版本**：2026.08.1
- **项目**：vue-springboot-mysql-redis

## 兼容性结论

**B 级 / ADJUSTABLE**

完成 1 项阻断调整并重新检测后，可进入正式部署。

## 项目模块

| 路径 | 类型 | 构建命令 | 启动命令 | 端口 |
|---|---|---|---|---:|
| backend | BACKEND | ./mvnw -DskipTests package | java -jar app.jar | 8080 |
| frontend | FRONTEND | npm run build | npm run start | 3000 |

## 技术栈


### 前端

| 技术 | 版本 | 当前支持状态 | 依据 |
|---|---|---|---|
| Node.js Toolchain | >=20 | SUPPORTED | frontend/package.json |
| Vite | 5.4.8 | SUPPORTED | frontend/package.json |
| Vue 3 | 3.5.10 | SUPPORTED | frontend/package.json |

### 后端

| 技术 | 版本 | 当前支持状态 | 依据 |
|---|---|---|---|
| Docker Compose | - | SUPPORTED | compose.yml |
| Dockerfile | - | SUPPORTED | backend/Dockerfile、frontend/Dockerfile |
| Java | 21 | SUPPORTED | backend/pom.xml |
| Spring Boot | - | SUPPORTED | backend/pom.xml |

### 数据服务

| 技术 | 版本 | 当前支持状态 | 依据 |
|---|---|---|---|
| MySQL | - | SUPPORTED | backend/Dockerfile、backend/pom.xml、backend/src/main/resources/application.yml、compose.yml、frontend/package-lock.json、frontend/package.json |
| Redis | - | SUPPORTED | .env.example、backend/Dockerfile、backend/pom.xml、backend/src/main/resources/application.yml、compose.yml、frontend/package-lock.json、frontend/package.json |

## 服务器环境

本次未检测服务器环境。

## 问题与建议

### 1. SERVER_CHECK_REQUIRED · WARNING

尚未在目标 Linux 服务器验证资源和运行环境。

- **是否阻断**：是

建议：

- 把项目放到目标服务器后运行 aideploy doctor --server-check on

### 2. CONTAINER_USER_UNSPECIFIED · WARNING

Dockerfile 未声明非 root 运行用户。

- **位置**：frontend/Dockerfile

建议：

- 创建专用低权限用户并使用 USER 指令运行应用

### 3. DATABASE_BACKUP_PLAN_REQUIRED · INFO

正式上线前需要确认数据库备份和恢复方案。


建议：

- 配置定时备份、异机保存，并至少演练一次恢复

### 4. DOCKER_BROAD_COPY · WARNING

Dockerfile 会复制整个项目目录，可能把无关或敏感文件带入镜像。

- **位置**：frontend/Dockerfile

建议：

- 使用精确 COPY，并在 .dockerignore 中排除 .env、私钥、.git 和 .aideploy

## 下一步

- **按建议调整**：优先处理阻断问题。
- **重新检测**：修改后再次运行相同 Doctor 命令。

## 隐私说明

- 本次扫描未上传完整源码。
- Doctor 不读取真实 `.env`、私钥、证书、Cookie 或凭据文件内容。
- 报告不包含密码、Token、API Key、Cookie、私钥或真实环境变量值。
- 已跳过 0 个敏感文件。

## 扫描统计

- **遍历项**：32
- **分析文件**：15
- **分析字节**：48309
- **耗时**：14 ms
