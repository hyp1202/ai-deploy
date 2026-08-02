# Doctor CLI

`ai-deploy doctor` performs a read-only project and server compatibility scan. It never executes project build scripts, package managers, database scripts, Docker Compose, or unknown repository code.

## Commands

```bash
ai-deploy doctor --local --format all
ai-deploy doctor --online --server https://www.leshengtongpro.cn
ai-deploy doctor --non-interactive --local --format json
ai-deploy doctor --online --non-interactive --accept-privacy-version 2026-08-01
```

The commercial deployment engine is intentionally not included in this public repository. See the root README and [privacy policy](../docs/PRIVACY.md) before using online reports. The website address intentionally has no `/api` suffix; the CLI resolves the API route internally.
