# Contributing to EasyCaddyUI / 贡献指南

感谢关注 EasyCaddyUI！本项目由 **TamKingsley** 发起并维护，欢迎 Issue、文档、UI 与代码贡献。

Thanks for your interest! EasyCaddyUI is created and maintained by **TamKingsley**. Issues, docs, UI and code contributions are welcome.

## 边界 / Scope

- 本项目**只做管理页面与控制层**；Caddy 主体（HTTP/TLS/ACME/反代/日志/指标）由 [caddyserver/caddy](https://github.com/caddyserver/caddy) 上游负责。
- 请勿在本仓库修改或重新编译 Caddy 核心；需要新能力请先确认 Caddy 官方是否已支持，或通过 Caddy 插件生态实现。
- This repo covers **only the management UI and control layer**. Caddy core is maintained upstream at caddyserver/caddy.

## 开始 / Getting started

Go 标准库项目，无需第三方 Go 依赖；前端源码位于 `web/` 并通过 `//go:embed all:web` 内嵌进二进制。

```bash
go vet ./...
go test ./...
go build -o dist/easycaddyui.exe .
```

将 `easycaddyui.exe` 与官方 `caddy.exe` 放在同一目录后双击运行即可预览。完整打包与发版流程见 `RELEASE.md`。

Pure Go standard library project with no third-party Go dependencies; frontend sources live in `web/` and are embedded via `//go:embed all:web`. Build and run `easycaddyui.exe` alongside the official `caddy.exe`; see `RELEASE.md` for the packaging and release workflow.

## 提交规范 / Commit & PR

1. 先开 Issue 说明问题或方案，避免重复工作。
2. Fork → 新分支 → 提交 → PR；PR 请说明改动动机、截图/验证结果。
3. 界面文案需同时提供**中文与英文**（`data-i18n` / `t()` 键与词典同步更新）。
4. 涉及 Caddy 行为的改动请附官方文档链接与版本号（当前基线：Caddy v2.11.9）。
5. 所有贡献默认以 Apache-2.0 许可提交（见 LICENSE 第 5 条）。

## 安全 / Security

请勿公开报告漏洞，优先通过私密渠道联系维护者。涉及 Admin API 暴露、鉴权绕过、命令注入、路径穿越的问题按高优先级处理。

Please do not disclose security issues publicly; contact the maintainer privately first.

## 贡献者名单 / Contributors

- TamKingsley — 发起人 / 主要贡献者（Creator / Main contributor）
- 你的名字可以出现在这里 —— 欢迎提交 PR / Your name here — PRs welcome
