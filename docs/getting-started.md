# 快速开始

1. 阅读 [隐私说明](PRIVACY.md)。
2. 在项目根目录执行 `ai-deploy doctor --local --format all`。
3. 打开生成的 `doctor-report.json` 和 `doctor-report.md`。
4. A 级项目可继续在目标 Linux 服务器复检；B 级先修复报告问题；C/D 级不要直接购买授权。

Doctor 默认不联网。在线模式必须显式使用 `--online` 并确认上传字段；非交互模式还必须传入 `--accept-privacy-version 2026-08-01`。在线服务不可用时，本地 JSON/Markdown 报告仍然可用。
