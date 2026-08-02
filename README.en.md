# AI-Deploy Doctor

Deploy AI-generated applications to your own server.

**Inspect the project → fix compatibility issues → deploy → run on your VPS.**

AI-Deploy Doctor is a read-only, offline-by-default deployment compatibility checker. It identifies project manifests, supported stacks and container entry points, then creates JSON and Markdown reports. It does not run package managers, build scripts, database scripts, Docker Compose, or unknown repository code.

![Doctor scan and deployment demo](assets/doctor-deploy-demo.gif)

## Install and run

Download a signed release asset and `checksums.txt` from [Releases](https://github.com/hyp1202/ai-deploy/releases), verify SHA-256, then install:

```bash
./scripts/install.sh 1.0.0
ai-deploy doctor --local --format all
```

You may also build the public Doctor from source:

```bash
go test ./...
go build -trimpath -o ./bin/ai-deploy ./cmd/aideploy-doctor
./bin/ai-deploy doctor --project /path/to/project --local --format all
```

Local mode is the default. Private online reports require explicit consent and upload only a versioned allowlisted summary; a network failure leaves the local report usable:

```bash
ai-deploy doctor --project /path/to/project --online
ai-deploy doctor --project /path/to/project --online --non-interactive \
  --accept-privacy-version 2026-08-01
```

## Current verified scope

- Linux single-server VPS and Docker Compose;
- Vue 3 or React frontends;
- Spring Boot or Node.js backends;
- MySQL, and Redis where the example includes authentication and persistence.

Detection is not the same as deployment support. Windows Server, Kubernetes, multi-node clusters, complex microservices, local GPU models, and unverified data services are not supported by V1.

## Privacy

- No complete source upload;
- no passwords, tokens, cookies, private keys, or real environment-variable values;
- sensitive files, dependencies, build outputs, logs, and symlinks are skipped;
- local mode performs no report upload.

Read [Privacy](docs/PRIVACY.md), [Supported stacks](docs/SUPPORTED.md), [Unsupported stacks](docs/UNSUPPORTED.md), and [Troubleshooting](docs/TROUBLESHOOTING.md).

## Runnable examples

- [`examples/vue-springboot-mysql`](examples/vue-springboot-mysql)
- [`examples/react-node-mysql`](examples/react-node-mysql)
- [`examples/vue-springboot-mysql-redis`](examples/vue-springboot-mysql-redis)

Each includes complete source, `.env.example`, initialization SQL, health checks, `deploy.yaml`, minimum server requirements, Doctor reports, result images, known limitations, and common errors. CI builds, starts, health-checks, inspects data initialization, and cleans all three examples.

## Community

Use Issues and Discussions only with redacted logs. Never publish license keys, database passwords, API keys, tokens, complete `.env` files, SSH keys, production data, or commercial source code. See the [co-creation program](docs/CO_CREATION.md) if you have a real project and want to help calibrate compatibility rules.

Apply for the first real-project cohort at [https://www.leshengtongpro.cn/beta](https://www.leshengtongpro.cn/beta).
