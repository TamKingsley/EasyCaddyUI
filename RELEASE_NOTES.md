# EasyCaddyUI Release Notes / 发布说明

## v0.1.1

### 中文 · 改进与新增能力

v0.1.1 聚焦配置迁移、编辑效率与双语完整度，并集中修复配置一致性、负载均衡、日志统计与证书处理问题，同时加固面板安全。

- **配置导出与导入**：支持导出当前生效的 Caddyfile 原文，或导出应用配置包（站点、Caddyfile 与可移植偏好；不含口令哈希、监听地址等本机敏感项）；支持导入 Caddyfile 或配置包，逐项校验 → `/adapt` 预检 → 自动快照 → `/load` 热加载，迁移或重装无需重新配置。
- **标签就地编辑与上游标签化**：上游地址改为与 IP 白名单 / 黑名单一致的多值标签输入；所有标签支持点击文字就地修改（回车 / 失焦保存、Esc 取消、清空删除、重复项自动合并），无需删除后重输。
- **双语补全与首次打开自动语言**：英文模式全面补全——后端错误（含登录限速）、静态检查提示、快照说明、107 条指令速查与动态文案均有英文；未保存语言偏好时按系统 / 浏览器语言自动选择中文或英文，手动切换后记住选择。
- **站点编辑体验与输入保护**：站点地址自动规范化（去协议 / 末尾斜杠 / 全角符号、统一小写、裸 IPv6 补方括号）；域名 / IP / 端口字段级内联报错并聚焦；数字选项夹取越界值、密码限制 72 字节；`#/sites` 形式的 hash 路由支持刷新保持与前进后退；表单与高级配置离开前提醒未保存更改；危险操作（删除站点 / 回滚快照 / 清空源码）使用确认弹窗并防重复提交；浅色对比度与无障碍属性优化。
- **安全加固**：新增严格 CSP 与 Permissions-Policy，移除全部内联事件；静态根目录校验拒绝与数据 / Caddy 存储 / 证书路径重叠及磁盘根、主目录；新增 `--allowed-hosts`，状态变更请求强制同源；登录失败按来源 IP 退避限速；HTTPS 下会话 Cookie 带 `Secure`。
- **配置、负载均衡与运行控制修复**：注释开头的 Caddyfile 不再误判为空配置；站点模式严格互斥、按「域名 + 协议」去重，镜像 / 快照 / 源码缓存保持一致；负载均衡策略与权重 / header / query / cookie 参数双向闭环；强杀兜底与外部 Caddy 实例识别更准确；多 server 下站点输出稳定排序。
- **日志、统计与证书修复**：日志脱敏补充 `client_ip`；访问日志级别按状态码映射，完整读取轮转日志（含 `.gz`）并复用缓存；P95 改用最近秩法；证书匹配与导出忽略域名端口并支持泛域名，导出文件名清理 Windows 非法字符。

### English · Improvements & New Capabilities

v0.1.1 focuses on configuration portability, editing efficiency and bilingual completeness, plus fixes across configuration consistency, load balancing, logging/stats and certificates, with panel security hardening.

- **Configuration export & import**: export the active Caddyfile as-is, or an application config bundle (sites, Caddyfile and portable preferences; excludes password hashes, listen addresses and other machine-specific data). Import either a Caddyfile or a bundle through per-item validation → `/adapt` preflight → automatic snapshot → `/load` hot reload, so migrations and reinstalls need no reconfiguration.
- **In-place tag editing & upstream tags**: upstream addresses now use the same multi-value tag input as IP allow / blocklists; every tag can be edited in place by clicking its text (Enter / blur saves, Esc cancels, clearing removes, duplicates merge automatically) instead of delete-and-retype.
- **Complete bilingual UI & automatic first-run language**: English mode now covers backend errors (including login rate limiting), static check messages, snapshot notes, all 107 directive references and dynamic texts; with no saved preference the UI picks Chinese or English from the system / browser language, and remembers manual choices.
- **Site editing & input safeguards**: site addresses are normalized automatically (strip scheme / trailing slash / full-width punctuation, lowercase, bracket bare IPv6); inline field-level errors with focus for domains / IPs / ports; numeric options clamp out-of-range values, passwords limited to 72 bytes; `#/sites`-style hash routing survives refresh and supports back/forward; unsaved-change prompts when leaving forms or advanced config; confirmation dialogs and duplicate-submit guards for destructive actions (delete site / roll back snapshot / clear source); improved light-theme contrast and accessibility attributes.
- **Security hardening**: strict CSP and Permissions-Policy with all inline handlers removed; static root validation rejects overlap with data / Caddy storage / certificate paths as well as filesystem roots and the home directory; new `--allowed-hosts`, same-origin enforcement for state-changing requests; per-IP exponential backoff on failed logins; `Secure` session cookie under HTTPS.
- **Config, load balancing & runtime fixes**: Caddyfiles starting with comments are no longer treated as empty; site modes are strictly exclusive and deduplicated by domain + scheme with mirrored / snapshot / source-cache consistency; load-balancing policies round-trip weights / header / query / cookie parameters; more reliable force-kill fallback and external Caddy instance detection; deterministic site ordering across multiple servers.
- **Logging, stats & certificate fixes**: log redaction covers `client_ip`; access log levels map from status codes, rotated logs (including `.gz`) are fully read and cached; P95 uses the nearest-rank method; certificate matching and export ignore domain ports and support wildcards, with Windows-safe export filenames.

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

