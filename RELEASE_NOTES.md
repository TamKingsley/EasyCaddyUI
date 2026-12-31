# Release Notes 源稿 / 发布说明源稿

> 每个版本维护一段中英文对照说明，发版脚本 `scripts/generate-release-notes.mjs` 会提取对应 `## vX.Y.Z` 段落并自动拼接下载与校验信息，生成 GitHub / CNB Release 正文。
> Maintain one bilingual `## vX.Y.Z` section per release. The generator extracts the matching section and appends the shared download / verification footer. If a section is missing, it falls back to the commit list between tags.
>
> **写法建议 / Guidelines**：首版重点介绍「特色与能力」；后续版本重点写「改进与新增能力」，突出用户可感知的变化，不写开发过程性内容。
> For the first release, emphasize **features & capabilities**; for later releases, focus on **improvements & new capabilities** from a user's perspective.

## v0.1.0

### 中文 · 特色与能力

EasyCaddyUI v0.1.0 是首个公开发布版本：一套面向官方 Caddy 的图形化管理界面，不是 Caddy 的分支或重写。HTTP/HTTPS、自动证书（ACME / CertMagic）、反向代理、负载均衡、日志与指标均由官方 `caddy` 二进制完成，面板负责配置、预检与热加载。

- **所见即所得的站点编辑**：分区表单 + 吸顶 Caddyfile 实时预览，保存前经 `/adapt` 预检；支持域名、通配符、`localhost`、IPv4 / IPv6 与自定义端口，覆盖反向代理、静态站点与跳转。
- **IP 白名单 / 黑名单**：标签式多 IP 输入，回车或逗号添加、可一次粘贴多个 IP / CIDR（最多 32 项）、即时校验与逐项移除；拦截规则置于路由之前，不会被 `handle_path` 绕过。
- **HTTPS / TLS 配置**：自动 ACME、内部自签（适配 IP / 内网）、自定义证书三种模式，支持 ACME 邮箱 / DNS-01、最低 TLS 版本（1.2 / 1.3）与 HSTS；IP / localhost 自动提示并切换内部自签。
- **负载均衡与上游健康**：多种分流策略配示意图与参数说明，配合健康检查与上游状态展示。
- **三级配置与热加载**：① 基础表单 ② 20 项高级选项（代理、路由与静态、安全与鉴权、TLS 与可观测）③ 手写 Caddyfile / 原生 JSON；统一走语法检查 → `/adapt` 预检 → `/load` 热加载，并提供自动 / 手动 / 恢复前快照。
- **可观测与排障**：访问统计（24 小时 / 7 天 / 30 天，P95、状态码分布、热门路径、按站点聚合，含轮转 `.gz` 日志）、访问与审计日志（筛选、搜索、NDJSON · CSV · TXT 导出）、证书状态（扫描 Caddy 存储、剩余天数、仅导出 PEM 证书链）。
- **Windows 桌面体验**：整机单实例、无黑色控制台窗口；关窗最小化到系统托盘且 Caddy 继续服务，托盘菜单可打开控制台、启停 Caddy 或退出；端口冲突自动识别已有面板或顺延空闲端口；退出时是否停止托管 Caddy 可配置。
- **轻量、双语、Caddy 可替换**：Go 标准库单文件后端 + 内嵌 Web UI，零第三方运行时依赖；默认液态玻璃风格，中英双语与深浅色全量切换；Full 包随附官方 Caddy，可直接替换为更新的官方版本并自动识别版本与 SHA-256。

### English · Highlights & Capabilities

EasyCaddyUI v0.1.0 is the first public release: a graphical management UI for the official Caddy binary, not a fork or rewrite. HTTP/HTTPS, automatic certificates (ACME / CertMagic), reverse proxying, load balancing, logging and metrics are all performed by the official `caddy` binary; the panel handles configuration, validation and hot reloading.

- **What-you-see-is-what-you-get site editing**: a sectioned form with a sticky live Caddyfile preview and `/adapt` preflight before saving; domains, wildcards, `localhost`, IPv4 / IPv6 and custom ports across reverse proxy, static site and redirect.
- **IP allowlist / blocklist**: tag-style multi-IP input — Enter or comma to add, paste multiple IPs / CIDRs at once (up to 32), instant format validation and per-item removal; deny rules are emitted before routing so `handle_path` cannot bypass them.
- **HTTPS / TLS**: automatic ACME, internal CA (for IP / LAN) and custom certificate files, with ACME email / DNS-01, minimum TLS version (1.2 / 1.3) and HSTS; IP / localhost sites are prompted and switched to internal self-signed by default.
- **Load balancing & upstream health**: multiple balancing policies with visual diagrams and parameter notes, plus health checks and upstream status.
- **Three configuration tiers**: ① basic form ② 20 advanced options (proxy essentials / routing & static / security & auth / TLS & observability) ③ raw Caddyfile / native JSON; all go through syntax check → `/adapt` preflight → `/load` hot reload, with automatic, manual and pre-restore snapshots.
- **Observability & troubleshooting**: access stats (24h / 7d / 30d: P95, status classes, top paths, per-site aggregation, rotated `.gz` logs included), access and audit logs (filters, search, NDJSON · CSV · TXT export), certificate status (scans Caddy storage, days left, PEM certificate-chain-only export).
- **Desktop experience (Windows)**: machine-wide single instance with no black console window; closing the window minimizes to the system tray while Caddy keeps serving, and the tray menu opens the console, starts/stops Caddy or quits; port conflicts detect an existing panel or pick the next free port; whether quitting stops panel-managed Caddy is configurable.
- **Lightweight, bilingual & replaceable Caddy**: Go standard-library single-file backend with embedded Web UI, zero third-party runtime dependencies; liquid glass look by default, full ZH / EN and dark / light switching; Full bundles official Caddy, replaceable with any newer official build with automatic version / SHA-256 detection.

### 中文 · 本版说明

- 首个公开发布版本（Pre-release），包含上述完整能力，提供 Windows / Linux / macOS 的 amd64 与 arm64 共 12 个安装包及 `SHA256SUMS`。
- Full 包随附未修改的官方 Caddy v2.11.9；Lite 包仅含面板，需自备 Caddy。

### English · Release notes

- First public release (Pre-release) with the full feature set above: 12 packages across Windows / Linux / macOS (amd64 & arm64) plus `SHA256SUMS`.
- Full bundles unmodified official Caddy v2.11.9; Lite contains the GUI only and requires your own Caddy binary.

<!--
## vX.Y.Z

### 中文 · 改进与新增能力
- ...

### English · Improvements & New Capabilities
- ...
-->
