/* EasyCaddyUI v0.1.0 · embedded UI (zero external dependencies) */
let lang = 'zh', csrf = '', sites = [], status = null, settings = null;
let overviewRange = '24h', statsRange = '24h', statsCache = {}, logsCache = [];
let certsData = null, refData = [], state = null, activePage = 'overview', logTab = 'access';
let editingSite = null, editingExtras = {}, followTimer = null, previewTimer = null, checkTimer = null;
let advBasicObj = null, advOptObj = null, advCleared = {};
let bundledCaddy = false, aboutCaddyVer = '', aboutUnlocked = false, aboutClicks = 0, aboutClickAt = 0;
// 未保存修改与 hash 路由状态
const dirtyPages = { sites: false, advanced: false };
let pendingHash = '';
function clearDirty(page) { dirtyPages[page] = false; }

const EN = {
  "管理面板登录": "Dashboard login", "输入管理员密码": "Admin password", "登录": "Sign in",
  "Caddy 图形化管理": "Caddy management UI", "需要登录验证": "Authentication required",
  "输入管理员密码以继续": "Enter the admin password to continue", "管理员密码": "Admin password",
  "登录已失效，请重新登录": "Session expired, please sign in again", "密码错误": "Wrong password",
  "退出登录": "Sign out", "退出程序": "Quit app",
  "确认退出 EasyCaddyUI？将同时停止由面板启动的 Caddy。": "Quit EasyCaddyUI? Panel-managed Caddy will also be stopped.",
  "确认退出 EasyCaddyUI？（Caddy 将继续运行）": "Quit EasyCaddyUI? Caddy will keep running.",
  "当前内容为空或仅有注释，保存将清空所有站点，确认继续？": "The editor is empty or only contains comments. Saving will clear all sites. Continue?",
  "已退出，可关闭此窗口": "Exited. You can close this window.",
  "站点与反向代理热加载": "Hot-reload sites & reverse proxy",
  "多节点负载均衡与健康检查": "Multi-upstream load balancing & health checks",
  "访问统计、日志导出与证书状态": "Access stats, log export and certificate status",
  "Caddy 二进制可替换，版本自动识别": "Replaceable Caddy binary with auto version detection",
  "仅监听本机时默认免密码；远程/Web 模式自动启用登录。": "No password by default on localhost; login is enforced for web / remote mode.",
  "身份验证": "Authentication", "已关闭（仅本机）": "Off (localhost only)", "已开启": "Enabled",
  "工作台": "Workspace", "总览": "Overview", "站点与反代": "Sites & Proxy", "观测": "Observability",
  "访问统计": "Access stats", "日志": "Logs", "证书": "Certificates", "配置": "Configuration",
  "高级配置": "Advanced", "配置快照": "Snapshots", "系统": "System", "设置": "Settings", "关于": "About",
  "Caddy 二进制": "Caddy binary", "可替换": "Replaceable", "指定路径": "Set path", "检测版本": "Detect version",
  "液态玻璃": "Liquid glass", "扁平": "Flat", "切换外观风格": "Toggle appearance", "切换深浅色": "Toggle dark mode",
  "未运行": "Stopped", "运行中": "Running", "启动": "Start", "停止": "Stop", "Caddy 状态": "Caddy status",
  "Caddy 版本": "Caddy version", "托管站点": "Managed sites", "24h 请求数": "24h requests",
  "P95 响应耗时": "P95 latency", "2xx 占比": "2xx share", "请求量趋势": "Request trend",
  "JSON access log → 本地聚合索引（含轮转日志）": "JSON access log → local aggregate index (incl. rotated logs)",
  "状态码分布": "Status code distribution", "近 24h": "Last 24h", "站点速览": "Site overview",
  "管理全部": "Manage all", "域名": "Domain", "域名或 IP": "Domain or IP", "上游": "Upstream", "HTTPS": "HTTPS",
  "24h 请求": "24h requests", "状态": "Status", "上游节点健康": "Upstream health",
  "来源：GET /metrics": "Source: GET /metrics", "上游地址": "Upstream", "最近操作": "Recent activity",
  "查看全部": "View all", "站点与反向代理": "Sites & Reverse Proxy",
  "表单生成 Caddyfile，经 /adapt 预检后热加载": "Forms generate Caddyfile, validated by /adapt then hot-loaded",
  "新增站点": "Add site", "上游地址（可填多个）": "Upstreams (one or more)",
  "负载均衡策略": "Load balancing policy", "健康检查路径（可选）": "Health URI (optional)",
  "健康检查间隔": "Health check interval", "自动 HTTPS（Let's Encrypt）": "Automatic HTTPS (Let's Encrypt)",
  "gzip / zstd 压缩": "gzip / zstd compression", "保存并生效": "Save & apply", "取消": "Cancel",
  "将生成的配置": "Generated config", "策略": "Policy", "高级": "Advanced", "删除": "Delete",
  "编辑": "Edit", "生成规则说明": "How generation works",
  "所有站点都会生成统一 Caddyfile：reverse_proxy / 静态托管 / 重定向 → 经官方 /adapt 预检 → /load 热加载；每次写入前自动快照。": "All sites produce one Caddyfile: reverse_proxy / static hosting / redirect → official /adapt validation → /load hot reload; an automatic snapshot is taken before each write.",
  "支持域名、泛域名、localhost、IPv4、IPv6 及可选端口（如 192.168.1.10:8080、[::1]:8080）；禁止空格与引号。": "Accepts domains, wildcards, localhost, IPv4, IPv6 and an optional port (e.g. 192.168.1.10:8080, [::1]:8080); spaces and quotes are rejected.",
  "default · Caddy 默认（随机）": "default · Caddy default (random)",
  "round_robin · 轮询": "round_robin · round robin",
  "least_conn · 最少连接": "least_conn · least connections",
  "ip_hash · 按客户端 IP 固定": "ip_hash · pin by client IP",
  "first · 主备故障转移": "first · primary / failover",
  "weighted_round_robin · 加权轮询": "weighted_round_robin · weighted round robin",
  "还没有站点": "No sites yet",
  "点击右上角「新增站点」添加第一个反向代理或静态站点。": "Use “Add site” at the top right to create your first reverse proxy or static site.",
  "输入域名或 IP 后显示配置预览": "Enter a domain or IP to preview the generated config",
  "还没有可配置的站点": "No sites to configure yet",
  "先到「站点与反代」新增一个站点，再回来配置高级选项。": "Add a site under Sites & Proxy first, then come back to configure advanced options.",
  "先到「站点与反代」新增一个站点，再回来配置这 19 项高级选项。": "Add a site under Sites & Proxy first, then come back to configure these 19 options.",
  "去新增站点": "Add a site",
  "先新增一个站点": "Add a site to see the preview",
  "选择站点后显示配置预览": "Select a site to preview its config",
  "支持 IP:端口 或 主机名:端口（如 127.0.0.1:8080、backend:9000、[::1]:8080），回车或逗号添加、可直接粘贴多个（最多 16 项）；粘贴 http(s):// 完整地址会自动去掉协议与末尾斜杠；纯静态或整站重定向站点可留空。": "Use IP:port or hostname:port (e.g. 127.0.0.1:8080, backend:9000, [::1]:8080). Press Enter or comma to add, or paste multiple at once (up to 16). Pasting a full http(s):// URL strips the scheme and trailing slashes; leave empty for static or redirect-only sites.",
  "需要更多选项请到「高级配置 → ② 高级选项」": "More options live in Advanced → ② Advanced options",
  "按域名、路径、状态码、延迟聚合 · 数据来自 Caddy JSON access log": "Aggregated by host, path, status and latency · from Caddy JSON access log",
  "请求量与 P95 延迟": "Requests & P95 latency", "按状态段与具体状态码": "By status class and exact code",
  "Top 请求路径": "Top request paths", "按请求数排序 · 前 10": "Sorted by requests · top 10",
  "路径": "Path", "请求数": "Requests", "5xx": "5xx", "P95": "P95", "站点请求量": "Requests per site",
  "按 Host 聚合": "Aggregated by Host", "占比": "Share",
  "Caddy 原生 log { format json } → 写文件 / 轮转；导出由面板读取日志文件并过滤": "Native Caddy log { format json } → file / rotation; export reads and filters log files",
  "访问日志": "Access log", "面板审计": "UI audit", "全部级别": "All levels", "跟随刷新": "Follow",
  "刷新": "Refresh", "搜索 host / 路径 / IP …": "Search host / path / IP …",
  "面板审计日志记录登录、站点保存、配置应用、快照与回滚等管理操作（data/ui-audit.jsonl）。": "The UI audit log records login, site saves, config applies, snapshots and rollbacks (data/ui-audit.jsonl).",
  "自动 HTTPS 证书": "Automatic HTTPS certificates",
  "CertMagic 自动申请与续订，到期前 30 天自动续期": "CertMagic obtains and renews automatically, 30 days before expiry",
  "Caddy 存储目录": "Caddy storage directory", "签发者": "Issuer", "签发": "Issued", "到期": "Expires",
  "剩余": "Remaining", "自动续订": "Auto-renew", "导出 PEM": "Export PEM",
  "尚未发现证书的 HTTPS 站点": "HTTPS sites without a certificate yet", "暂无证书": "No certificates yet",
  "配置版本快照": "Configuration snapshots", "每次写入前自动备份，配错一键回滚": "Auto backup before each write, one-click rollback",
  "快照说明（可选）": "Snapshot note (optional)", "创建快照": "Create snapshot", "时间": "Time",
  "变更说明": "Change", "站点数": "Sites", "来源": "Source", "回滚": "Rollback",
  "快照保存在 data/snapshots/，包含完整 Caddy 原生 JSON；回滚前还会自动再备份当前配置。": "Snapshots live in data/snapshots/ with the full native Caddy JSON; the current config is backed up again before rollback.",
  "三层入口，最终都生成同一份 JSON": "Three entry tiers, one final JSON",
  "基础表单 → 19 项高级选项 → 手写源码；统一走 /adapt 预检 → /load 热加载": "Basic form → 19 advanced options → raw source; all go through /adapt validation → /load hot reload",
  "① 基础表单": "① Basic form", "② 高级选项 · 19 项": "② Advanced options · 19", "③ 手写源码": "③ Raw source",
  "基础字段（当前站点）": "Basic fields (current site)", "等效配置对照": "Equivalent config comparison",
  "左：Caddyfile · 右：/adapt 产出的原生 JSON": "Left: Caddyfile · Right: native JSON from /adapt",
  "19 项高级选项": "19 advanced options",
  "来源：Caddy 高频待补能力；每项都带参数说明与等效配置预览，保存时仍走 /adapt 预检 → /load 热加载": "High-frequency Caddy capabilities with parameter notes and live config preview; saving still goes through /adapt validation → /load hot reload",
  "手写配置（Caddyfile / 原生 JSON）": "Hand-written config (Caddyfile / native JSON)",
  "覆盖 Caddy 全部语法；保存前先静态检查与 /adapt 预检": "Full Caddy syntax; static check + /adapt validation before apply",
  "重新读取": "Reload", "语法检查 / 预检": "Syntax check / preflight", "尚未检查": "Not checked yet",
  "配置文档": "Config reference", "搜索指令或用途，例如 health / 压缩 / 重定向": "Search directive or purpose, e.g. health / compress / redirect",
  "Caddy 二进制与托管": "Caddy binary & supervision", "可拆卸更换": "Replaceable",
  "Caddy 可执行文件路径": "Caddy executable path", "应用路径": "Apply path", "替换并检测": "Replace & detect",
  "优先查找同目录文件。升级 Caddy 时直接替换这个文件，GUI 无需重新编译。": "Looks next to the panel first. To upgrade Caddy, replace this file — no GUI rebuild needed.",
  "当前版本": "Current version", "SHA-256": "SHA-256", "检测时间": "Detected at", "Admin API 地址": "Admin API address",
  "Caddy 存储目录（证书 / 状态，可选）": "Caddy storage directory (certs / state, optional)",
  "保存目录": "Save directory", "留空自动探测": "Auto-detect when empty",
  "用于证书页读取 certificates/**/*.crt；留空时自动探测 Caddy 默认存储目录（Windows 为 %AppData%\\Caddy）。": "Used by the Certificates page to read certificates/**/*.crt; leave empty to auto-detect Caddy's default storage directory (Windows: %AppData%\\Caddy).",
  "由面板启动 / 停止 Caddy：启动用 caddy run --resume（恢复上次 autosave 配置），停止走 POST /stop 优雅退出。": "The panel starts Caddy with `caddy run --resume` (restoring the last autosave) and stops it gracefully via POST /stop.",
  "运行偏好": "Runtime preferences", "退出面板时保持 Caddy 运行": "Keep Caddy running when the app exits",
  "关闭控制台窗口会最小化到系统托盘，Caddy 继续运行；通过托盘或「退出程序」真正退出面板时，关闭此项会同时停止由面板启动的 Caddy。": "Closing the console window minimizes the app to the system tray and keeps Caddy serving. When you really exit from the tray or Quit app, turning this off also stops panel-managed Caddy.",
  "写入前自动快照": "Auto snapshot before write",
  "每次应用配置前自动保存当前 Caddy 配置，可在「配置快照」一键回滚。": "Saves the current Caddy config before every apply so you can roll back from Snapshots.",
  "全局按域名指标（metrics per_host）": "Global per-host metrics (metrics per_host)",
  "开启后生成的 Caddyfile 顶部会加入 metrics { per_host }，/metrics 按 Host 拆分标签。": "Adds metrics { per_host } at the top of the generated Caddyfile so /metrics labels split by Host.",
  "隐藏 Windows 控制台窗口（CREATE_NO_WINDOW + HideWindow）已内建于程序，无法也无需关闭：面板启动 Caddy、探测版本、哈希密码、打开桌面窗口都不会闪黑框。": "Hiding Windows console windows (CREATE_NO_WINDOW + HideWindow) is built in and always on: starting Caddy, probing versions, hashing passwords and launching the desktop window never flash a black box.",
  "运行模式与安全边界": "Run mode & security boundary", "运行模式": "Run mode", "面板监听地址": "Panel listen address",
  "数据目录": "Data directory", "安全基线": "Security baseline", "安全基线（不可关闭）": "Security baseline (always on)",
  "Admin API 仅 127.0.0.1:2019，拒绝非本机地址": "Admin API binds 127.0.0.1:2019 only; non-loopback addresses are rejected",
  "Web 模式 / 非本机监听强制管理员密码（PBKDF2-SHA256，随机盐）": "Web mode / non-loopback listen enforces an admin password (PBKDF2-SHA256, random salt)",
  "Host / Origin 校验 + CSRF Token 防 DNS rebinding 与跨站提交": "Host / Origin checks + CSRF token prevent DNS rebinding and cross-site writes",
  "域名 / 上游 / 高级参数白名单校验，exec 使用绝对路径且不经 shell": "Allow-list validation for domains, upstreams and advanced params; exec uses absolute paths without a shell",
  "写配置前快照 + /adapt 预检 + 失败自动保留旧配置": "Snapshot before write + /adapt preflight + old config kept on failure",
  "Web 模式常驻示例（systemd）": "Web mode service example (systemd)",
  "关于 EasyCaddyUI": "About EasyCaddyUI", "随附 Caddy 版本": "Bundled Caddy version",
  "许可证": "License", "许可与开源依赖": "License & open-source dependencies",
  "责任边界": "Scope of responsibility", "引用的开源项目": "Open-source dependencies",
  "版本识别": "Version detection",
  "替换 Caddy 二进制后，在「设置」点击「检测版本」即可自动识别版本与 SHA-256。完整许可与致谢见仓库 LICENSE、NOTICE 与 README。": "Replace the Caddy binary, then click Detect version in Settings to identify its version and SHA-256. Full license and credits are in the repository LICENSE, NOTICE and README.",
  "再点 2 次查看完整许可信息": "Click 2 more times for full license details",
  "已展开许可与开源依赖": "License & open-source details revealed",
  "API 已连接": "API connected", "API 未连接": "API disconnected",
  "Caddy 运行状态": "Caddy runtime state", "Admin API 状态": "Admin API status",
  "已连接": "Connected", "未连接": "Disconnected",
  "运行中 · 面板托管": "Running · managed by panel", "运行中 · 外部实例": "Running · external instance",
  "面板托管": "Managed by panel", "外部运行": "External instance",
  "已内置无控制台子进程封装：启动 Caddy、检测版本、哈希密码都不会弹出黑色控制台窗口。": "Console window hiding is built in: starting Caddy, detecting versions and hashing passwords never flash a console window.",
  "客户端请求": "Client", "随机挑选": "Random pick", "不指定策略": "No policy set",
  "Caddy 默认": "Caddy default", "随机": "Random",
  "不指定策略时，Caddy 会从可用上游里随机挑选一台。": "When no policy is set, Caddy picks an available upstream at random.",
  "适用：单台上游，或对分流均匀性要求不高的简单场景。": "Best for: a single upstream or simple setups that do not need even distribution.",
  "轮询": "Round robin", "最常用": "Most common",
  "请求按顺序依次发给 A → B → C → A，每台分到的数量几乎相同。": "Requests go to A → B → C → A in order, so each host receives roughly the same share.",
  "适用：多台性能相近、无登录会话的 API 或静态服务。": "Best for: similar-capacity stateless APIs or static services.",
  "①→②→③ 依次循环": "① → ② → ③ in order",
  "最少连接": "Least connections", "繁忙服务推荐": "Recommended for slow services",
  "每次把新请求交给当前「正在处理的连接数最少」的那台，谁闲给谁。": "Each new request goes to the host with the fewest active connections.",
  "适用：请求耗时差异大（如行情查询、批量选股），避免慢请求堆在一台。": "Best for: workloads with uneven latency, preventing slow requests from piling onto one host.",
  "当前连接数": "Active connections", "选最闲的 B": "Pick the idlest: B",
  "按客户端 IP 固定": "Pin by client IP", "会话保持": "Session affinity",
  "按客户端 IP 做哈希，同一个访客始终打到同一台上游，不走形。": "Hashes the client IP so the same visitor always reaches the same upstream.",
  "适用：上游有本地缓存或本地 Session、且不方便共享的场景。": "Best for: upstreams with local cache or session state that is hard to share.",
  "IP .8 → 固定 A": "IP .8 → pinned to A", "同一 IP 不换机器": "Same IP stays on one host",
  "主备故障转移": "Primary / failover", "容灾": "Failover",
  "平时全部流量给第一台 A；只有 A 连接失败时，才自动切到 B、C 顶上。": "All traffic goes to the first host A; B and C take over only when A is unreachable.",
  "适用：一主一备、热备降级，或主库故障切只读副本。": "Best for: active-standby setups or switching to a read replica on failure.",
  "正常全走 A": "All traffic to A", "B / C 待命": "B / C standby", "A 挂了才启用备机": "Failover only if A fails",
  "加权轮询": "Weighted round robin", "异构机器": "Mixed capacity",
  "按权重比例分配：权重高的机器分到更多请求，例如 3 : 2 : 1。": "Splits traffic by weight: stronger hosts receive more requests, e.g. 3 : 2 : 1.",
  "适用：三台机器配置不一样，给性能强的多分活。": "Best for: hosts with different capacity so stronger ones handle more.",
  "权重 3": "weight 3", "权重 2": "weight 2", "权重 1": "weight 1", "按比例 3 : 2 : 1": "Ratio 3 : 2 : 1",
  "底层 Web 服务器与反向代理（Full 包原样随附官方二进制）": "Underlying web server & reverse proxy (Full bundle ships the official binary unmodified)",
  "Caddy 内置 ACME 自动签发与续期引擎": "ACME auto-issuance & renewal engine built into Caddy",
  "Caddyfile 文档": "Caddyfile docs",
  "语法参考与补全字典依据（仅文档，未复制代码）": "Syntax reference & completion dictionary source (docs only, no code copied)",
  "本项目原创图标与字标": "Original icons & wordmark of this project",
  "贡献者：TamKingsley（项目发起人与主要贡献者）。欢迎 Issue 与 PR，详见 CONTRIBUTING.md。替换 Caddy 二进制后点击设置页「检测版本」即可看到版本自动识别效果。完整许可与致谢见仓库 LICENSE、NOTICE 与 README。": "Contributor: TamKingsley (founder & main contributor). Issues and PRs are welcome — see CONTRIBUTING.md. Replace the Caddy binary, then click Detect version in Settings to see automatic version detection. Full license and credits: see LICENSE, NOTICE and README in the repository.",
  "有彩蛋？再点 2 次版本号…": "An easter egg? Click the version 2 more times…",
  "彩蛋已解锁：详细许可与开源依赖已展开": "Easter egg unlocked: detailed licenses & open-source dependencies revealed",
  "暂无数据": "No data yet", "暂无站点": "No sites", "确认删除该站点？": "Delete this site?", "健康": "Healthy", "已摘除": "Unhealthy",
  "请使用至少 6 位管理员密码": "Password must be at least 6 characters",
  "输入管理员密码以继续": "Enter the admin password to continue",
  "反向代理": "Reverse proxy", "静态站点": "Static site", "重定向": "Redirect", "表单": "Form",
  "高级模式": "Advanced", "手动": "Manual", "设置": "Settings", "回滚前": "Restore",
  "近 24h 请求": "24h requests", "平均延迟": "Avg latency", "错误率": "Error rate", "总请求数": "Total requests",
  "查询中…": "Loading…", "保存成功": "Saved", "已保存": "Saved", "操作成功": "Done", "已创建快照": "Snapshot created",
  "已回滚": "Rolled back", "预检通过": "Preflight passed", "预检失败": "Preflight failed",
  "静态检查通过": "Static check passed", "静态检查未通过": "Static check failed",
  "Caddy 未运行，仅完成静态检查": "Caddy is not running; static check only",
  "Caddy 未运行，无法 /adapt 预检": "Caddy is not running; /adapt preflight skipped",
  "个错误": "error(s)", "个警告": "warning(s)", "个指令": "directive(s)",
  "静态检查通过 · 等待 /adapt 预检": "Static check passed · waiting for /adapt preflight",
  "静态检查通过，/adapt 预检未通过": "Static check passed, /adapt preflight failed",
  "静态检查 + /adapt 预检通过": "Static check + /adapt preflight passed",
  "静态检查未通过": "Static check failed",
  "反代必配 · 6 项": "Proxy essentials · 6",
  "路由与静态站 · 4 项": "Routing & static · 4",
  "安全认证 · 3 项": "Auth · 3",
  "证书与观测 · 6 项": "TLS & observability · 6",
  "主动健康检查": "Active health check", "被动熔断": "Passive circuit breaker",
  "请求与响应头改写": "Request / response header rewrite", "可信代理": "Trusted proxies",
  "失败重试": "Retries on failure", "粘性会话": "Sticky sessions", "剥离路径前缀": "Strip path prefix",
  "内部重写": "Internal rewrite", "重定向与响应头": "Redirect & response headers",
  "静态文件托管": "Static file hosting", "基础认证": "Basic auth", "外部认证": "Forward auth",
  "IP 访问控制": "IP access control", "IP 白名单": "IP allowlist", "IP 黑名单": "IP blocklist",
  "IP 白名单（可选）": "IP allowlist (optional)", "IP 黑名单（可选）": "IP blocklist (optional)",
  "按访客 IP 或网段放行/拦截：白名单非空时仅名单内可访问，黑名单始终拒绝，命中返回 403。": "Allow or block visitors by IP or CIDR: a non-empty allowlist permits only listed addresses, the blocklist is always denied, blocked requests get 403.",
  "站点前有 CDN / 反向代理时，需同时在「可信代理」填入代理网段，否则匹配到的是代理 IP": "Behind a CDN or reverse proxy, add the proxy ranges to Trusted proxies; otherwise the matcher sees the proxy IP",
  "白名单非空时只允许名单内 IP/网段访问，其余返回 403；黑名单中的 IP/网段始终拒绝。支持 CIDR 与单个 IP，空格或逗号分隔；站点前有 CDN/反代时需同时配置「可信代理」。": "When the allowlist is non-empty only listed IPs/ranges may access the site; everything else gets 403. Addresses in the blocklist are always denied. Accepts CIDR ranges and single IPs separated by spaces or commas. Behind a CDN or reverse proxy, also configure Trusted proxies.",
  "DNS-01 挑战": "DNS-01 challenge", "到期提醒邮箱": "ACME email", "DNS 解析器": "DNS resolvers",
  "指标暴露": "Metrics", "日志脱敏": "Log IP masking", "日志轮转与保留": "Log rotation & retention",
  "定期探测上游，失败自动摘除，配多上游时几乎必填": "Periodically probe upstreams and remove failing ones; almost required with multiple upstreams",
  "后端连续报错先隔离一段时间，避免雪崩": "Isolate an upstream for a while after consecutive failures to avoid cascading outages",
  "透传 X-Forwarded-For、改 Host、补安全响应头": "Pass X-Forwarded-For, rewrite Host, add security response headers",
  "只信任指定代理送来的 X-Forwarded-*，统计量才准确": "Trust X-Forwarded-* only from listed proxies so client IP metrics stay accurate",
  "某台上游连接失败时自动换一台重试，减少偶发 502": "Retry another upstream when one fails to connect, reducing sporadic 502s",
  "同一访客固定命中同一上游，适合有本地会话的服务": "Pin a visitor to the same upstream; good for local session state",
  "转发前去掉 /api 前缀，后端无需改路由": "Strip the /api prefix before forwarding so the backend needs no route changes",
  "SPA 刷新 404 时回退到 /index.html": "Fall back to /index.html on SPA refresh 404",
  "旧域名跳转、HSTS、CORS 头等响应头设置": "Redirect old domains, set HSTS / CORS response headers",
  "顺手托管前端构建产物或静态资源": "Serve frontend build output or static assets directly",
  "给内部接口或面板加用户名 + 密码保护（保存时由 caddy hash-password 生成 bcrypt 哈希）": "Protect internal routes with user + password (hashed with caddy hash-password on save)",
  "把认证交给 Authelia / Authentik 等统一登录服务": "Delegate auth to Authelia / Authentik or similar",
  "签泛域名证书，或 80 端口不可达时使用；需带 DNS 插件的自定义 Caddy": "Issue wildcard certs or when port 80 is unreachable; requires a custom Caddy with the DNS plugin",
  "ACME 注册与证书到期提醒邮箱": "Email for ACME registration and expiry notices",
  "配合 DNS-01 指定挑战使用的解析器（如 223.5.5.5）": "Resolvers used for DNS-01 challenges (e.g. 223.5.5.5)",
  "在站点级启用 Prometheus 指标；全局按域名拆分在设置页开启": "Enable Prometheus metrics for this site; global per-host split is in Settings",
  "掩码访客 IP（request>remote_ip ip_mask 16 32）": "Mask visitor IPs (request>remote_ip ip_mask 16 32)",
  "外部配置": "External config",
  "该负载均衡策略来自高级配置或外部配置，表单会原样保留。": "This load balancing policy comes from advanced/external config and is preserved by the form.",
  "掩码访客 IP（同时脱敏 request.remote_ip 与 request.client_ip）": "Mask visitor IPs (both request.remote_ip and request.client_ip)",
  "按时间点轮转、保留 90 天；默认 gzip 压缩，可关闭": "Rotate at a fixed time, retain 90 days; gzip enabled by default, can be turned off",
  "健康检查端口": "Health port", "被动熔断窗口": "Fail duration", "失败次数阈值": "Max fails",
  "请求头改写": "Request headers", "响应头改写": "Response headers", "重试次数": "Retries",
  "重试时长": "Try duration", "Cookie 名称": "Cookie name", "前缀": "Prefix", "rewrite 目标": "rewrite target",
  "try_files 回退": "try_files fallback", "重定向目标": "Redirect target", "状态码": "Status code",
  "站点响应头": "Site response headers", "根目录": "Root directory", "用户名": "Username",
  "密码（留空保持原哈希）": "Password (blank keeps existing hash)", "认证地址": "Auth URL",
  "校验路径": "Verify URI", "提供商": "Provider", "邮箱": "Email", "解析器": "Resolvers",
  "轮转时间": "Rotate at", "保留时长": "Keep for", "关闭压缩": "Disable compression",
  "启用": "Enabled", "关闭": "Off", "检测版本": "Detect version",
  "操作成功": "Done", "已保存设置": "Settings saved", "状态码分布与延迟": "Status distribution & latency",
  "站点表单已默认开启 JSON 访问日志。": "Site forms enable JSON access logs by default.",
  "密码": "Password", "新密码（留空保持原哈希）": "New password (blank keeps existing hash)",
  "官方二进制不含 DNS 插件，预检会提示未注册模块；请改用 xcaddy 构建的 Caddy": "The official binary does not include DNS plugins; preflight will report an unregistered module — use a Caddy built with xcaddy.",
  "P95 延迟": "P95 latency", "5xx 错误率": "5xx error rate", "日志文件": "Log files",
  "警告": "Warn", "错误": "Error",
  "三层只是不同输入方式：基础表单与高级选项都会生成 Caddyfile，再交给 Caddy /adapt 转为权威 JSON；手写源码可直接写 Caddyfile 或原生 JSON，保存前先静态检查与 /adapt 预检（不改线上配置）。": "The three tiers are just different inputs: the basic form and advanced options generate a Caddyfile which Caddy /adapt turns into authoritative JSON; raw source accepts Caddyfile or native JSON with static check + /adapt preflight before apply (no live changes during preflight).",
  "来源于 Caddy 高频待补能力；每项都带参数说明与等效配置预览，保存时仍走 /adapt 预检 → /load 热加载": "Caddy high-frequency capabilities with parameter notes and live config preview; saving still goes through /adapt preflight → /load hot reload",
  "基础与上游": "Basics & upstream", "访问控制": "Access control",
  "可选 · 按访问来源放行或拦截": "Optional · allow or block by client IP",
  "HTTPS 与 TLS": "HTTPS & TLS", "自动申请证书，或改用内部自签 / 自定义证书": "Auto ACME certificates, internal CA or custom certificates",
  "启用 HTTPS": "Enable HTTPS", "HSTS 严格传输安全": "HSTS (strict transport security)",
  "证书方式": "Certificate mode", "自动申请（Let's Encrypt / ZeroSSL）": "Automatic (Let's Encrypt / ZeroSSL)",
  "内部自签（Caddy 本地 CA）": "Internal CA (self-signed)", "自定义证书文件": "Custom certificate files",
  "最低 TLS 版本": "Minimum TLS version", "默认（TLS 1.2 / 1.3）": "Default (TLS 1.2 / 1.3)",
  "ACME 邮箱（可选）": "ACME email (optional)", "证书文件（PEM，含证书链）": "Certificate file (PEM chain)",
  "私钥文件（PEM）": "Private key file (PEM)",
  "使用 Caddy 内部 CA 为域名 / IP 自签证书：无需公网域名与 80/443，浏览器首次访问会提示不受信任，适合内网与本地测试。": "Issues a self-signed certificate for the domain / IP with Caddy's internal CA: no public domain or ports 80/443 required; browsers show an untrusted warning on first visit. Good for LAN and local testing.",
  "当前地址是 IP / localhost，公网 ACME 通常无法签发证书；建议改用「内部自签（Caddy 本地 CA）」或自定义证书。": "This address is an IP / localhost, so public ACME cannot issue a certificate; switch to Internal CA or custom certificate files.",
  "启用后 Caddy 自动为站点监听 HTTPS；域名需解析到本机且 80/443 可达。HSTS 会要求浏览器后续强制走 HTTPS，请确认证书可用后再开启。": "When enabled, Caddy serves the site over HTTPS; the domain must resolve here and ports 80/443 must be reachable. HSTS forces browsers to use HTTPS from then on — enable it only once certificates work.",
  "白名单非空时只允许名单内 IP/网段访问，其余返回 403；黑名单始终拒绝。支持单个 IP 与 CIDR 网段，回车或逗号添加、可直接粘贴多个（最多 32 项）；站点前有 CDN/反代时需同时配置「可信代理」。": "When the allowlist is non-empty only listed IPs/ranges may access the site; everything else gets 403. Addresses in the blocklist are always denied. Accepts single IPs and CIDR ranges; press Enter or comma to add, paste multiple at once (up to 32). Behind a CDN or reverse proxy, also configure Trusted proxies.",
  "移除": "Remove", "继续添加…": "Add more…", "客户端": "Client",
  "点击编辑": "Click to edit", "点击标签可编辑": "click a tag to edit", "编辑标签": "Edit tag",
  "输入 IP 或 CIDR，回车添加": "Enter an IP or CIDR, press Enter",
  "格式不正确：": "Invalid format: ", "{label}格式不正确：": "Invalid {label}: ", "已添加 {n} 项，最多 {max} 项": "{n} added, up to {max}",
  "最多只能添加 {max} 项": "At most {max} entries allowed", "支持单个 IP / CIDR，可一次粘贴多个": "Single IPs or CIDRs; paste multiple at once",
  "已关闭 HTTPS，站点将以 HTTP 监听": "HTTPS is off; this site will be served over HTTP",
  "内部自签：使用 Caddy 本地 CA，适合内网与 IP / localhost 测试。": "Internal CA: uses Caddy's local CA, good for LAN and IP / localhost testing.",
  "先到「站点与反代」新增一个站点，再回来配置这 20 项高级选项。": "Add a site under Sites & Proxy first, then come back to configure these 20 options.",
  "基础表单 → 20 项高级选项 → 手写源码；统一走 /adapt 预检 → /load 热加载": "Basic form → 20 advanced options → raw source; all go through /adapt validation → /load hot reload",
  "② 高级选项 · 20 项": "② Advanced options · 20", "20 项高级选项": "20 advanced options",
  "TLS 与观测 · 7 项": "TLS & observability · 7",
  "HTTPS / TLS 策略": "HTTPS / TLS policy",
  "站点级 HTTPS 证书方式、最低 TLS 版本与 HSTS；IP / 内网站点可选内部自签。": "Site-level certificate mode, minimum TLS version and HSTS; internal CA is available for IP / LAN sites.",
  "旧域名跳转、CORS 等响应头设置": "Redirect old domains, set CORS and other response headers",
  "证书文件": "Certificate file", "私钥文件": "Private key file",
  "确认": "Confirm", "请确认": "Please confirm", "删除站点": "Delete site", "已删除": "Deleted", "回滚快照": "Restore snapshot",
  "请填写域名": "Domain is required",
  "将从 Caddy 配置中移除该站点并立即热加载生效；写配置前会自动保存快照，可在「配置快照」回滚。": "This site will be removed from the Caddy config and hot-reloaded immediately. A snapshot is saved before writing, so you can roll back from Snapshots.",
  "确认恢复此快照？回滚前会自动备份当前配置，回滚后立即热加载生效。": "Restore this snapshot? The current config is backed up first and hot-reloaded immediately after restoring.",
  "未保存的更改": "Unsaved changes", "放弃修改": "Discard changes",
  "当前页面有未保存的更改，离开后这些修改将丢失。确定继续？": "This page has unsaved changes that will be lost if you leave. Continue?",
  "请填写域名或 IP": "Enter a domain or IP", "域名长度不能超过 255 个字符": "Domain must be at most 255 characters",
  "域名不能包含空格、引号或花括号等特殊字符": "Domain cannot contain spaces, quotes, braces or other special characters",
  "IPv6 地址格式不正确，应为 [地址] 或 [地址]:端口": "Invalid IPv6 address; use [address] or [address]:port",
  "IPv6 地址请用方括号包裹，例如 [::1]:8080": "Wrap IPv6 addresses in brackets, e.g. [::1]:8080",
  "端口需为 1–65535 的数字": "Port must be a number between 1 and 65535",
  "IPv4 地址格式不正确（每段 0–255）": "Invalid IPv4 address (each octet must be 0–255)",
  "泛域名格式不正确，例如 *.example.com": "Invalid wildcard domain, e.g. *.example.com",
  "域名格式不正确，例如 app.example.com 或 192.168.1.10": "Invalid domain, e.g. app.example.com or 192.168.1.10",
  "导入": "Import", "配置导出与导入": "Export & import",
  "以 Caddyfile 或应用配置包备份，换机 / 重装后一键恢复": "Back up as Caddyfile or an app config bundle and restore after moving or reinstalling",
  "导出 Caddyfile": "Export Caddyfile", "导出应用配置": "Export app config", "导入 Caddyfile": "Import Caddyfile", "导入应用配置": "Import app config",
  "导出的 Caddyfile 为当前生效配置原文；应用配置包为 JSON，含全部站点、Caddyfile 与可移植偏好（自动快照、按域名指标等）。导入时先校验并确认影响范围，确认后经 /adapt 预检再热加载，写入前仍会自动快照。": "The exported Caddyfile is the current active config source; the app config bundle is JSON with all sites, the Caddyfile and portable preferences (auto snapshot, per-host metrics, etc.). Imports are validated, confirmed, then /adapt-checked and hot-loaded, with an automatic snapshot first.",
  "选择文件，或直接粘贴内容到下方": "Pick a file, or paste the content below",
  "导入并应用": "Import & apply", "已导出 Caddyfile": "Caddyfile exported", "已导出应用配置": "App config exported",
  "选择文件或直接粘贴 Caddyfile：先经 /adapt 预检，确认后热加载生效；导入内容成为当前生效配置，并同步站点列表。": "Pick a file or paste a Caddyfile: it is /adapt-checked, then hot-loaded after confirmation; the imported content becomes the active config and the site list is synced.",
  "选择文件或粘贴应用配置包（由「导出应用配置」生成的 JSON）：恢复全部站点与可移植偏好，现有站点会被覆盖。": "Pick a file or paste an app config bundle (JSON from Export app config): restores all sites and portable preferences, overwriting current sites.",
  "文件过大（上限 2 MB）": "File too large (max 2 MB)", "读取文件失败": "Failed to read the file", "请先选择文件或粘贴内容": "Choose a file or paste content first",
  "将用导入的 Caddyfile 替换当前生效配置（当前 {n} 个站点）。": "The imported Caddyfile will replace the active config (currently {n} sites).",
  "保存前经 /adapt 校验语法，写入前自动快照；失败时保留原配置。": "Syntax is checked through /adapt before saving and a snapshot is taken first; on failure the previous config is kept.",
  "Caddyfile 已导入并生效": "Caddyfile imported and applied", "不是有效的 JSON 配置包": "Not a valid JSON config bundle",
  "导入站点数": "Sites to import", "当前站点数": "Current sites",
  "导入后现有站点配置会被覆盖并立即生效；写入前自动快照，可随时回滚。": "Existing site config will be overwritten and applied immediately; a snapshot is taken first so you can roll back anytime.",
  "应用配置已导入并生效": "App config imported and applied"
};

const EN_HTML = {
  noteHealth: 'Native Caddy metric <span class="mono">caddy_reverse_proxy_upstreams_healthy</span>: 1 = healthy, 0 = removed. Set <span class="mono">health_uri</span> on a site to enable active checks.',
  noteStats: 'Stats are computed in memory from <span class="mono">data/access.log</span> and rotated files (<span class="mono">.gz</span> included): zero third-party dependencies, original logs untouched. Windows are 24h / 7d / 30d.',
  noteCertMissing: 'After enabling automatic HTTPS, Caddy issues a certificate via ACME once the domain resolves to this host and ports 80/443 are reachable; for local development enable <span class="mono">local_certs</span> to use the internal CA. Refresh this page after issuance.',
  noteCerts: 'Certificates are read from Caddy storage (<span class="mono">certificates/**/*.crt</span>) and only public certificate metadata is parsed. Export provides the PEM certificate chain only, never the private key. Renewal is done by CertMagic inside Caddy.',
  noteBoundary: 'Caddy core (HTTP / TLS / ACME / reverse proxy / logs / metrics) is maintained by upstream <a href="https://github.com/caddyserver/caddy" target="_blank" rel="noopener">caddyserver/caddy</a>; the Full bundle ships the <strong>official Caddy v2.11.9 binary</strong> (Apache-2.0) unmodified, while the Lite package does not include Caddy and expects you to provide it. EasyCaddyUI only serves the UI management layer — all underlying implementation is Caddy.',
  noteLicense: 'The management UI and backend are licensed under Apache-2.0. <strong>Caddy®</strong> is a registered trademark of Stack Holdings GmbH; this is an independent community project not affiliated with Caddy and does not use its official logo.',
  webModeSample: './easycaddyui --mode web --addr 0.0.0.0:8090 --no-gui --password \'change-me\'\n# Run it under systemd / a Windows service wrapper; put an HTTPS reverse proxy in front and restrict source IPs.'
};
const ZH_HTML = {};
document.querySelectorAll('[data-i18n-html]').forEach(e => { ZH_HTML[e.dataset.i18nHtml] = e.innerHTML; });
const PAGE_GROUPS = { overview: '工作台', sites: '工作台', stats: '观测', logs: '观测', certs: '观测', advanced: '配置', snapshots: '配置', settings: '系统', about: '系统' };
const PAGE_NAMES = { overview: '总览', sites: '站点与反代', stats: '访问统计', logs: '日志', certs: '证书', advanced: '高级配置', snapshots: '配置快照', settings: '设置', about: '关于' };

function t(s, vars) {
  let v = lang === 'en' ? (EN[s] ?? s) : s;
  if (vars) for (const k in vars) v = v.split('{' + k + '}').join(vars[k]);
  return v;
}
function tf(key, vars) {
  let v = lang === 'en' ? (EN[key] ?? key) : key;
  if (vars) for (const k in vars) v = v.split('{' + k + '}').join(vars[k]);
  return v;
}
function esc(s) { return String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c])); }
function clone(o) { if (o === undefined || o === null) return o; return JSON.parse(JSON.stringify(o)); }
function fmtErr(e) { return localizeError(e && e.message ? e.message : String(e)); }
// server-error-i18n:start
// 后端错误以中文为准；英文模式按「精确匹配 + 参数化规则」翻译，未命中则原样返回。
const ERROR_TERMS_EN = {
  '上游地址': 'Upstream', 'IP 白名单': 'IP allowlist', 'IP 黑名单': 'IP blocklist',
  '可信代理': 'Trusted proxies', 'DNS 解析器': 'DNS resolvers',
  '证书文件': 'Certificate file', '私钥文件': 'Private key file'
};
const ERROR_EXACT_EN = {
  'ACME 邮箱格式不合法': 'Invalid ACME email format',
  '/adapt 未返回有效的 result 配置': '/adapt returned no valid result config',
  'Caddy /config/ 返回非法 JSON': 'Caddy /config/ returned invalid JSON',
  'Caddy 启动超时，请查看 data/caddy-stdout.log': 'Caddy start timed out; see data/caddy-stdout.log',
  'Caddy 已在运行（admin 可达），无需重复启动': 'Caddy is already running (admin reachable); no need to start it again',
  'Caddy 未在运行': 'Caddy is not running',
  'Caddy 未运行，请先启动 Caddy 再应用配置': 'Caddy is not running; start Caddy before applying the configuration',
  'Caddy 正在启动中': 'Caddy is starting',
  'Caddy 进程已退出，请查看 data/caddy-stdout.log': 'Caddy process exited; see data/caddy-stdout.log',
  'DNS 解析器需与 DNS-01 挑战同时启用': 'DNS resolvers require the DNS-01 challenge to be enabled',
  'DNS-01 提供商名称只允许小写字母、数字和下划线': 'DNS-01 provider name allows only lowercase letters, digits and underscores',
  'JSON 配置语法错误': 'Invalid JSON configuration syntax',
  'TLS 最低版本只支持 1.2 或 1.3': 'TLS minimum version only supports 1.2 or 1.3',
  'caddy hash-password 返回了无法识别的哈希': 'caddy hash-password returned an unrecognized hash',
  'max_fails 需在 0~1000 之间': 'max_fails must be between 0 and 1000',
  'try_files 回退目标不合法（需以 / 开头）': 'Invalid try_files fallback target (must start with /)',
  '上游地址数量需在 1~16 之间': 'Upstream count must be between 1 and 16',
  '上游地址数量需在 1~16 之间（静态托管或整站重定向站点可留空）': 'Upstream count must be between 1 and 16 (may be empty for static or redirect-only sites)',
  '上游权重仅适用于 weighted_round_robin 策略': 'Upstream weights only apply to the weighted_round_robin policy',
  '健康检查端口需在 1~65535 之间': 'Health check port must be between 1 and 65535',
  '健康检查路径不合法': 'Invalid health check URI',
  '健康检查间隔格式不合法（示例 10s）': 'Invalid health check interval (e.g. 10s)',
  '内部重写目标不合法（需以 / 开头）': 'Invalid internal rewrite target (must start with /)',
  '剥离路径前缀需形如 /api（以 / 开头、不能以 / 结尾、不能含空格）': 'Stripped path prefix must look like /api (starts with /, no trailing /, no spaces)',
  '加权轮询权重数量需与上游数量一致': 'Weighted round-robin weights must match the upstream count',
  '加权轮询权重需为非负整数': 'Weighted round-robin weights must be non-negative integers',
  '基础认证密码哈希不是合法的 bcrypt 格式': 'Basic auth password hash is not a valid bcrypt hash',
  '基础认证密码至少 4 位': 'Basic auth password must be at least 4 characters',
  '基础认证用户名只允许字母、数字、点、下划线、@ 和连字符': 'Basic auth username allows only letters, digits, dots, underscores, @ and hyphens',
  '基础认证需要同时填写用户名和密码': 'Basic auth requires both username and password',
  '基础认证需要填写用户名': 'Basic auth requires a username',
  '外部认证地址需为 http(s):// 开头的 URL': 'External auth URL must start with http(s)://',
  '外部认证校验路径需以 / 开头': 'External auth verify path must start with /',
  '失败重试次数需在 0~20 之间': 'Retry count must be between 0 and 20',
  '密码长度至少 6 位': 'Password must be at least 6 characters',
  '日志保留时长格式不合法（示例 90d 或 2160h）': 'Invalid log retention format (e.g. 90d or 2160h)',
  '日志轮转时间需为 HH:MM（如 00:00）': 'Log roll time must be HH:MM (e.g. 00:00)',
  '粘性会话 Cookie 名称只允许字母、数字、下划线和连字符': 'Sticky session cookie name allows only letters, digits, underscores and hyphens',
  '自定义证书需要同时填写证书文件和私钥文件': 'Custom certificates require both certificate and key files',
  '被动熔断窗口格式不合法（示例 30s）': 'Invalid passive fail window format (e.g. 30s)',
  '请选择 caddy 可执行文件而不是目录': 'Select the Caddy executable file, not a directory',
  '路径不能为空': 'Path cannot be empty',
  '重定向状态码只支持 301 / 302 / 307 / 308': 'Redirect status code must be 301, 302, 307 or 308',
  '重定向目标不合法（需以 http(s):// 或 / 开头）': 'Invalid redirect target (must start with http(s):// or /)',
  '重试时长格式不合法（示例 5s）': 'Invalid retry duration format (e.g. 5s)',
  '静态托管与整站重定向不能同时启用，请只保留一种站点模式': 'Static hosting and site redirect cannot both be enabled; keep only one site mode',
  '静态托管或整站重定向站点不能同时填写上游地址，请清空上游后再保存': 'Static or redirect sites cannot have upstreams; clear upstreams before saving',
  '静态站点根目录不合法': 'Invalid static site root directory',
  '非法快照 ID': 'Invalid snapshot ID',
  '未找到 Caddy 二进制，无法生成 basic_auth 哈希': 'Caddy binary not found; cannot generate basic_auth hash',
  '未找到 Caddy 二进制，请放到面板同目录或在设置中指定路径': 'Caddy binary not found; place it next to the app or set its path in Settings',
  'CSRF 校验失败': 'CSRF check failed',
  'Caddy 存储目录不存在或不是目录': 'Caddy storage directory does not exist or is not a directory',
  'Caddy 未运行': 'Caddy is not running',
  'Caddy 未运行，无法读取当前配置': 'Caddy is not running; cannot read the current config',
  '密码错误': 'Wrong password',
  '快照不存在': 'Snapshot not found',
  '站点地址不合法': 'Invalid site address',
  '请求格式错误': 'Malformed request',
  '需要登录': 'Sign-in required',
  'Admin API 只能绑定本机 127.0.0.1 / localhost / ::1': 'Admin API must bind to local 127.0.0.1 / localhost / ::1',
  '--auth 只能是 auto、on 或 off': '--auth must be auto, on or off',
  '--mode 只能是 local 或 web': '--mode must be local or web',
  'web 模式或非本机监听地址必须启用登录验证，不能用 --auth off': 'Web mode (or non-loopback listen address) requires authentication; --auth off is not allowed',
  '没有可导出的 Caddyfile（尚未配置站点）': 'No Caddyfile to export (no sites configured yet)',
  'Caddyfile 内容不能为空': 'Caddyfile content cannot be empty',
  '不是 EasyCaddyUI 的配置包': 'Not an EasyCaddyUI config bundle',
  '站点数量过多（最多 2000 个）': 'Too many sites (max 2000)'
};
const ERROR_RULES_EN = [
  [/^预检未通过：([\s\S]+)$/, m => 'Preflight failed: ' + m[1]],
  [/^加载失败（原配置已保留）：([\s\S]+)$/, m => 'Load failed (previous config kept): ' + m[1]],
  [/^\/(adapt) 返回非法 JSON: ([\s\S]+)$/, m => '/adapt returned invalid JSON: ' + m[2]],
  [/^Caddy (\S+) (\S+) 返回 (\d+): ([\s\S]*)$/, m => `Caddy ${m[1]} ${m[2]} returned ${m[3]}: ${m[4]}`],
  [/^caddy hash-password 失败：([\s\S]+)$/, m => 'caddy hash-password failed: ' + m[1]],
  [/^settings\.json 解析失败：([\s\S]+)$/, m => 'Failed to parse settings.json: ' + m[1]],
  [/^启动 Caddy 失败：([\s\S]+)$/, m => 'Failed to start Caddy: ' + m[1]],
  [/^文件不存在：([\s\S]+)$/, m => 'File not found: ' + m[1]],
  [/^端口已被其它程序占用：([\s\S]+)$/, m => 'Port is already in use by another program: ' + m[1]],
  [/^原站点 (.+) 不存在，可能已被删除，请刷新后重试$/, m => `Original site ${m[1]} no longer exists; refresh and try again`],
  [/^目标域名已存在站点：(.+)$/, m => 'Target site already exists: ' + m[1]],
  [/^站点地址格式不合法：(.+?)（支持域名、泛域名、localhost 或 IP，可带端口）$/, m => `Invalid site address: ${m[1]} (domains, wildcards, localhost or IPs, with optional port)`],
  [/^未找到 (.+) 的证书（Caddy 存储目录：(.+)）$/, m => `Certificate for ${m[1]} not found (Caddy storage dir: ${m[2]})`],
  [/^静态根目录不合法：(.+)$/, m => 'Invalid static root directory: ' + m[1]],
  [/^静态根目录不能与(.+?)重叠（(.+)），否则会把配置或私钥暴露给访问者$/, m => `Static root cannot overlap with ${m[1]} (${m[2]}); otherwise config or private keys could be exposed`],
  [/^静态根目录不能是用户主目录：(.+)$/, m => 'Static root cannot be the user home directory: ' + m[1]],
  [/^静态根目录不能是磁盘根目录：(.+)$/, m => 'Static root cannot be a drive root: ' + m[1]],
  [/^面板端口 (\d+) 起连续 50 个端口均被占用$/, m => `Ports ${m[1]}–${Number(m[1]) + 49} are all occupied`],
  [/^不支持的证书方式：(.+)$/, m => 'Unsupported certificate mode: ' + m[1]],
  [/^不支持的负载均衡策略：(.+)$/, m => 'Unsupported load balancing policy: ' + m[1]],
  [/^上游地址包含非法字符：(.+)$/, m => 'Upstream contains invalid characters: ' + m[1]],
  [/^头字段包含非法字符：(.+)$/, m => 'Header contains invalid characters: ' + m[1]],
  [/^头字段包含非法花括号：(.+)$/, m => 'Header contains invalid braces: ' + m[1]],
  [/^头字段格式应为「名称 值」：(.+)$/, m => 'Header must look like "Name value": ' + m[1]],
  [/^(.+?) 不是合法 CIDR：(.+)$/, m => `${ERROR_TERMS_EN[m[1]] || m[1]} is not a valid CIDR: ${m[2]}`],
  [/^(.+?) 不是合法 IP：(.+)$/, m => `${ERROR_TERMS_EN[m[1]] || m[1]} is not a valid IP: ${m[2]}`],
  [/^(.+?) 数量过多$/, m => `${ERROR_TERMS_EN[m[1]] || m[1]}: too many entries`],
  [/^(.+?) 负载均衡策略需要填写合法的请求头\/查询参数名$/, m => `Load balancing policy ${m[1]} requires a valid header/query parameter name`],
  [/^(.+?)路径不合法$/, m => `Invalid ${ERROR_TERMS_EN[m[1]] || m[1]} path`],
  [/^不支持的配置包版本：(\d+)$/, m => 'Unsupported config bundle version: ' + m[1]],
  [/^站点 (.+) 校验失败：([\s\S]+)$/, m => `Site ${m[1]} failed validation: ${localizeError(m[2])}`],
  [/^配置包中存在重复站点：(.*)$/, m => 'Duplicate site in config bundle: ' + m[1]],
  [/^登录失败次数过多，请 (\d+) 秒后再试$/, m => `Too many failed sign-in attempts, try again in ${m[1]}s`]
];
function localizeError(msg) {
  const s = String(msg == null ? '' : msg);
  if (lang !== 'en' || !s) return s;
  if (ERROR_EXACT_EN[s]) return ERROR_EXACT_EN[s];
  for (const [re, fn] of ERROR_RULES_EN) {
    const m = s.match(re);
    if (m) return fn(m);
  }
  return s;
}
// 静态语法检查提示（/api/config/check 返回的 syntax.errors / warnings[].msg），仅英文模式翻译。
const CHECK_MSG_EXACT_EN = {
  '双引号未闭合': 'Unclosed double quote',
  '多余的右花括号 }': 'Unexpected closing brace }',
  'else 后面缺少 {': 'Missing { after else',
  '反引号 ` 未闭合': 'Unclosed backtick `',
  '花括号 { 未闭合': 'Unclosed brace {'
};
const CHECK_MSG_RULES_EN = [
  [/^顶层配置应以站点地址开头并以 \{ 结束：(.+)$/, m => `Top-level line must start with a site address and end with {: ${m[1]}`],
  [/^reverse_proxy 内出现未知子指令 (.+)（可能是插件指令）$/, m => `Unknown subdirective ${m[1]} inside reverse_proxy (possibly a plugin directive)`],
  [/^未知指令 (.+)（可能是插件指令或拼写错误）$/, m => `Unknown directive ${m[1]} (possibly a plugin directive or a typo)`]
];
function localizeCheckMsg(msg) {
  const s = String(msg == null ? '' : msg);
  if (lang !== 'en' || !s) return s;
  if (CHECK_MSG_EXACT_EN[s]) return CHECK_MSG_EXACT_EN[s];
  for (const [re, fn] of CHECK_MSG_RULES_EN) {
    const m = s.match(re);
    if (m) return fn(m);
  }
  return s;
}
// 后端自动生成的快照说明（note 字段）；用户自己填写的备注原样返回。
const SNAP_NOTE_EXACT_EN = {
  '手动快照': 'Manual snapshot',
  '回滚前自动快照': 'Auto snapshot before rollback',
  '高级模式写入配置': 'Advanced config saved',
  '切换全局指标选项': 'Global metrics option toggled',
  '导入 Caddyfile': 'Imported Caddyfile'
};
const SNAP_NOTE_RULES_EN = [
  [/^导入应用配置（(\d+) 个站点）$/, m => `Imported app config (${m[1]} sites)`],
  [/^新增站点 (.+)$/, m => `Site added: ${m[1]}`],
  [/^更新站点 (.+)$/, m => `Site updated: ${m[1]}`],
  [/^删除站点 (.+)$/, m => `Site deleted: ${m[1]}`],
  [/^重命名站点 (.+) → (.+)$/, m => `Site renamed: ${m[1]} → ${m[2]}`]
];
function localizeSnapNote(note) {
  const s = String(note == null ? '' : note);
  if (lang !== 'en' || !s) return s;
  if (SNAP_NOTE_EXACT_EN[s]) return SNAP_NOTE_EXACT_EN[s];
  for (const [re, fn] of SNAP_NOTE_RULES_EN) {
    const m = s.match(re);
    if (m) return fn(m);
  }
  return s;
}
// server-error-i18n:end
function fmtTime(s) {
  const d = new Date(s);
  if (isNaN(d.getTime())) return String(s ?? '—');
  const p = n => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`;
}
function fmtNum(n) { return Number(n || 0).toLocaleString(lang === 'en' ? 'en-US' : 'zh-CN'); }
function fmtBytes(n) {
  n = Number(n || 0);
  if (n < 1024) return n + ' B';
  const u = ['KB', 'MB', 'GB', 'TB'];
  let v = n, i = -1;
  do { v /= 1024; i++; } while (v >= 1024 && i < u.length - 1);
  return v.toFixed(1) + ' ' + u[i];
}
function fmtDur(ms) {
  if (ms === null || ms === undefined) return '—';
  if (ms >= 1000) return (ms / 1000).toFixed(2) + ' s';
  return Math.round(ms * 10) / 10 + ' ms';
}
function toast(msg, isErr) {
  const el = document.getElementById('toast'); el.textContent = msg; el.className = 'toast' + (isErr ? ' err' : ''); el.hidden = false;
  clearTimeout(toast._t); toast._t = setTimeout(() => { el.hidden = true; }, 4200);
}
function applyLang() {
  document.documentElement.lang = lang === 'en' ? 'en' : 'zh-CN';
  document.querySelectorAll('[data-i18n]').forEach(e => { e.textContent = t(e.dataset.i18n); });
  document.querySelectorAll('[data-i18n-placeholder]').forEach(e => { e.placeholder = t(e.dataset.i18nPlaceholder); });
  document.querySelectorAll('[data-i18n-title]').forEach(e => { e.title = t(e.dataset.i18nTitle); });
  document.querySelectorAll('[data-i18n-aria-label]').forEach(e => { e.setAttribute('aria-label', t(e.dataset.i18nAriaLabel)); });
  document.querySelectorAll('[data-i18n-html]').forEach(e => { const k = e.dataset.i18nHtml; e.innerHTML = lang === 'en' ? (EN_HTML[k] || ZH_HTML[k]) : (ZH_HTML[k] || e.innerHTML); });
  document.querySelectorAll('#langSeg button').forEach(b => b.classList.toggle('on', (lang === 'zh' && b.textContent === '中') || (lang === 'en' && b.textContent === 'EN')));
  document.getElementById('crumbRoot').textContent = t(PAGE_GROUPS[activePage] || '工作台');
  document.getElementById('crumbTitle').textContent = t(PAGE_NAMES[activePage] || activePage);
  syncThemeLabel();
  renderAuthMode(); renderPolicyHelp(); renderSites(); renderHealth(); renderOverviewStatus(); renderOverviewSites(); drawOverviewTrend();
  if (statsCache.overview) renderOverviewStats(statsCache.overview);
  if (statsCache.page) renderStatsPage(statsCache.page);
  if (certsData) renderCerts(); renderSnapshots(); renderAccessLogs(); if (advOptObj) renderOptionTier(); renderDict();
  if (state) renderSettings(state);
  if (status) renderStatus(status);
  loadLogs();
  if (activePage === 'advanced' && currentTier() === 'basic' && advBasicObj) previewBasicTier();
  document.querySelectorAll('#advTabs button').forEach(b => { if (b.dataset.tier === 'basic') b.textContent = t('① 基础表单'); else if (b.dataset.tier === 'options') b.textContent = t('② 高级选项 · 20 项'); else b.textContent = t('③ 手写源码'); });
  Object.keys(chipFields).forEach(id => { const f = chipFields[id]; if (!f) return; if (f.setLabel) f.setLabel(t(CHIP_FIELD_LABELS[id] || id)); if (f.rerender) f.rerender(); });
  if (document.getElementById('siteForm') && !document.getElementById('siteForm').hidden) syncTLSFields();
  // 动态 title / aria 文案随语言刷新
  if (status) { const sb = document.getElementById('statusBadge'); if (sb) sb.title = !status.running ? t('未运行') : (status.managed ? t('运行中 · 面板托管') : t('运行中 · 外部实例')); }
  renderAbout();
  renderImportDialogText();
  if (document.getElementById('advBasicBody') && !document.getElementById('advBasicBody').hidden) syncBasicTLS();
}
function setLang(l) { lang = l; try { localStorage.setItem('ecu_lang', l) } catch (e) { } applyLang(); }
function toggleDark() { document.body.classList.toggle('dark'); try { localStorage.setItem('ecu_dark', document.body.classList.contains('dark') ? '1' : '0') } catch (e) { } }
function syncThemeLabel() {
  const on = document.body.classList.contains('glass');
  const btn = document.getElementById('themeBtn');
  if (!btn) return;
  btn.dataset.i18n = on ? '液态玻璃' : '扁平';
  btn.textContent = t(btn.dataset.i18n);
  btn.title = t('切换外观风格');
  const dark = document.getElementById('darkBtn');
  if (dark) { dark.title = t('切换深浅色'); dark.setAttribute('aria-label', t('切换深浅色')); }
}
function toggleGlass() {
  const on = document.body.classList.toggle('glass');
  try { localStorage.setItem('ecu_glass', on ? '1' : '0') } catch (e) { }
  syncThemeLabel();
}
if (localStorage.getItem('ecu_dark') === '1') document.body.classList.add('dark');
if (localStorage.getItem('ecu_glass') === '0') document.body.classList.remove('glass');
// lang-init:start
// 首次打开（尚无语言偏好）按系统/浏览器语言决定界面语言：首选语言是中文 → 中文，其余 → 英文；
// 用户手动切换后 localStorage 中的偏好优先。
function resolveInitialLang(saved, navLangs) {
  if (saved === 'zh' || saved === 'en') return saved;
  const primary = String((navLangs && navLangs[0]) || '').toLowerCase();
  if (primary.indexOf('zh') === 0) return 'zh';
  if (primary) return 'en';
  return 'zh';
}
function browserLangs() {
  const list = [];
  try {
    if (navigator.languages && navigator.languages.length) {
      for (let i = 0; i < navigator.languages.length; i++) list.push(navigator.languages[i]);
    } else if (navigator.language) list.push(navigator.language);
  } catch (e) { }
  return list;
}
function initLangFromSystem() {
  let saved = '';
  try { saved = localStorage.getItem('ecu_lang') || ''; } catch (e) { }
  lang = resolveInitialLang(saved, browserLangs());
  document.documentElement.lang = lang === 'en' ? 'en' : 'zh-CN';
}
// lang-init:end
initLangFromSystem();
syncThemeLabel();

/* ================= API client ================= */
async function api(path, method = 'GET', body) {
  const opt = { method, headers: {} };
  if (body !== undefined) { opt.headers['Content-Type'] = 'application/json'; opt.body = JSON.stringify(body) }
  if (method !== 'GET') opt.headers['X-CSRF-Token'] = csrf;
  const r = await fetch(path, opt);
  let data = {};
  try { data = await r.json() } catch (e) { }
  if (!r.ok) throw new Error(data.error || ('HTTP ' + r.status));
  return data;
}

/* ================= Navigation ================= */
// 离开有未保存修改的页面（站点表单 / 高级配置）前先确认，避免误切页丢失编辑。
async function confirmDiscard(page) {
  if (!dirtyPages[page]) return true;
  const ok = await confirmDialog({
    title: t('未保存的更改'),
    lines: [t('当前页面有未保存的更改，离开后这些修改将丢失。确定继续？')],
    okText: t('放弃修改'),
    danger: true
  });
  if (ok) dirtyPages[page] = false;
  return ok;
}
async function go(p) {
  if (!document.getElementById('page-' + p)) p = 'overview';
  if (p === activePage) return true;
  if (p !== activePage) {
    const leave = activePage;
    if ((leave === 'sites' && dirtyPages.sites) || (leave === 'advanced' && dirtyPages.advanced)) {
      const ok = await confirmDiscard(leave);
      if (!ok) return false;
    }
  }
  activePage = p;
  // 同步到地址栏 hash：刷新后保持当前页，浏览器后退/前进可切页
  const h = '#/' + p;
  if (location.hash !== h) { pendingHash = h; location.hash = h; }
  document.querySelectorAll('.page').forEach(e => e.classList.toggle('active', e.id === 'page-' + p));
  document.querySelectorAll('.nav-item').forEach(e => e.classList.toggle('active', e.dataset.page === p));
  document.getElementById('crumbRoot').textContent = t(PAGE_GROUPS[p] || '工作台');
  document.getElementById('crumbTitle').textContent = t(PAGE_NAMES[p] || p);
  if (p === 'overview') { refreshStatus(); refreshSites(); refreshHealth(); refreshOverviewStats(); loadLogs(); }
  if (p === 'sites') refreshSites();
  if (p === 'stats') refreshStatsPage();
  if (p === 'logs') { refreshAccessLogs(); loadLogs(); }
  if (p === 'certs') loadCerts();
  if (p === 'advanced') initAdvanced();
  if (p === 'snapshots') loadSnapshots();
  if (p === 'settings') loadSettingsPage();
  if (p === 'about') { renderAbout(); refreshStatus(); }
  return true;
}
document.querySelectorAll('.nav-item').forEach(b => b.addEventListener('click', () => go(b.dataset.page)));
window.addEventListener('hashchange', async () => {
  const p = (location.hash || '').replace(/^#\/?/, '');
  if (p === pendingHash) { pendingHash = ''; return; }
  if (!p || p === activePage || !document.getElementById('page-' + p)) return;
  const ok = await go(p);
  if (!ok) { pendingHash = '#/' + activePage; location.hash = '#/' + activePage; }
});
// 启动时按 hash 恢复页面（如刷新 #/sites 仍停留在站点页）
function restorePageFromHash() {
  const p = (location.hash || '').replace(/^#\/?/, '');
  if (!p || p === activePage) return;
  const sec = document.getElementById('page-' + p);
  if (!sec) return;
  activePage = p;
  document.querySelectorAll('.page').forEach(e => e.classList.toggle('active', e === sec));
  document.querySelectorAll('.nav-item').forEach(e => e.classList.toggle('active', e.dataset.page === p));
  document.getElementById('crumbRoot').textContent = t(PAGE_GROUPS[p] || '工作台');
  document.getElementById('crumbTitle').textContent = t(PAGE_NAMES[p] || p);
}

/* ================= Login & session ================= */
let authRequired = false;
function showLogin() {
  document.getElementById('appShell').hidden = true;
  const mask = document.getElementById('loginMask'); mask.hidden = false;
  setTimeout(() => document.getElementById('pwdInput').focus(), 30);
}
function enterApp() {
  document.getElementById('loginMask').hidden = true;
  document.getElementById('appShell').hidden = false;
  refreshAll();
}
function renderAuthMode() {
  const txt = t(authRequired ? '已开启' : '已关闭（仅本机）');
  const a = document.getElementById('authModeText'); if (a) a.textContent = txt;
  const b = document.getElementById('authModeText2'); if (b) b.textContent = txt;
}
async function initAuth() {
  const st = await api('/api/auth/status');
  authRequired = !!st.auth_required;
  if (st.uiVersion) {
    document.getElementById('navVer').textContent = st.uiVersion;
    const av = document.getElementById('aboutVer'); if (av) av.textContent = st.uiVersion;
    const au = document.getElementById('aboutUiVer'); if (au) au.textContent = st.uiVersion;
    const lv = document.getElementById('loginVer'); if (lv) lv.textContent = st.uiVersion;
    document.title = 'EasyCaddyUI · ' + st.uiVersion;
  }
  bundledCaddy = !!st.bundled;
  aboutCaddyVer = st.bundledCaddyVersion || '';
  renderAbout();
  document.getElementById('boot').hidden = true;
  document.getElementById('quitBtn').hidden = false;
  document.getElementById('logoutBtn').hidden = !authRequired;
  if (authRequired && !st.authenticated) { showLogin() }
  else { csrf = st.csrf || ''; enterApp() }
  applyLang();
  renderAuthMode();
}
async function doLogin() {
  const pwd = document.getElementById('pwdInput').value;
  const err = document.getElementById('loginErr'); err.textContent = '';
  if (pwd.length < 6) { err.textContent = t('请使用至少 6 位管理员密码'); return }
  try {
    const r = await api('/api/login', 'POST', { password: pwd });
    csrf = r.csrf || ''; document.getElementById('pwdInput').value = '';
    document.getElementById('loginErr').textContent = '';
    document.getElementById('boot').hidden = true;
    enterApp(); renderAuthMode();
  } catch (e) { err.textContent = t(fmtErr(e)); }
}
document.getElementById('loginBtn').addEventListener('click', doLogin);
document.getElementById('pwdInput').addEventListener('keydown', e => { if (e.key === 'Enter') doLogin() });
async function logout() {
  try { await api('/api/logout', 'POST', {}) } catch (e) { }
  csrf = ''; showLogin();
}
async function quitApp() {
  const keep = !!(settings && settings.keep_running_on_exit);
  const ok = await confirmDialog({
    title: t('退出程序'),
    lines: [keep ? t('确认退出 EasyCaddyUI？（Caddy 将继续运行）') : t('确认退出 EasyCaddyUI？将同时停止由面板启动的 Caddy。')],
    okText: t('退出程序'),
    danger: true
  });
  if (!ok) return;
  try { await api('/api/app/quit', 'POST', {}) } catch (e) { }
  toast(t('已退出，可关闭此窗口'));
  setTimeout(() => { try { window.close() } catch (e) { } }, 350);
}

/* ================= Status & Caddy control ================= */
function renderRuntimeState() {
  const s = status;
  const on = !!s?.running;
  const managed = !!s?.managed;
  const ready = !!s?.admin_ready;
  const runEl = document.getElementById('stRunState');
  if (runEl) {
    runEl.textContent = !on ? t('未运行') : (managed ? t('运行中 · 面板托管') : t('运行中 · 外部实例'));
    runEl.className = 'conn ' + (on ? 'ok' : '');
  }
  const adEl = document.getElementById('stAdminState');
  if (adEl) {
    adEl.textContent = ready ? t('已连接') : t('未连接');
    adEl.className = 'conn ' + (ready ? 'ok' : '');
  }
}
function setSidebarState(on) {
  const wrap = document.getElementById('binStateWrap');
  const txt = document.getElementById('binState');
  if (txt) {
    txt.dataset.i18n = on ? '运行中' : '未运行';
    txt.textContent = t(txt.dataset.i18n);
  }
  if (wrap) wrap.className = 'bin-state ' + (on ? 'on' : 'off');
}
function renderStatus(s) {
  status = s;
  const on = !!s.running;
  document.getElementById('statusBadge').className = 'status ' + (on ? 'on' : 'off');
  document.getElementById('statusBadge').title = !on ? t('未运行') : (s.managed ? t('运行中 · 面板托管') : t('运行中 · 外部实例'));
  const st = document.getElementById('statusText'); st.dataset.i18n = on ? '运行中' : '未运行'; st.textContent = t(st.dataset.i18n);
  const btn = document.getElementById('toggleBtn'); btn.dataset.i18n = on ? '停止' : '启动'; btn.textContent = t(btn.dataset.i18n);
  document.getElementById('kpiStatus').textContent = t(on ? '运行中' : '未运行');
  const ver = s.version?.version || '';
  document.getElementById('kpiVer').textContent = ver || '—';
  document.getElementById('binVer').textContent = ver || '—';
  const bp = document.getElementById('binPath');
  bp.textContent = s.version?.binary_path || '—';
  bp.title = s.version?.binary_path || '';
  document.getElementById('binSha').textContent = s.version?.sha256 ? ('sha256 ' + s.version.sha256.slice(0, 12) + '…') : '—';
  setSidebarState(on);
  const cp = document.getElementById('caddyPathInput'); if (cp && document.activeElement !== cp) cp.value = s.version?.binary_path || '';
  const sv = document.getElementById('stBinVer'); if (sv) sv.textContent = ver || '—';
  const ss = document.getElementById('stBinSha'); if (ss) ss.textContent = s.version?.sha256 ? (s.version.sha256.slice(0, 16) + '…') : '—';
  const sa = document.getElementById('stBinAt'); if (sa) sa.textContent = s.version?.detected_at ? fmtTime(s.version.detected_at) : '—';
  renderRuntimeState();
  if (s.version?.version) aboutCaddyVer = s.version.version;
  renderAbout();
}

/* ================= About：默认极简，连点版本号 5 次展开完整许可信息 ================= */
function renderAbout() {
  const row = document.getElementById('aboutBundledRow'); if (row) row.hidden = !bundledCaddy;
  const cv = document.getElementById('aboutCaddyVer'); if (cv && aboutCaddyVer) cv.textContent = aboutCaddyVer;
  const v = document.getElementById('aboutUiVer'); if (v) v.title = t('当前版本') + ' ' + (v.textContent || '');
}
function aboutEggClick() {
  if (aboutUnlocked) return;
  const now = Date.now();
  if (now - aboutClickAt > 4000) aboutClicks = 0;
  aboutClickAt = now;
  aboutClicks++;
  if (aboutClicks === 3) toast(t('再点 2 次查看完整许可信息'));
  if (aboutClicks >= 5) {
    aboutUnlocked = true;
    const more = document.getElementById('aboutMore');
    if (more) {
      more.hidden = false;
      more.classList.remove('show');
      void more.offsetWidth;
      more.classList.add('show');
      more.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }
    toast(t('已展开许可与开源依赖'));
  }
}
function initAbout() {
  const v = document.getElementById('aboutUiVer');
  if (!v) return;
  v.addEventListener('click', aboutEggClick);
  v.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); aboutEggClick(); } });
}
async function refreshStatus() { try { renderStatus(await api('/api/status')) } catch (e) { } }
async function toggleCaddy() {
  try { renderStatus(await api(status?.running ? '/api/caddy/stop' : '/api/caddy/start', 'POST', {})); refreshAll() }
  catch (e) { toast(fmtErr(e), true) }
}
async function detectVersion() {
  try {
    const v = await api('/api/caddy/detect', 'POST', {});
    document.getElementById('binVer').textContent = v.version || '—';
    document.getElementById('binPath').textContent = v.binary_path || '—';
    document.getElementById('binSha').textContent = v.sha256 ? ('sha256 ' + v.sha256.slice(0, 12) + '…') : '—';
    const sv = document.getElementById('stBinVer'); if (sv) sv.textContent = v.version || '—';
    const ss = document.getElementById('stBinSha'); if (ss) ss.textContent = v.sha256 ? (v.sha256.slice(0, 16) + '…') : '—';
    const sa = document.getElementById('stBinAt'); if (sa) sa.textContent = v.detected_at ? fmtTime(v.detected_at) : '—';
    toast(v.version || 'Caddy not found', !v.version);
    refreshStatus();
  } catch (e) { toast(fmtErr(e), true) }
}
async function saveCaddyPath() {
  const p = document.getElementById('caddyPathInput').value.trim();
  try {
    const v = await api('/api/caddy/path', 'POST', { path: p });
    document.getElementById('binVer').textContent = v.version || '—';
    document.getElementById('binSha').textContent = v.sha256 ? ('sha256 ' + v.sha256.slice(0, 12) + '…') : '—';
    toast(t('检测版本') + ': ' + (v.version || '—'));
    refreshStatus();
  } catch (e) { toast(fmtErr(e), true) }
}

/* ================= 多值标签输入（IP / 上游） ================= */
// chip-validators:start
function isValidIPv4(s) {
  const parts = String(s || '').split('.');
  if (parts.length !== 4) return false;
  return parts.every(p => /^(0|[1-9]\d{0,2})$/.test(p) && Number(p) <= 255);
}
function isValidIPv6(raw) {
  let s = String(raw || '').toLowerCase();
  if (!s || s.length > 45 || !/^[0-9a-f:.]+$/.test(s) || s.includes(':::')) return false;
  if (s.includes('.')) {
    const idx = s.lastIndexOf(':');
    if (idx < 0 || !isValidIPv4(s.slice(idx + 1))) return false;
    s = s.slice(0, idx + 1) + '0:0';
  }
  const dbl = s.split('::');
  if (dbl.length > 2) return false;
  const groupsOf = part => part ? part.split(':') : [];
  const ok = groups => groups.every(g => /^[0-9a-f]{1,4}$/.test(g));
  if (dbl.length === 2) {
    const left = groupsOf(dbl[0]), right = groupsOf(dbl[1]);
    return ok(left) && ok(right) && left.length + right.length < 8;
  }
  const groups = groupsOf(s);
  return ok(groups) && groups.length === 8;
}
function isValidHostname(s) {
  const h = String(s || '');
  if (!h || h.length > 253) return false;
  return h.split('.').every(l => /^[A-Za-z0-9_]([A-Za-z0-9_-]{0,61}[A-Za-z0-9_])?$/.test(l));
}
function normalizeIPToken(raw) {
  let v = String(raw || '').trim();
  if (v.startsWith('[') && v.endsWith(']')) v = v.slice(1, -1);
  return v;
}
function validIPToken(raw) {
  const v = normalizeIPToken(raw);
  if (!v) return false;
  const slash = v.indexOf('/');
  let ip = v, prefix = '';
  if (slash >= 0) {
    if (v.indexOf('/', slash + 1) >= 0) return false;
    ip = v.slice(0, slash); prefix = v.slice(slash + 1);
    if (!/^(0|[1-9]\d{0,2})$/.test(prefix)) return false;
  }
  const isV6 = ip.includes(':');
  if (slash >= 0 && Number(prefix) > (isV6 ? 128 : 32)) return false;
  return isV6 ? isValidIPv6(ip) : isValidIPv4(ip);
}
function normalizeUpstreamToken(raw) {
  let v = String(raw || '').trim();
  return v.replace(/^https?:\/\//i, '').replace(/\/+$/, '');
}
function validUpstreamToken(raw) {
  const v = normalizeUpstreamToken(raw);
  if (!v || v.length > 255 || /\s/.test(v) || v.includes('..')) return false;
  if (!/^[A-Za-z0-9._:\[\]-]+$/.test(v) || v.includes('://')) return false;
  let host = v, port = '';
  if (v.startsWith('[')) {
    const m = v.match(/^\[([0-9A-Fa-f:.]+)\](?::(\d{1,5}))?$/);
    if (!m || !isValidIPv6(m[1])) return false;
    if (m[2] !== undefined) port = m[2];
  } else {
    const colons = (v.match(/:/g) || []).length;
    if (colons > 1) return false; // IPv6 必须写成 [addr] 或 [addr]:port，避免与端口歧义
    if (colons === 1) {
      const idx = v.indexOf(':');
      host = v.slice(0, idx); port = v.slice(idx + 1);
      if (!/^\d{1,5}$/.test(port)) return false;
    }
    if (/^[\d.]+$/.test(host)) {
      if (!isValidIPv4(host)) return false;
    } else if (!isValidHostname(host)) return false;
  }
  if (port !== '') {
    if (!/^(0|[1-9]\d{0,4})$/.test(port)) return false;
    const n = Number(port);
    if (n < 1 || n > 65535) return false;
  }
  return true;
}
// chip-validators:end
const CHIP_KINDS = {
  ip: { max: 32, normalize: normalizeIPToken, validate: validIPToken, placeholder: '输入 IP 或 CIDR，回车添加' },
  upstream: { max: 16, normalize: normalizeUpstreamToken, validate: validUpstreamToken, placeholder: '127.0.0.1:8080' }
};
const chipFields = {};
// chip-edit:start
// 就地编辑单个标签后的新列表：空内容删除该项；规范化后替换；与其他项重复时合并（保留首次出现）。
function applyChipEdit(values, idx, raw, normalize) {
  if (idx < 0 || idx >= values.length) return values.slice();
  const next = values.slice();
  const txt = String(raw == null ? '' : raw).trim();
  if (!txt) { next.splice(idx, 1); return next; }
  const norm = normalize(txt) || txt;
  const dup = next.some((v, i) => i !== idx && String(v).toLowerCase() === norm.toLowerCase());
  if (dup) { next.splice(idx, 1); return next; }
  next[idx] = norm;
  return next;
}
// chip-edit:end
function mountChipField(el, opts) {
  if (!el) return null;
  opts = opts || {};
  const kind = CHIP_KINDS[opts.kind || 'ip'] || CHIP_KINDS.ip;
  const max = opts.max || kind.max;
  const normalize = kind.normalize;
  const validate = kind.validate;
  const placeholder = opts.placeholder || kind.placeholder;
  let values = (opts.values || []).map(normalize).filter(Boolean);
  const dedupe = () => {
    const seen = new Set();
    values = values.filter(v => { const k = v.toLowerCase(); if (seen.has(k)) return false; seen.add(k); return true; });
  };
  dedupe();
  el.classList.add('chips-field');
  el.classList.toggle('compact', !!opts.compact);
  el.innerHTML = '';
  const box = document.createElement('div'); box.className = 'chips-box';
  const input = document.createElement('input');
  input.className = 'chip-entry'; input.type = 'text'; input.autocomplete = 'off'; input.spellcheck = false;
  if (opts.label) input.setAttribute('aria-label', opts.label);
  box.appendChild(input);
  const hint = document.createElement('div'); hint.className = 'chips-hint';
  el.appendChild(box); el.appendChild(hint);
  let error = '';
  let editing = -1; // 正在就地编辑的标签下标
  let editInput = null;
  let focusEdit = null;
  const emit = () => { if (opts.onChange) opts.onChange(values.slice()); };
  function finishEdit(commitEdit) {
    if (editing < 0) return;
    const idx = editing, raw = editInput ? editInput.value : '';
    editing = -1; editInput = null;
    if (!commitEdit) { render(); return; }
    const before = values.join('\u0000');
    values = applyChipEdit(values, idx, raw, normalize);
    error = '';
    render();
    if (values.join('\u0000') !== before) emit();
  }
  function startEdit(i) {
    if (editing === i) return;
    if (editing >= 0) finishEdit(true);
    editing = i; error = '';
    render();
  }
  function render() {
    box.querySelectorAll('.chip').forEach(n => n.remove());
    editInput = null; focusEdit = null;
    values.forEach((v, i) => {
      const chip = document.createElement('span');
      chip.className = 'chip' + (validate(v) ? '' : ' invalid') + (editing === i ? ' editing' : '');
      if (editing === i) {
        const ei = document.createElement('input');
        ei.className = 'chip-edit'; ei.type = 'text'; ei.value = v; ei.autocomplete = 'off'; ei.spellcheck = false;
        ei.setAttribute('aria-label', t('编辑') + ' ' + v);
        ei.addEventListener('keydown', e => {
          if (e.key === 'Enter') { e.preventDefault(); finishEdit(true); }
          else if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); finishEdit(false); }
        });
        ei.addEventListener('blur', () => finishEdit(true));
        chip.appendChild(ei); box.insertBefore(chip, input);
        editInput = ei; focusEdit = ei;
        return;
      }
      // 点击标签文字即可就地修改，无需删除后重输
      const txt = document.createElement('button');
      txt.type = 'button'; txt.className = 'chip-text'; txt.textContent = v;
      txt.title = t('点击编辑'); txt.setAttribute('aria-label', t('编辑') + ' ' + v);
      txt.addEventListener('click', e => { e.stopPropagation(); startEdit(i); });
      const x = document.createElement('button');
      x.type = 'button'; x.className = 'chip-x'; x.textContent = '×';
      x.title = t('移除'); x.setAttribute('aria-label', t('移除') + ' ' + v);
      x.addEventListener('click', e => { e.stopPropagation(); values.splice(i, 1); error = ''; render(); emit(); });
      chip.appendChild(txt); chip.appendChild(x); box.insertBefore(chip, input);
    });
    input.placeholder = t(values.length ? '继续添加…' : placeholder);
    const invalid = values.filter(v => !validate(v));
    let msg;
    if (error) msg = `<span class="err">${esc(error)}</span>`;
    else if (invalid.length) msg = `<span class="err">${esc(t('格式不正确：'))}${esc(invalid.join('、'))}</span>`;
    else msg = `<span>${esc(t('已添加 {n} 项，最多 {max} 项', { n: values.length, max }))}${values.length ? ' · ' + esc(t('点击标签可编辑')) : ''}</span>`;
    hint.innerHTML = msg;
    el.classList.toggle('invalid', invalid.length > 0 || !!error);
    if (focusEdit) { const f = focusEdit; focusEdit = null; setTimeout(() => { try { f.focus(); f.select(); } catch (e) { } }, 0); }
  }
  function addTokens(rawText) {
    const toks = String(rawText || '').split(/[\s,，;；]+/).map(normalize).filter(Boolean);
    if (!toks.length) return;
    const seen = new Set(values.map(v => v.toLowerCase()));
    error = '';
    let added = 0;
    for (const tk of toks) {
      const k = tk.toLowerCase();
      if (seen.has(k)) continue;
      if (values.length >= max) { error = t('最多只能添加 {max} 项', { max }); break; }
      seen.add(k); values.push(tk); added++;
    }
    if (added) emit();
  }
  function commit() {
    const raw = input.value;
    if (!raw.trim()) { render(); return; }
    addTokens(raw);
    input.value = '';
    render();
  }
  input.addEventListener('keydown', e => {
    if (e.key === 'Enter' || e.key === ',' || e.key === '，') { e.preventDefault(); commit(); }
    else if (e.key === 'Backspace' && !input.value && values.length) { values.pop(); error = ''; render(); emit(); }
    else if (e.key === 'Escape') { input.value = ''; error = ''; render(); }
  });
  input.addEventListener('paste', e => {
    const text = (e.clipboardData || window.clipboardData)?.getData('text') || '';
    if (/[\s,，;；]/.test(text.trim())) { e.preventDefault(); input.value = ''; addTokens(text); render(); }
  });
  input.addEventListener('blur', () => { if (input.value.trim()) commit(); });
  box.addEventListener('click', () => input.focus());
  const api = {
    get: () => values.slice(),
    invalid: () => values.filter(v => !validate(v)),
    commit,
    set(arr) { editing = -1; editInput = null; values = (arr || []).map(normalize).filter(Boolean); dedupe(); error = ''; input.value = ''; render(); },
    setLabel(lbl) { if (lbl) input.setAttribute('aria-label', lbl); },
    rerender: render,
    focus: () => input.focus()
  };
  render();
  return api;
}
function bindChipField(id, opts) {
  const el = document.getElementById(id); if (!el) return null;
  const comp = mountChipField(el, opts);
  chipFields[id] = comp;
  return comp;
}
function setChipValues(id, arr) { const c = chipFields[id]; if (c) c.set(arr || []); }
function getChipValues(id) { const c = chipFields[id]; return c ? c.get() : []; }
const CHIP_FIELD_LABELS = {
  fUpstreams: '上游地址', fIPAllow: 'IP 白名单', fIPDeny: 'IP 黑名单',
  abUpstreams: '上游地址', abIPAllow: 'IP 白名单', abIPDeny: 'IP 黑名单'
};
// 提交前先收尾未回车的输入；存在非法标签时提示并聚焦，阻止保存。
function checkChipFields(ids) {
  for (const id of ids) {
    const c = chipFields[id]; if (!c) continue;
    if (c.commit) c.commit();
    const bad = c.invalid();
    if (bad.length) {
      toast(t('{label}格式不正确：', { label: t(CHIP_FIELD_LABELS[id] || id) }) + bad.join('、'), true);
      c.focus();
      return false;
    }
  }
  return true;
}

/* ================= 站点地址规范化与字段级校验 ================= */
// site-input-helpers:start
function normalizeSiteDomainInput(raw) {
  let v = String(raw ?? '').trim();
  if (!v) return '';
  v = v.replace(/。/g, '.').replace(/：/g, ':').replace(/／/g, '/').replace(/[\t\r\n]+/g, '').trim();
  v = v.replace(/^https?:\/\//i, '').replace(/\/+$/, '');
  v = v.toLowerCase();
  if ((v.match(/:/g) || []).length > 1 && isValidIPv6(v)) return '[' + v + ']';
  return v;
}
// 返回空字符串表示合法，否则返回可经 t() 翻译的错误文案键。
function siteDomainError(raw) {
  const d = normalizeSiteDomainInput(raw);
  if (!d) return '请填写域名或 IP';
  if (d.length > 255) return '域名长度不能超过 255 个字符';
  if (/[\s"'`{}<>\\|^]/.test(d)) return '域名不能包含空格、引号或花括号等特殊字符';
  let host = d, port = '';
  if (d.startsWith('[')) {
    const m = d.match(/^\[([0-9A-Fa-f:.]+)\](?::(\d{1,5}))?$/);
    if (!m || !isValidIPv6(m[1])) return 'IPv6 地址格式不正确，应为 [地址] 或 [地址]:端口';
    if (m[2] !== undefined) port = m[2];
  } else {
    const colons = (d.match(/:/g) || []).length;
    if (colons > 1) return 'IPv6 地址请用方括号包裹，例如 [::1]:8080';
    if (colons === 1) {
      const i = d.indexOf(':'); host = d.slice(0, i); port = d.slice(i + 1);
      if (!/^\d{1,5}$/.test(port)) return '端口需为 1–65535 的数字';
    }
    if (/^[\d.]+$/.test(host) && host.includes('.')) {
      if (!isValidIPv4(host)) return 'IPv4 地址格式不正确（每段 0–255）';
    } else if (host.startsWith('*.')) {
      if (!isValidHostname(host.slice(2))) return '泛域名格式不正确，例如 *.example.com';
    } else if (!isValidHostname(host)) {
      return '域名格式不正确，例如 app.example.com 或 192.168.1.10';
    }
  }
  if (port !== '') {
    if (!/^(0|[1-9]\d{0,4})$/.test(port)) return '端口需为 1–65535 的数字';
    const n = Number(port);
    if (n < 1 || n > 65535) return '端口需为 1–65535 的数字';
  }
  return '';
}
// site-input-helpers:end
// 在输入框所在 .field 下常驻显示字段级错误，并同步 aria-invalid 与红框状态。
function setFieldError(el, msg) {
  if (!el) return;
  const field = el.closest('.field') || el.parentElement;
  if (!field) return;
  let err = field.querySelector(':scope > .field-err');
  if (!err) {
    err = document.createElement('div');
    err.className = 'field-err';
    err.setAttribute('role', 'alert');
    field.appendChild(err);
  }
  err.textContent = msg || '';
  err.hidden = !msg;
  el.classList.toggle('invalid', !!msg);
  if (msg) el.setAttribute('aria-invalid', 'true'); else el.removeAttribute('aria-invalid');
}
function clearFieldError(el) { setFieldError(el, ''); }
// 校验站点表单的域名输入框：规范化回填、内联报错并聚焦，返回是否通过。
function checkDomainField(id) {
  const el = document.getElementById(id);
  if (!el) return true;
  const norm = normalizeSiteDomainInput(el.value);
  if (norm !== el.value) el.value = norm;
  const msg = siteDomainError(norm);
  setFieldError(el, msg ? t(msg) : '');
  if (msg) { el.focus(); toast(t(msg), true); return false; }
  return true;
}
// 服务端返回站点地址错误时，把原因挂到对应域名输入框下。
function mapSiteErrorToField(id, msg) {
  if (/站点地址|域名/.test(String(msg || ''))) {
    const el = document.getElementById(id);
    if (el) { setFieldError(el, msg); el.focus(); return true; }
  }
  return false;
}

/* ================= HTTPS / TLS 常用设置 ================= */
let tlsModeTouched = false;
function siteDomainLooksLocal(domain) {
  let d = String(domain || '').trim().toLowerCase();
  if (!d) return false;
  if (d.startsWith('[')) return true; // 裸 [::1] / [::1]:8080
  const host = d.includes(':') ? d.slice(0, d.indexOf(':')) : d;
  if (host === 'localhost') return true;
  if (/^\d{1,3}(\.\d{1,3}){3}$/.test(host)) return true;
  return false;
}
function syncTLSFields() {
  const httpsEl = document.getElementById('fHTTPS'); if (!httpsEl) return;
  const on = httpsEl.checked;
  const modeEl = document.getElementById('fTLSMode');
  const mode = modeEl ? (modeEl.value || 'auto') : 'auto';
  const setDisabled = (id, v) => { const el = document.getElementById(id); if (el) el.disabled = v; };
  const show = (id, v) => { const el = document.getElementById(id); if (el) el.hidden = !v; };
  const opts = document.getElementById('fTLSOptions');
  if (opts) opts.classList.toggle('is-off', !on);
  setDisabled('fTLSMode', !on); setDisabled('fTLSMin', !on);
  setDisabled('fACMEEmail', !on || mode !== 'auto');
  setDisabled('fTLSCert', !on || mode !== 'custom'); setDisabled('fTLSKey', !on || mode !== 'custom');
  setDisabled('fHSTS', !on);
  const acme = document.getElementById('fACMEField'); if (acme) acme.hidden = !(on && mode === 'auto');
  show('fTLSCustom', on && mode === 'custom');
  show('fTLSInternalNote', on && mode === 'internal');
  const isLocal = siteDomainLooksLocal(document.getElementById('fDomain')?.value);
  show('fTLSIPWarn', on && mode === 'auto' && isLocal);
}
function onSiteDomainInput() {
  if (!tlsModeTouched) {
    const sel = document.getElementById('fTLSMode');
    const domain = document.getElementById('fDomain')?.value || '';
    if (sel) sel.value = siteDomainLooksLocal(domain) ? 'internal' : 'auto';
  }
  clearFieldError(document.getElementById('fDomain'));
  syncTLSFields();
  previewSite();
}
function syncBasicTLS() {
  const httpsEl = document.getElementById('abHTTPS'); if (!httpsEl) return;
  const on = httpsEl.checked;
  const modeEl = document.getElementById('abTLSMode');
  const mode = modeEl ? (modeEl.value || 'auto') : 'auto';
  const setDisabled = (id, v) => { const el = document.getElementById(id); if (el) el.disabled = v; };
  const show = (id, v) => { const el = document.getElementById(id); if (el) el.hidden = !v; };
  const opts = document.getElementById('abTLSOptions');
  if (opts) opts.classList.toggle('is-off', !on);
  setDisabled('abTLSMode', !on); setDisabled('abTLSMin', !on);
  setDisabled('abACMEEmail', !on || mode !== 'auto');
  setDisabled('abTLSCert', !on || mode !== 'custom'); setDisabled('abTLSKey', !on || mode !== 'custom');
  setDisabled('abHSTS', !on);
  const acme = document.getElementById('abACMEField'); if (acme) acme.hidden = !(on && mode === 'auto');
  show('abTLSCustom', on && mode === 'custom');
  const hint = document.getElementById('abTLSHint');
  if (hint) {
    let msg = '';
    if (!on) msg = t('已关闭 HTTPS，站点将以 HTTP 监听');
    else if (mode === 'internal') msg = t('内部自签：使用 Caddy 本地 CA，适合内网与 IP / localhost 测试。');
    else if (mode === 'auto' && siteDomainLooksLocal(document.getElementById('abDomain')?.value)) msg = t('当前地址是 IP / localhost，公网 ACME 通常无法签发证书；建议改用「内部自签（Caddy 本地 CA）」或自定义证书。');
    hint.textContent = msg;
    hint.hidden = !msg;
    hint.className = 'help' + (msg && on && mode === 'auto' ? ' tls-ip-warn' : '');
  }
}
['fIPAllow', 'fIPDeny'].forEach(id => bindChipField(id, { kind: 'ip', placeholder: id === 'fIPAllow' ? '192.168.3.0/24' : '203.0.113.10', label: t(id === 'fIPAllow' ? 'IP 白名单' : 'IP 黑名单'), onChange: () => { dirtyPages.sites = true; previewSite(); } }));
['abIPAllow', 'abIPDeny'].forEach(id => bindChipField(id, { kind: 'ip', compact: true, placeholder: id === 'abIPAllow' ? '192.168.3.0/24' : '203.0.113.10', label: t(id === 'abIPAllow' ? 'IP 白名单' : 'IP 黑名单'), onChange: () => { dirtyPages.advanced = true; previewBasicTier(); } }));
bindChipField('fUpstreams', { kind: 'upstream', placeholder: '127.0.0.1:8080', label: t('上游地址'), onChange: () => { dirtyPages.sites = true; previewSite(); } });
bindChipField('abUpstreams', { kind: 'upstream', placeholder: '127.0.0.1:8080', label: t('上游地址'), onChange: () => { dirtyPages.advanced = true; previewBasicTier(); } });

/* ================= Sites ================= */
function siteKind(s) {
  if (s.static_root) return 'static';
  if (s.redir_to && !(s.upstreams || []).length) return 'redirect';
  return 'proxy';
}
function siteKindText(s) {
  const k = siteKind(s);
  return k === 'static' ? t('静态站点') : k === 'redirect' ? t('重定向') : t('反向代理');
}
function advChips(s) {
  const chips = [];
  if (s.health_uri) chips.push('health');
  if (s.fail_duration || s.max_fails) chips.push('fail');
  if ((s.header_up || []).length || (s.header_down || []).length) chips.push('headers');
  if ((s.trusted_proxies || []).length) chips.push('trusted');
  if (s.lb_retries || s.lb_try_duration) chips.push('retry');
  if (s.sticky_cookie) chips.push('cookie');
  if (s.strip_prefix) chips.push('strip');
  if (s.rewrite_to || s.try_files) chips.push('rewrite');
  if (s.redir_to || (s.header || []).length) chips.push('redir');
  if (s.static_root) chips.push('static');
  if (s.basic_auth_user) chips.push('basic_auth');
  if (s.forward_auth_url) chips.push('forward_auth');
  if ((s.ip_allow || []).length || (s.ip_deny || []).length) chips.push('ip_acl');
  if (s.acme_dns) chips.push('dns');
  if (s.acme_email) chips.push('email');
  if (s.tls_resolvers) chips.push('resolvers');
  if ((s.tls_mode && s.tls_mode !== 'auto') || s.tls_min_version || s.hsts) chips.push('tls');
  if (s.metrics) chips.push('metrics');
  if (s.log_ip_mask) chips.push('mask');
  if (s.log_roll_at || s.log_keep_for || s.log_uncompressed) chips.push('roll');
  return chips;
}
function renderSites() {
  document.getElementById('navSites').textContent = sites.length;
  document.getElementById('kpiSites').textContent = sites.length;
  const body = document.getElementById('siteRows');
  if (!body) return;
  body.innerHTML = sites.length ? sites.map(s => {
    const kind = siteKind(s);
    let mid = (s.upstreams || []).join(' · ');
    if (kind === 'static') mid = s.static_root;
    if (kind === 'redirect') mid = s.redir_to;
    const chips = advChips(s);
    const advHtml = chips.length ? chips.slice(0, 3).map(c => `<span class="tag tag-gray mono">${esc(c)}</span>`).join(' ') + (chips.length > 3 ? ` <span class="tag">+${chips.length - 3}</span>` : '') : '<span class="note">—</span>';
    return `<tr>
      <td class="mono">${esc(s.domain)}<div class="help">${esc(siteKindText(s))}</div></td>
      <td class="mono">${esc(mid || '—')}</td>
      <td class="mono">${esc(s.sticky_cookie ? 'cookie:' + s.sticky_cookie : (s.lb_policy || 'default'))}</td>
      <td>${advHtml}</td>
      <td><span class="tag ${s.https ? 'tag-green' : ''}">${s.https ? 'HTTPS' : 'HTTP'}</span></td>
      <td style="text-align:right;white-space:nowrap"><button class="btn-link" data-act="edit-site" data-domain="${esc(s.domain)}">${t('编辑')}</button><button class="btn-link danger" data-act="delete-site" data-domain="${esc(s.domain)}">${t('删除')}</button></td></tr>`;
  }).join('') : `<tr><td colspan="6"><div class="empty-state"><b>${t('还没有站点')}</b><span>${t('点击右上角「新增站点」添加第一个反向代理或静态站点。')}</span></div></td></tr>`;
  populateSiteSelects();
  renderOverviewSites();
}
function lbSvg(inner) {
  return `<svg viewBox="0 0 340 128" role="img" aria-hidden="true" font-family="system-ui,sans-serif" font-size="10">
    <rect x="4" y="49" width="68" height="30" rx="6" fill="var(--primary-soft)" stroke="var(--line-strong)"/>
    <text x="38" y="68" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('客户端请求'))}</text>
    ${inner}
    <rect x="256" y="8" width="78" height="28" rx="6" fill="var(--surface)" stroke="var(--line-strong)"/>
    <rect x="256" y="50" width="78" height="28" rx="6" fill="var(--surface)" stroke="var(--line-strong)"/>
    <rect x="256" y="92" width="78" height="28" rx="6" fill="var(--surface)" stroke="var(--line-strong)"/>
    <text x="295" y="26" text-anchor="middle" fill="var(--text-2)" font-family="ui-monospace,Consolas,monospace">A :8080</text>
    <text x="295" y="68" text-anchor="middle" fill="var(--text-2)" font-family="ui-monospace,Consolas,monospace">B :8081</text>
    <text x="295" y="110" text-anchor="middle" fill="var(--text-2)" font-family="ui-monospace,Consolas,monospace">C :8082</text>
  </svg>`;
}
const LB_INFO = {
  '': {
    name: 'Caddy 默认', tag: '随机',
    desc: '不指定策略时，Caddy 会从可用上游里随机挑选一台。',
    scene: '适用：单台上游，或对分流均匀性要求不高的简单场景。',
    svg: () => lbSvg(`
      <path d="M72 62 C160 62 180 22 254 22" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <path d="M72 64 C160 64 180 64 254 64" fill="none" stroke="var(--primary)" stroke-width="1.8"/>
      <path d="M72 66 C160 66 180 106 254 106" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <text x="150" y="20" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('随机挑选'))}</text>
      <text x="150" y="120" text-anchor="middle" fill="var(--text-3)">1 : 1 : 1</text>`)
  },
  round_robin: {
    name: '轮询', tag: '最常用',
    desc: '请求按顺序依次发给 A → B → C → A，每台分到的数量几乎相同。',
    scene: '适用：多台性能相近、无登录会话的 API 或静态服务。',
    svg: () => lbSvg(`
      <path d="M72 62 C160 62 180 22 254 22" fill="none" stroke="var(--primary)" stroke-width="1.8"/>
      <path d="M72 64 C160 64 180 64 254 64" fill="none" stroke="var(--primary)" stroke-width="1.8"/>
      <path d="M72 66 C160 66 180 106 254 106" fill="none" stroke="var(--primary)" stroke-width="1.8"/>
      <text x="174" y="16" text-anchor="middle" fill="var(--text-2)">${esc(t('①→②→③ 依次循环'))}</text>
      <text x="174" y="122" text-anchor="middle" fill="var(--text-3)">1 : 1 : 1</text>`)
  },
  least_conn: {
    name: '最少连接', tag: '繁忙服务推荐',
    desc: '每次把新请求交给当前「正在处理的连接数最少」的那台，谁闲给谁。',
    scene: '适用：请求耗时差异大（如行情查询、批量选股），避免慢请求堆在一台。',
    svg: () => lbSvg(`
      <path d="M72 62 C160 62 180 22 254 22" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <path d="M72 64 C160 64 180 64 254 64" fill="none" stroke="var(--primary)" stroke-width="2.4"/>
      <path d="M72 66 C160 66 180 106 254 106" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <text x="150" y="22" text-anchor="middle" fill="var(--text-3)" font-size="9">${esc(t('当前连接数'))}</text>
      <text x="150" y="34" text-anchor="middle" fill="var(--text-3)" font-size="9">A 9 · B 2 · C 5</text>
      <text x="150" y="120" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('选最闲的 B'))}</text>`)
  },
  ip_hash: {
    name: '按客户端 IP 固定', tag: '会话保持',
    desc: '按客户端 IP 做哈希，同一个访客始终打到同一台上游，不走形。',
    scene: '适用：上游有本地缓存或本地 Session、且不方便共享的场景。',
    svg: () => lbSvg(`
      <path d="M72 62 C160 62 180 22 254 22" fill="none" stroke="var(--primary)" stroke-width="2.2"/>
      <path d="M72 64 C160 64 180 64 254 64" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <path d="M72 66 C160 66 180 106 254 106" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <text x="150" y="20" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('IP .8 → 固定 A'))}</text>
      <text x="150" y="120" text-anchor="middle" fill="var(--text-3)">${esc(t('同一 IP 不换机器'))}</text>`)
  },
  first: {
    name: '主备故障转移', tag: '容灾',
    desc: '平时全部流量给第一台 A；只有 A 连接失败时，才自动切到 B、C 顶上。',
    scene: '适用：一主一备、热备降级，或主库故障切只读副本。',
    svg: () => lbSvg(`
      <path d="M72 62 C160 62 180 22 254 22" fill="none" stroke="var(--primary)" stroke-width="2.4"/>
      <path d="M72 64 C160 64 180 64 254 64" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <path d="M72 66 C160 66 180 106 254 106" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>
      <text x="150" y="20" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('正常全走 A'))}</text>
      <text x="150" y="86" text-anchor="middle" fill="var(--text-3)">${esc(t('B / C 待命'))}</text>
      <text x="150" y="120" text-anchor="middle" fill="var(--text-3)">${esc(t('A 挂了才启用备机'))}</text>`)
  },
  weighted_round_robin: {
    name: '加权轮询', tag: '异构机器',
    desc: '按权重比例分配：权重高的机器分到更多请求，例如 3 : 2 : 1。',
    scene: '适用：三台机器配置不一样，给性能强的多分活。',
    svg: () => lbSvg(`
      <path d="M72 62 C160 62 180 22 254 22" fill="none" stroke="var(--primary)" stroke-width="3.2"/>
      <path d="M72 64 C160 64 180 64 254 64" fill="none" stroke="var(--primary)" stroke-width="2"/>
      <path d="M72 66 C160 66 180 106 254 106" fill="none" stroke="var(--primary)" stroke-width="1.1"/>
      <text x="176" y="16" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('权重 3'))}</text>
      <text x="176" y="58" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('权重 2'))}</text>
      <text x="176" y="100" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('权重 1'))}</text>
      <text x="150" y="124" text-anchor="middle" fill="var(--text-3)">${esc(t('按比例 3 : 2 : 1'))}</text>`)
  }
};
function lbCompactSvg(key) {
  const solid = (d, w) => `<path d="${d}" fill="none" stroke="var(--primary)" stroke-width="${w || 1.8}"/>`;
  const dash = d => `<path d="${d}" fill="none" stroke="var(--line-strong)" stroke-width="1" stroke-dasharray="3 3"/>`;
  const top = 'M54 42 C92 42 98 14 138 14', mid = 'M54 42 C92 42 98 43 138 43', bot = 'M54 42 C92 42 98 72 138 72';
  let paths;
  switch (key) {
    case 'round_robin': paths = solid(top) + solid(mid) + solid(bot); break;
    case 'least_conn': paths = dash(top) + solid(mid, 2.4) + dash(bot); break;
    case 'ip_hash': paths = solid(top, 2.2) + dash(mid) + dash(bot); break;
    case 'first': paths = solid(top, 2.4) + dash(mid) + dash(bot); break;
    case 'weighted_round_robin': paths = solid(top, 3.2) + solid(mid, 2) + solid(bot, 1.1); break;
    default: paths = dash(top) + solid(mid) + dash(bot);
  }
  const box = (y, label) => `<rect x="140" y="${y}" width="54" height="22" rx="6" fill="var(--surface)" stroke="var(--line-strong)"/><text x="167" y="${y + 15}" text-anchor="middle" fill="var(--text-2)" font-family="ui-monospace,Consolas,monospace">${label}</text>`;
  return `<svg viewBox="0 0 196 86" role="img" aria-hidden="true" font-family="system-ui,sans-serif" font-size="10">
    <rect x="2" y="30" width="52" height="24" rx="6" fill="var(--primary-soft)" stroke="var(--line-strong)"/>
    <text x="28" y="45.5" text-anchor="middle" fill="var(--primary)" font-weight="600">${esc(t('客户端'))}</text>
    ${paths}
    ${box(3, 'A')}${box(32, 'B')}${box(61, 'C')}
  </svg>`;
}
function renderPolicyHelp() {
  const sel = document.getElementById('fPolicy');
  const el = document.getElementById('policyHelp');
  if (!sel || !el) return;
  if (sel.value && !LB_INFO[sel.value]) {
    el.innerHTML = `<div class="lb-explain-head"><span>${esc(sel.value)}</span><span class="tag">${esc(t('外部配置'))}</span><span class="mono">${esc(sel.value)}</span></div>
      <p>${esc(t('该负载均衡策略来自高级配置或外部配置，表单会原样保留。'))}</p><p class="scene"></p><div class="lb-diagram"></div>`;
    return;
  }
  const key = (sel.value && LB_INFO[sel.value]) ? sel.value : '';
  const info = LB_INFO[key];
  el.innerHTML = `<div class="lb-explain-head"><span>${esc(t(info.name))}</span><span class="tag">${esc(t(info.tag))}</span><span class="mono">${esc(key || 'default')}</span></div>
    <p>${esc(t(info.desc))}</p><p class="scene">${esc(t(info.scene))}</p><div class="lb-diagram">${lbCompactSvg(key)}</div>`;
}
function parseIPList(v) { return String(v || '').trim().split(/[\s,]+/).filter(Boolean); }
const SITE_BASE_KEYS = ['domain', 'upstreams', 'lb_policy', 'https', 'compress', 'health_uri', 'health_interval',
  'ip_allow', 'ip_deny', 'tls_mode', 'tls_min_version', 'tls_cert_file', 'tls_key_file', 'hsts', 'acme_email'];
// 为负载均衡策略下拉框同步当前值：若站点来自外部配置、使用了表单未内置的策略
// （weighted_round_robin / header / query / cookie），临时补一个 option 以保留原值，
// 用户仍可主动选择 default 清空策略。
function syncPolicySelect(el, policy) {
  if (!el) return;
  el.querySelectorAll('option[data-temp-policy]').forEach(o => o.remove());
  policy = policy || '';
  if (policy && !Array.from(el.options).some(o => o.value === policy)) {
    const o = document.createElement('option');
    o.value = policy; o.textContent = policy; o.dataset.tempPolicy = '1';
    el.appendChild(o);
  }
  el.value = policy;
}
function formBaseSite() {
  const ups = getChipValues('fUpstreams');
  return {
    domain: normalizeSiteDomainInput(document.getElementById('fDomain').value), upstreams: ups,
    lb_policy: document.getElementById('fPolicy').value, health_uri: document.getElementById('fHealth').value.trim(),
    health_interval: document.getElementById('fHealthIntv').value.trim(),
    ip_allow: getChipValues('fIPAllow'), ip_deny: getChipValues('fIPDeny'),
    https: document.getElementById('fHTTPS').checked, compress: document.getElementById('fCompress').checked,
    hsts: document.getElementById('fHSTS').checked,
    tls_mode: document.getElementById('fTLSMode').value || 'auto',
    tls_min_version: document.getElementById('fTLSMin').value,
    acme_email: document.getElementById('fACMEEmail').value.trim(),
    tls_cert_file: document.getElementById('fTLSCert').value.trim(),
    tls_key_file: document.getElementById('fTLSKey').value.trim()
  };
}
function formSite() {
  const base = formBaseSite();
  const merged = Object.assign({}, clone(editingExtras || {}), base);
  // 用户把回读得到的 cookie 策略改回 default 时，同时清除粘性 Cookie，避免仍生成 lb_policy cookie
  if (editingSite && editingSite.lb_policy === 'cookie' && !base.lb_policy) delete merged.sticky_cookie;
  return merged;
}
function openSiteForm(site) {
  const f = document.getElementById('siteForm');
  dirtyPages.sites = false;
  clearFieldError(document.getElementById('fDomain'));
  if (site) {
    editingSite = site;
    editingExtras = clone(site);
    SITE_BASE_KEYS.forEach(k => delete editingExtras[k]);
    document.getElementById('siteFormTitle').textContent = t('编辑') + ' · ' + site.domain;
    document.getElementById('fDomain').value = site.domain || '';
    setChipValues('fUpstreams', site.upstreams || []);
    syncPolicySelect(document.getElementById('fPolicy'), site.lb_policy || '');
    document.getElementById('fHealth').value = site.health_uri || '';
    document.getElementById('fHealthIntv').value = site.health_interval || '';
    setChipValues('fIPAllow', site.ip_allow || []);
    setChipValues('fIPDeny', site.ip_deny || []);
    document.getElementById('fHTTPS').checked = site.https !== false;
    document.getElementById('fCompress').checked = !!site.compress;
    document.getElementById('fHSTS').checked = !!site.hsts;
    document.getElementById('fTLSMode').value = site.tls_mode || 'auto';
    document.getElementById('fTLSMin').value = site.tls_min_version || '';
    document.getElementById('fACMEEmail').value = site.acme_email || '';
    document.getElementById('fTLSCert').value = site.tls_cert_file || '';
    document.getElementById('fTLSKey').value = site.tls_key_file || '';
    tlsModeTouched = true;
  } else {
    editingSite = null; editingExtras = {};
    document.getElementById('siteFormTitle').textContent = t('新增站点');
    ['fDomain', 'fPolicy', 'fHealth', 'fHealthIntv', 'fACMEEmail', 'fTLSCert', 'fTLSKey'].forEach(id => { const el = document.getElementById(id); if (el) el.value = ''; });
    setChipValues('fUpstreams', []); setChipValues('fIPAllow', []); setChipValues('fIPDeny', []);
    document.getElementById('fHTTPS').checked = true;
    document.getElementById('fCompress').checked = true;
    document.getElementById('fHSTS').checked = false;
    document.getElementById('fTLSMode').value = 'auto';
    document.getElementById('fTLSMin').value = '';
    tlsModeTouched = false;
  }
  if (!site) syncPolicySelect(document.getElementById('fPolicy'), '');
  f.hidden = false;
  syncTLSFields();
  renderPolicyHelp();
  previewSite();
  f.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
}
function closeSiteForm() {
  document.getElementById('siteForm').hidden = true;
  editingSite = null; editingExtras = {};
  dirtyPages.sites = false;
  clearFieldError(document.getElementById('fDomain'));
}
document.getElementById('fDomain').addEventListener('input', onSiteDomainInput);
// 失焦时把误粘贴的 https:// 前缀、末尾斜杠、全角符号与大写域名规范化回填
['fDomain', 'abDomain'].forEach(id => {
  const el = document.getElementById(id); if (!el) return;
  el.addEventListener('blur', () => {
    if (!el.value.trim()) return;
    const norm = normalizeSiteDomainInput(el.value);
    if (norm !== el.value) { el.value = norm; el.dispatchEvent(new Event('input', { bubbles: true })); }
  });
  el.addEventListener('input', () => clearFieldError(el));
});
['fHealth', 'fHealthIntv', 'fACMEEmail', 'fTLSCert', 'fTLSKey'].forEach(id => {
  const el = document.getElementById(id); if (el) el.addEventListener('input', previewSite);
});
document.getElementById('fPolicy').addEventListener('input', () => { renderPolicyHelp(); previewSite(); });
['fHTTPS', 'fCompress', 'fHSTS', 'fTLSMin', 'fTLSMode'].forEach(id => {
  const el = document.getElementById(id); if (!el) return;
  const ev = el.tagName === 'SELECT' || el.type === 'checkbox' ? 'change' : 'input';
  el.addEventListener(ev, () => { if (id === 'fTLSMode') tlsModeTouched = true; syncTLSFields(); previewSite(); });
});
function setPreviewText(el, text) {
  if (!el) return;
  el.textContent = text || '';
  el.classList.toggle('is-empty', !text);
}
function previewSite() {
  clearTimeout(previewTimer);
  previewTimer = setTimeout(async () => {
    const pre = document.getElementById('sitePreview'); const st = document.getElementById('sitePreviewStatus');
    const s = formSite();
    if (!s.domain && !(s.upstreams || []).length) { setPreviewText(pre, t('输入域名或 IP 后显示配置预览')); st.textContent = ''; st.style.color = ''; return; }
    try {
      const r = await api('/api/sites/preview', 'POST', s);
      if (!r.ok) { setPreviewText(pre, localizeError(r.error || '')); st.textContent = ''; st.style.color = 'var(--red)'; return; }
      st.style.color = '';
      pre.classList.remove('is-empty');
      if (r.adapt_ok) { pre.textContent = r.caddyfile; st.textContent = t('预检通过') + ' ✓'; }
      else if (r.adapt_ok === false) { pre.textContent = r.caddyfile; st.textContent = t('预检失败') + ': ' + localizeError(r.adapt_error || ''); st.style.color = 'var(--red)'; }
      else { pre.textContent = r.caddyfile; st.textContent = t('Caddy 未运行，无法 /adapt 预检'); }
    } catch (e) { st.textContent = fmtErr(e); st.style.color = 'var(--red)'; }
  }, 260);
}
async function refreshSites() { try { sites = await api('/api/sites'); renderSites() } catch (e) { } }
function editSite(domain) {
  const d = String(domain || '').trim();
  const s = sites.find(x => x.domain.toLowerCase() === d.toLowerCase());
  if (!s) return;
  go('sites');
  openSiteForm(s);
}
async function saveSite() {
  if (!checkChipFields(['fUpstreams', 'fIPAllow', 'fIPDeny'])) return;
  if (!checkDomainField('fDomain')) return;
  const s = formSite();
  if (editingSite && editingSite.domain && editingSite.domain.toLowerCase() !== s.domain.toLowerCase()) {
    s.original_domain = editingSite.domain;
  }
  return withBusy(document.getElementById('saveSiteBtn'), async () => {
    try {
      const r = await api('/api/sites', 'POST', s);
      sites = r.sites || sites;
      closeSiteForm(); renderSites(); refreshStatus(); refreshHealth(); refreshOverviewStats();
      toast(t('保存并生效') + ' ✓');
    } catch (e) {
      const msg = fmtErr(e);
      if (!mapSiteErrorToField('fDomain', msg)) toast(msg, true);
    }
  });
}
async function deleteSite(domain) {
  const d = String(domain || '').trim();
  if (!d) return;
  const ok = await confirmDialog({
    title: t('删除站点'),
    lines: [
      { label: t('域名'), value: d },
      t('将从 Caddy 配置中移除该站点并立即热加载生效；写配置前会自动保存快照，可在「配置快照」回滚。')
    ],
    okText: t('删除站点'),
    danger: true
  });
  if (!ok) return;
  try {
    const r = await api('/api/sites/' + encodeURIComponent(d), 'DELETE');
    sites = r.sites || sites; renderSites(); refreshStatus(); refreshHealth(); refreshOverviewStats();
    toast(t('已删除') + ' ✓');
  } catch (e) { toast(fmtErr(e), true) }
}

/* ================= Charts ================= */
// niceStep / niceMax：让 Y 轴 4 等分刻度落在 1/2/5×10^n 的整数步长上，避免 20/13/7/0 这类怪刻度
function niceStep(v) { if (v <= 1) return 1; const p = Math.pow(10, Math.floor(Math.log10(v))); const n = v / p; const m = n <= 1 ? 1 : n <= 2 ? 2 : n <= 5 ? 5 : 10; return m * p; }
function niceMax(v) { const step = niceStep(Math.ceil(Math.max(1, v) / 4)); return step * 4; }
function trendSVG(buckets, opts) {
  opts = opts || {};
  const W = 720, H = opts.dual ? 210 : 170, L = 44, R = opts.dual ? 46 : 12, T = 14, B = 26;
  const n = buckets.length; if (!n) return `<div class="chart-empty">${t('暂无数据')}</div>`;
  const maxReq = niceMax(Math.max(1, ...buckets.map(b => b.requests)));
  const maxP95 = opts.dual ? Math.max(1, ...buckets.map(b => b.p95_ms || 0)) : 1;
  const iw = W - L - R, ih = H - T - B, step = iw / n, bw = Math.max(2, Math.min(22, step * 0.62));
  let s = `<svg viewBox="0 0 ${W} ${H}" role="img">`;
  for (let i = 0; i <= 4; i++) {
    const y = T + ih * i / 4;
    s += `<line class="c-grid" x1="${L}" y1="${y.toFixed(1)}" x2="${W - R}" y2="${y.toFixed(1)}"/>`;
    s += `<text class="c-axis" x="${L - 6}" y="${(y + 3).toFixed(1)}" text-anchor="end">${fmtNum(Math.round(maxReq * (1 - i / 4)))}</text>`;
    if (opts.dual) s += `<text class="c-axis" x="${W - R + 6}" y="${(y + 3).toFixed(1)}">${Math.round(maxP95 * (1 - i / 4))}ms</text>`;
  }
  const labelEvery = Math.max(1, Math.ceil(n / 8));
  buckets.forEach((b, i) => {
    const x = L + step * i + (step - bw) / 2;
    const h = Math.max(0, b.requests / maxReq * ih);
    const y = T + ih - h;
    const errH = b.errors ? Math.max(1, b.errors / maxReq * ih) : 0;
    s += `<g><title>${esc(b.label)} · ${fmtNum(b.requests)} ${t('请求数')} · P95 ${fmtDur(b.p95_ms)}${b.errors ? ' · 5xx ' + b.errors : ''}</title>`;
    s += `<rect class="c-bar" x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${bw.toFixed(1)}" height="${h.toFixed(1)}" rx="2"/>`;
    if (errH > 0) s += `<rect class="c-bar-err" x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${bw.toFixed(1)}" height="${Math.min(h, errH).toFixed(1)}" rx="2"/>`;
    s += `</g>`;
    if (i % labelEvery === 0 || i === n - 1) s += `<text class="c-axis" x="${(L + step * i + step / 2).toFixed(1)}" y="${H - 8}" text-anchor="middle">${esc(b.label)}</text>`;
  });
  if (opts.dual) {
    const pts = buckets.map((b, i) => `${(L + step * i + step / 2).toFixed(1)},${(T + ih - (b.p95_ms || 0) / maxP95 * ih).toFixed(1)}`);
    s += `<polyline class="c-line" points="${pts.join(' ')}"/>`;
    buckets.forEach((b, i) => { s += `<circle class="c-dot" cx="${(L + step * i + step / 2).toFixed(1)}" cy="${(T + ih - (b.p95_ms || 0) / maxP95 * ih).toFixed(1)}" r="2.2"><title>${esc(b.label)} · P95 ${fmtDur(b.p95_ms)}</title></circle>`; });
  }
  s += `</svg>`;
  s += `<div class="chart-legend"><span><i style="background:var(--primary)"></i>${t('请求数')}</span>${opts.dual ? `<span><i style="background:var(--amber)"></i>P95</span>` : ''}<span><i style="background:var(--red)"></i>5xx</span></div>`;
  return s;
}
function classColors() { return { '2xx': 'var(--green)', '3xx': 'var(--primary)', '4xx': 'var(--amber)', '5xx': 'var(--red)' }; }
function statusBlockHTML(data) {
  const total = data.total || 0;
  if (!total) return `<div class="chart-empty">${t('暂无数据')}</div>`;
  const cols = classColors();
  let acc = 0; const stops = [];
  data.classes.forEach(c => { const from = acc / total * 100; acc += c.count; const to = acc / total * 100; if (c.count > 0) stops.push(`${cols[c.class] || 'var(--line)'} ${from.toFixed(2)}% ${to.toFixed(2)}%`); });
  const bg = stops.length ? `conic-gradient(${stops.join(',')})` : 'conic-gradient(var(--line) 0 100%)';
  let h = `<div class="donut-wrap"><div class="donut" style="background:${bg}"><div class="donut-center"><b>${data.status_2xx_share}%</b><span>2xx</span></div></div><div class="class-list">`;
  data.classes.forEach(c => {
    h += `<div class="class-row"><i style="background:${cols[c.class] || 'var(--line)'}"></i><span class="mono">${c.class}</span><span class="mono">${fmtNum(c.count)}</span><span class="pct">${c.share}%</span></div>`;
  });
  h += `</div></div>`;
  if (data.status_codes && data.status_codes.length) {
    h += `<div class="code-row">` + data.status_codes.map(c => `<span class="code-chip ${c.code >= 500 ? 'bad' : ''}">${c.code} × ${fmtNum(c.count)}</span>`).join('') + `</div>`;
  }
  return h;
}

/* ================= Stats ================= */
async function loadStats(range) {
  const data = await api('/api/stats?range=' + encodeURIComponent(range));
  statsCache[range] = data;
  return data;
}
async function refreshOverviewStats() {
  try {
    const data = await loadStats(overviewRange);
    statsCache.overview = data;
    renderOverviewStats(data);
  } catch (e) { }
}
function renderOverviewStats(d) {
  document.getElementById('kpiReq').textContent = fmtNum(d.total);
  document.getElementById('kpiReqSub').textContent = `${fmtNum(d.error_count)} 5xx · ${fmtBytes(d.total_bytes)}`;
  document.getElementById('kpiP95').textContent = d.total ? fmtDur(d.p95_ms) : '—';
  document.getElementById('kpiP95Sub').textContent = d.total ? `${t('平均延迟')} ${fmtDur(d.avg_ms)}` : '—';
  document.getElementById('kpi2xx').textContent = d.total ? d.status_2xx_share + '%' : '—';
  document.getElementById('kpi2xxSub').textContent = d.total ? `4xx ${d.status_4xx} · 5xx ${d.status_5xx}` : '—';
  drawOverviewTrend();
  renderOverviewStatus();
}
function drawOverviewTrend() {
  const d = statsCache[overviewRange];
  const el = document.getElementById('overviewTrend');
  el.innerHTML = d ? trendSVG(d.buckets, {}) : `<div class="chart-empty">${t('暂无数据')}</div>`;
}
function renderOverviewStatus() {
  const el = document.getElementById('overviewStatus'); if (!el) return;
  const d = statsCache[overviewRange];
  el.innerHTML = d ? statusBlockHTML(d) : `<div class="chart-empty">${t('暂无数据')}</div>`;
}
function renderOverviewSites() {
  const body = document.getElementById('overviewSites'); if (!body) return;
  const d = statsCache[overviewRange];
  const byHost = {}; (d?.sites || []).forEach(x => { byHost[x.host.toLowerCase()] = x; });
  body.innerHTML = sites.length ? sites.map(s => {
    const st = byHost[s.domain.toLowerCase()];
    const ok = !s.https || certFoundFor(s.domain);
    return `<tr><td class="mono">${esc(s.domain)}</td><td class="mono">${esc(siteKind(s) === 'static' ? s.static_root : siteKind(s) === 'redirect' ? s.redir_to : (s.upstreams || []).join(' · '))}</td><td><span class="tag ${s.https ? 'tag-green' : ''}">${s.https ? 'HTTPS' : 'HTTP'}</span></td><td class="num mono">${st ? fmtNum(st.requests) : '0'}</td><td><span class="tag ${st && st.requests > 0 ? 'tag-green' : 'tag-gray'}">${st && st.requests > 0 ? t('运行中') : t('暂无数据')}</span></td></tr>`;
  }).join('') : `<tr><td colspan="5"><div class="empty-state compact"><span>${t('还没有站点')}</span></div></td></tr>`;
}
function certFoundFor(domain) { return !!(certsData && (certsData.items || []).some(c => certDomainMatch(c, domain))); }
function certDomainMatch(c, domain) {
  domain = String(domain || '').toLowerCase().trim();
  domain = domain.replace(/^\[([^\]]+)\](?::\d+)?$/, '$1').replace(/^([^:\[\]]+):\d+$/, '$1');
  return (c.domains || []).some(dn => {
    const d = String(dn).toLowerCase();
    if (d === domain) return true;
    if (d.startsWith('*.')) { const suf = d.slice(1); return domain.endsWith(suf) && domain.split('.').length === suf.split('.').length; }
    return false;
  });
}
async function refreshStatsPage() {
  try {
    const data = await loadStats(statsRange);
    statsCache.page = data; renderStatsPage(data);
  } catch (e) { toast(fmtErr(e), true) }
}
function renderStatsPage(d) {
  if (!d) return;
  document.getElementById('statsUpdated').textContent = fmtTime(d.updated_at);
  document.getElementById('statsSummary').innerHTML = [
    ['总请求数', fmtNum(d.total)], ['2xx 占比', d.total ? d.status_2xx_share + '%' : '—'], ['P95 延迟', d.total ? fmtDur(d.p95_ms) : '—'], ['平均延迟', d.total ? fmtDur(d.avg_ms) : '—'], ['5xx 错误率', d.total ? d.error_rate + '%' : '—'], ['日志文件', `${d.log_files} · ${fmtBytes(d.log_bytes)}`]
  ].map(([k, v]) => `<div class="stat-chip"><span>${t(k)}</span><b class="mono">${esc(v)}</b></div>`).join('');
  document.getElementById('statsTrend').innerHTML = trendSVG(d.buckets || [], { dual: true });
  document.getElementById('statsStatus').innerHTML = statusBlockHTML(d);
  document.getElementById('topPaths').innerHTML = (d.top_paths || []).length ? d.top_paths.map(p => `<tr><td class="mono">${esc(p.path)}</td><td class="num mono">${fmtNum(p.requests)}</td><td class="num mono" style="${p.errors ? 'color:var(--red)' : ''}">${p.errors || 0}</td><td class="num mono">${fmtDur(p.p95_ms)}</td></tr>`).join('') : `<tr><td colspan="4" style="color:var(--text-3)">${t('暂无数据')}</td></tr>`;
  document.getElementById('statsSites').innerHTML = (d.sites || []).length ? d.sites.map(s => `<tr><td class="mono">${esc(s.host)}</td><td class="num mono">${fmtNum(s.requests)}</td><td class="num"><div style="display:flex;align-items:center;gap:6px;justify-content:flex-end"><div class="pbar" style="width:56px"><i style="width:${Math.min(100, s.share)}%"></i></div><span class="mono">${s.share}%</span></div></td><td class="num mono">${fmtDur(s.p95_ms)}</td><td class="num mono" style="${s.errors ? 'color:var(--red)' : ''}">${s.errors || 0}</td></tr>`).join('') : `<tr><td colspan="5" style="color:var(--text-3)">${t('暂无数据')}</td></tr>`;
}
document.querySelectorAll('#overviewRange button').forEach(b => b.addEventListener('click', () => {
  overviewRange = b.dataset.range;
  document.querySelectorAll('#overviewRange button').forEach(x => x.classList.toggle('on', x === b));
  refreshOverviewStats();
}));
document.querySelectorAll('#statsRange button').forEach(b => b.addEventListener('click', () => {
  statsRange = b.dataset.range;
  document.querySelectorAll('#statsRange button').forEach(x => x.classList.toggle('on', x === b));
  refreshStatsPage();
}));

/* ================= Health ================= */
async function refreshHealth() { try { renderHealth(await api('/api/health')) } catch (e) { renderHealth([]) } }
function renderHealth(list) {
  if (!Array.isArray(list)) list = [];
  const body = document.getElementById('healthRows'); if (!body) return;
  body.innerHTML = list.length ? list.map(x => `<tr><td class="mono">${esc(x.upstream)}</td><td><span class="tag ${x.healthy ? 'tag-green' : 'tag-red'}">${t(x.healthy ? '健康' : '已摘除')}</span></td></tr>`).join('')
    : `<tr><td colspan="2" style="color:var(--text-3)">${t('暂无数据')}</td></tr>`;
}

/* ================= Logs ================= */
document.querySelectorAll('#logTabs button').forEach(b => b.addEventListener('click', () => {
  logTab = b.dataset.logtab;
  document.querySelectorAll('#logTabs button').forEach(x => x.classList.toggle('on', x === b));
  document.getElementById('logAccessPane').hidden = logTab !== 'access';
  document.getElementById('logAuditPane').hidden = logTab !== 'audit';
  if (logTab === 'access') refreshAccessLogs(); else loadLogs();
}));
function accessQuery() {
  const p = new URLSearchParams();
  p.set('limit', document.getElementById('logLimit')?.value || '200');
  const lv = document.getElementById('logLevel')?.value || 'all';
  if (lv && lv !== 'all') p.set('level', lv);
  const q = document.getElementById('logQuery')?.value.trim();
  if (q) p.set('q', q);
  return p;
}
async function refreshAccessLogs() {
  try {
    const data = await api('/api/access-logs?' + accessQuery().toString());
    logsCache = data.entries || [];
    renderAccessLogs();
    const info = document.getElementById('accessInfo');
    info.textContent = `${data.file} · ${data.exists ? fmtNum(data.total) + ' lines' : t('暂无数据')} · showing ${logsCache.length}`;
    const c = document.getElementById('accessConsole');
    if (document.getElementById('logFollow')?.checked) c.scrollTop = c.scrollHeight;
  } catch (e) {
    document.getElementById('accessConsole').innerHTML = `<div class="log-ERROR">${esc(fmtErr(e))}</div>`;
  }
}
function renderAccessLogs() {
  const c = document.getElementById('accessConsole'); if (!c) return;
  c.innerHTML = logsCache.length ? logsCache.map(e => {
    if (e.status) {
      const cls = e.status >= 500 ? 'log-ERROR' : e.status >= 400 ? 'log-WARN' : 'log-INFO';
      return `<div><span class="log-ts">${esc(e.time)}</span> <span class="mono">${esc(e.method || '')}</span> <span class="${cls}">${e.status}</span> <span class="mono">${esc(e.host || '')}${esc(e.uri || '')}</span> <span class="log-ts">${esc(e.client_ip || '')} · ${fmtDur(e.duration_ms)} · ${fmtBytes(e.size)}</span></div>`;
    }
    return `<div><span class="log-ts">${esc(e.time || '')}</span> <span class="log-${esc(e.level)}">${esc(e.level)}</span> ${esc(e.msg || e.raw || '')}</div>`;
  }).join('') : `<div style="color:#7f8d9b">${t('暂无数据')}</div>`;
}
function exportLogs(scope, fmt) {
  const p = new URLSearchParams(); p.set('scope', scope); p.set('format', fmt);
  if (scope === 'access') {
    const lv = document.getElementById('logLevel')?.value || 'all'; if (lv !== 'all') p.set('level', lv);
    const q = document.getElementById('logQuery')?.value.trim(); if (q) p.set('q', q);
  }
  window.location.href = '/api/logs/export?' + p.toString();
}
function setFollow(on) {
  clearInterval(followTimer); followTimer = null;
  if (on) followTimer = setInterval(() => { if (activePage === 'logs' && logTab === 'access') refreshAccessLogs(); }, 2500);
}
document.getElementById('logFollow')?.addEventListener('change', e => setFollow(e.target.checked));
document.getElementById('logLevel')?.addEventListener('change', refreshAccessLogs);
document.getElementById('logLimit')?.addEventListener('change', refreshAccessLogs);
let logQTimer = null;
document.getElementById('logQuery')?.addEventListener('input', () => { clearTimeout(logQTimer); logQTimer = setTimeout(refreshAccessLogs, 300); });
async function loadLogs() {
  try {
    const logs = await api('/api/logs');
    const html = logs.map(l => `<div><span class="log-ts">${esc(fmtTime(l.time))}</span> <span class="log-${esc(l.level)}">${esc(l.level)}</span> ${esc(l.msg)}${l.data ? ' <span class="log-ts">' + esc(JSON.stringify(l.data)) + '</span>' : ''}</div>`).join('') || `<div style="color:#7f8d9b">${t('暂无数据')}</div>`;
    const ac = document.getElementById('auditConsole'); if (ac) ac.innerHTML = html;
    const ol = document.getElementById('overviewLogs');
    if (ol) ol.innerHTML = logs.slice(0, 8).map(l => `<div><span class="log-ts">${esc(fmtTime(l.time))}</span> <span class="log-${esc(l.level)}">${esc(l.level)}</span> ${esc(l.msg)}</div>`).join('') || `<div style="color:#7f8d9b">${t('暂无数据')}</div>`;
  } catch (e) { }
}

/* ================= Certificates ================= */
async function loadCerts() {
  try {
    certsData = await api('/api/certs');
    renderCerts();
  } catch (e) { toast(fmtErr(e), true) }
}
function renderCerts() {
  if (!certsData) return;
  const d = certsData;
  document.getElementById('navCerts').textContent = (d.items || []).length;
  document.getElementById('certStorage').textContent = d.storage_dir || '—';
  document.getElementById('certDirs').textContent = (d.storage_dirs || []).join('  ·  ');
  document.getElementById('certUpdated').textContent = d.updated_at ? fmtTime(d.updated_at) : '';
  const body = document.getElementById('certRows');
  body.innerHTML = (d.items || []).length ? d.items.map(c => {
    const dl = c.days_left;
    const cls = dl < 8 ? 'tag-red' : dl < 31 ? 'tag-amber' : 'tag-green';
    const left = dl < 0 ? `${t('到期')} ${-dl}d` : `${dl} d`;
    return `<tr>
      <td class="mono">${esc((c.domains || []).join(', '))}${c.local_ca ? ' <span class="tag tag-gray">internal</span>' : ''}</td>
      <td>${esc(c.issuer)}</td><td class="mono">${esc(c.not_before)}</td><td class="mono">${esc(c.not_after)}</td>
      <td><span class="tag ${cls}">${esc(left)}</span></td>
      <td><span class="tag ${c.auto_renew && !c.expired ? 'tag-green' : 'tag-red'}">${t(c.auto_renew && !c.expired ? '已开启' : '关闭')}</span></td>
      <td style="text-align:right"><button class="btn-link" data-act="export-cert" data-domain="${esc(c.primary)}">${t('导出 PEM')}</button></td></tr>`;
  }).join('') : `<tr><td colspan="7" style="color:var(--text-3)">${t('暂无证书')}</td></tr>`;
  const wrap = document.getElementById('certMissingWrap');
  const miss = d.missing || [];
  wrap.hidden = !miss.length;
  document.getElementById('certMissing').innerHTML = miss.map(x => `<span class="tag tag-amber mono">${esc(x)}</span>`).join('');
  renderOverviewSites();
}
function exportCert(domain) { window.location.href = '/api/certs/export?domain=' + encodeURIComponent(domain); }

/* ================= Snapshots ================= */
function snapSourceText(s) {
  const map = { form: '表单', advanced: '高级模式', manual: '手动', restore: '回滚前', settings: '设置', import: '导入' };
  return t(map[s] || s || '—');
}
async function loadSnapshots() {
  try {
    const list = await api('/api/snapshots');
    snapshotsCache = list || [];
    document.getElementById('navSnaps').textContent = list.length;
    const body = document.getElementById('snapRows');
    body.innerHTML = list.length ? list.map(s => `<tr>
      <td class="mono">${esc(fmtTime(s.created_at))}</td><td>${esc(localizeSnapNote(s.note) || '—')}</td>
      <td class="num mono">${s.site_count || 0}</td><td><span class="tag tag-gray">${esc(snapSourceText(s.source))}</span></td>
      <td style="text-align:right"><button class="btn-link" data-act="restore-snap" data-snap="${esc(s.id)}">${t('回滚')}</button></td></tr>`).join('')
      : `<tr><td colspan="5" style="color:var(--text-3)">${t('暂无数据')}</td></tr>`;
  } catch (e) { }
}
let snapshotsCache = [];
function renderSnapshots() { if (activePage === 'snapshots') loadSnapshots(); }
async function createSnapshot() {
  const note = document.getElementById('snapNote').value.trim();
  try {
    await api('/api/snapshots', 'POST', { note });
    document.getElementById('snapNote').value = '';
    await loadSnapshots(); loadLogs(); toast(t('已创建快照') + ' ✓');
  } catch (e) { toast(fmtErr(e), true) }
}
async function restoreSnap(id) {
  const sid = String(id || '');
  const info = (snapshotsCache || []).find(x => x.id === sid);
  const ok = await confirmDialog({
    title: t('回滚快照'),
    lines: [
      { label: t('时间'), value: info ? fmtTime(info.created_at) : sid },
      { label: t('变更说明'), value: info && info.note ? localizeSnapNote(info.note) : '—' },
      { label: t('站点数'), value: String(info && info.site_count ? info.site_count : 0) },
      t('确认恢复此快照？回滚前会自动备份当前配置，回滚后立即热加载生效。')
    ],
    okText: t('回滚'),
    danger: true
  });
  if (!ok) return;
  try {
    await api('/api/snapshots/' + encodeURIComponent(sid) + '/restore', 'POST', {});
    await refreshSites(); refreshStatus(); refreshHealth(); loadSnapshots(); loadLogs(); toast(t('已回滚') + ' ✓');
  } catch (e) { toast(fmtErr(e), true) }
}

/* ================= 配置导出与导入 ================= */
let importKind = 'caddyfile';
async function downloadFromApi(path, fallbackName) {
  const r = await fetch(path, { credentials: 'same-origin' });
  if (!r.ok) {
    let data = {}; try { data = await r.json() } catch (e) { }
    throw new Error(localizeError(data.error || ('HTTP ' + r.status)));
  }
  const blob = await r.blob();
  const cd = r.headers.get('Content-Disposition') || '';
  const m = cd.match(/filename="?([^";]+)"?/i);
  const name = m ? m[1] : fallbackName;
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url; a.download = name; a.rel = 'noopener';
  document.body.appendChild(a); a.click(); a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 2000);
  return name;
}
async function exportConfig(kind) {
  try {
    if (kind === 'caddyfile') { await downloadFromApi('/api/export/caddyfile', 'easycaddyui.caddyfile'); toast(t('已导出 Caddyfile') + ' ✓'); }
    else { await downloadFromApi('/api/export/bundle', 'easycaddyui-config.json'); toast(t('已导出应用配置') + ' ✓'); }
  } catch (e) { toast(fmtErr(e), true); }
}
function isImportOpen() { const m = document.getElementById('importMask'); return !!(m && !m.hidden); }
function renderImportDialogText() {
  if (!document.getElementById('importMask')) return;
  const caddy = importKind === 'caddyfile';
  document.getElementById('importTitle').textContent = caddy ? t('导入 Caddyfile') : t('导入应用配置');
  document.getElementById('importHint').textContent = caddy
    ? t('选择文件或直接粘贴 Caddyfile：先经 /adapt 预检，确认后热加载生效；导入内容成为当前生效配置，并同步站点列表。')
    : t('选择文件或粘贴应用配置包（由「导出应用配置」生成的 JSON）：恢复全部站点与可移植偏好，现有站点会被覆盖。');
  document.getElementById('importText').placeholder = caddy
    ? 'app.example.com {\n    reverse_proxy 127.0.0.1:8080\n}'
    : '{\n  "app": "EasyCaddyUI",\n  "schema": 1,\n  "sites": [ ... ]\n}';
}
function clearImportError() { const el = document.getElementById('importError'); if (el) { el.hidden = true; el.textContent = ''; } }
function setImportError(msg) { const el = document.getElementById('importError'); if (el) { el.textContent = msg; el.hidden = false; } }
function openImport(kind) {
  importKind = kind === 'bundle' ? 'bundle' : 'caddyfile';
  const mask = document.getElementById('importMask'); if (!mask) return;
  document.getElementById('importText').value = '';
  document.getElementById('importFile').value = '';
  clearImportError();
  renderImportDialogText();
  mask.hidden = false;
  setTimeout(() => { try { document.getElementById('importText').focus(); } catch (e) { } }, 20);
}
function closeImport() {
  const mask = document.getElementById('importMask'); if (!mask || mask.hidden) return;
  mask.hidden = true;
  clearImportError();
  try { document.querySelector('#page-snapshots [data-act="open-import"]')?.focus(); } catch (e) { }
}
function onImportFile(el) {
  const f = el.files && el.files[0]; if (!f) return;
  if (f.size > 2 * 1024 * 1024) { setImportError(t('文件过大（上限 2 MB）')); return; }
  const rd = new FileReader();
  rd.onload = () => { document.getElementById('importText').value = String(rd.result || ''); clearImportError(); };
  rd.onerror = () => setImportError(t('读取文件失败'));
  rd.readAsText(f);
}
async function afterImport(list) {
  if (Array.isArray(list)) sites = list;
  await refreshSites(); refreshStatus(); refreshHealth(); loadSnapshots(); loadLogs();
  if (activePage === 'advanced') initAdvanced();
}
async function confirmImport(btn) {
  const content = document.getElementById('importText').value;
  if (!content.trim()) { setImportError(t('请先选择文件或粘贴内容')); return; }
  clearImportError();
  const now = (sites || []).length;
  if (importKind === 'caddyfile') {
    const ok = await confirmDialog({
      title: t('导入 Caddyfile'),
      lines: [
        t('将用导入的 Caddyfile 替换当前生效配置（当前 {n} 个站点）。', { n: now }),
        t('保存前经 /adapt 校验语法，写入前自动快照；失败时保留原配置。')
      ],
      okText: t('导入并应用'), danger: true
    });
    if (!ok) return;
    await withBusy(btn, async () => {
      try {
        const r = await api('/api/import/caddyfile', 'POST', { caddyfile: content });
        closeImport();
        await afterImport(r.sites);
        toast(t('Caddyfile 已导入并生效') + ' ✓');
      } catch (e) { setImportError(fmtErr(e)); }
    });
    return;
  }
  let bundle;
  try { bundle = JSON.parse(content); } catch (e) { setImportError(t('不是有效的 JSON 配置包')); return; }
  const incoming = Array.isArray(bundle && bundle.sites) ? bundle.sites.length : 0;
  const ok = await confirmDialog({
    title: t('导入应用配置'),
    lines: [
      { label: t('导入站点数'), value: String(incoming) },
      { label: t('当前站点数'), value: String(now) },
      t('导入后现有站点配置会被覆盖并立即生效；写入前自动快照，可随时回滚。')
    ],
    okText: t('导入并应用'), danger: true
  });
  if (!ok) return;
  await withBusy(btn, async () => {
    try {
      const r = await api('/api/import/bundle', 'POST', bundle);
      closeImport();
      await afterImport(r.sites);
      toast(t('应用配置已导入并生效') + ' ✓');
    } catch (e) { setImportError(fmtErr(e)); }
  });
}
document.getElementById('importMask')?.addEventListener('mousedown', e => { if (e.target && e.target.id === 'importMask') closeImport(); });
document.addEventListener('keydown', e => {
  if (!isImportOpen()) return;
  const confirmOpen = document.getElementById('confirmMask') && !document.getElementById('confirmMask').hidden;
  if (confirmOpen) return;
  if (e.key === 'Escape') { e.preventDefault(); closeImport(); return; }
  if (e.key === 'Tab') {
    const mask = document.getElementById('importMask');
    const list = [...mask.querySelectorAll('button, input, textarea, select, [tabindex]:not([tabindex="-1"])')].filter(x => !x.disabled && x.offsetParent !== null);
    if (!list.length) return;
    const first = list[0], last = list[list.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  }
}, true);

/* ================= Advanced page ================= */
document.querySelectorAll('#advTabs button').forEach(b => b.addEventListener('click', async () => {
  const tier = b.dataset.tier;
  if (tier === currentTier()) return;
  if (!(await confirmDiscard('advanced'))) return;
  document.querySelectorAll('#advTabs button').forEach(x => x.classList.toggle('on', x === b));
  ['basic', 'options', 'source'].forEach(k => { const el = document.getElementById('tier-' + k); if (el) el.hidden = k !== tier; });
  if (tier === 'basic') loadBasicTier();
  if (tier === 'options') loadOptionsTier();
  if (tier === 'source') { const ed = document.getElementById('advEditor'); if (!ed.value) loadConfig(); else updateLines(); }
}));
function populateSiteSelects() {
  [['advBasicSite', advBasicObj], ['advOptSite', advOptObj]].forEach(([id]) => {
    const sel = document.getElementById(id); if (!sel) return;
    const prev = sel.value;
    if (!sites.length) {
      sel.innerHTML = `<option value="">${esc(t('暂无站点'))}</option>`;
      sel.disabled = true;
      return;
    }
    sel.disabled = false;
    sel.innerHTML = sites.map(s => `<option value="${esc(s.domain)}">${esc(s.domain)}</option>`).join('');
    if (prev && sites.some(s => s.domain === prev)) sel.value = prev;
    else if (sites.length) sel.value = sites[0].domain;
  });
}
function currentTier() { const on = document.querySelector('#advTabs button.on'); return on ? on.dataset.tier : 'basic'; }
async function initAdvanced() {
  if (!sites.length) await refreshSites();
  populateSiteSelects();
  const tier = currentTier();
  if (tier === 'basic') loadBasicTier();
  else if (tier === 'options') loadOptionsTier();
  else { const ed = document.getElementById('advEditor'); if (!ed.value) loadConfig(); else updateLines(); }
  if (!refData.length) loadReference();
}
async function loadReference() { try { refData = await api('/api/reference'); renderDict(); } catch (e) { } }
function toggleDict() { const p = document.getElementById('dictPanel'); p.hidden = !p.hidden; if (!p.hidden) { if (!refData.length) loadReference(); renderDict(); } }
function renderDict() {
  const box = document.getElementById('dictGroups'); if (!box) return;
  const q = (document.getElementById('dictSearch')?.value || '').trim().toLowerCase();
  const groups = {};
  (refData || []).forEach(d => {
    const desc = lang === 'en' ? (d.desc_en || d.desc) : d.desc;
    if (q && !(d.name.toLowerCase().includes(q) || (desc || '').toLowerCase().includes(q))) return;
    const g = (lang === 'en' ? (d.group_en || d.group) : d.group) || '其他';
    (groups[g] = groups[g] || []).push(d);
  });
  const names = Object.keys(groups);
  box.innerHTML = names.length ? names.map(g => `<div class="dict-group-title">${esc(g)}</div><div class="dict-grid">` + groups[g].map(d => `<div class="dict-item"><code>${esc(d.name)}</code><span>${esc(lang === 'en' ? (d.desc_en || d.desc) : d.desc)}</span></div>`).join('') + `</div>`).join('') : `<div class="chart-empty">${t('暂无数据')}</div>`;
}
function previewStatusText(r) {
  if (!r.ok) return localizeError(r.error || '') || t('静态检查未通过');
  if (r.adapt_ok === true) return t('预检通过') + ' ✓';
  if (r.adapt_ok === false) return t('预检失败') + ': ' + localizeError(r.adapt_error || '');
  return t('Caddy 未运行，无法 /adapt 预检');
}
async function previewSingleSite(obj, caddyEl, jsonEl, statusEl) {
  try {
    const r = await api('/api/sites/preview', 'POST', obj);
    if (!r.ok) { statusEl.textContent = localizeError(r.error || ''); statusEl.style.color = 'var(--red)'; return; }
    statusEl.style.color = r.adapt_ok === false ? 'var(--red)' : '';
    statusEl.textContent = previewStatusText(r);
    if (caddyEl) { caddyEl.classList.remove('is-empty'); caddyEl.textContent = r.caddyfile || ''; }
    if (jsonEl) {
      if (r.adapted) { jsonEl.classList.remove('is-empty'); jsonEl.textContent = JSON.stringify(r.adapted, null, 2); }
      else if (r.adapt_ok === false) setPreviewText(jsonEl, t('预检失败'));
      else setPreviewText(jsonEl, t('Caddy 未运行，无法 /adapt 预检'));
    }
  } catch (e) { statusEl.textContent = fmtErr(e); statusEl.style.color = 'var(--red)'; }
}
/* --- Tier 1 --- */
function loadBasicTier() {
  dirtyPages.advanced = false;
  const d = document.getElementById('advBasicSite')?.value || sites[0]?.domain;
  const s = sites.find(x => x.domain === d) || sites[0];
  const empty = document.getElementById('advBasicEmpty');
  const body = document.getElementById('advBasicBody');
  const save = document.getElementById('advBasicSaveBtn');
  if (!s) {
    advBasicObj = null;
    if (empty) empty.hidden = false;
    if (body) body.hidden = true;
    if (save) save.disabled = true;
    setPreviewText(document.getElementById('advBasicCaddy'), t('先新增一个站点'));
    setPreviewText(document.getElementById('advBasicJSON'), '');
    const st = document.getElementById('advBasicStatus'); if (st) st.textContent = '';
    return;
  }
  if (empty) empty.hidden = true;
  if (body) body.hidden = false;
  if (save) save.disabled = false;
  advBasicObj = clone(s);
  document.getElementById('abDomain').value = s.domain || '';
  setChipValues('abUpstreams', s.upstreams || []);
  syncPolicySelect(document.getElementById('abPolicy'), s.lb_policy || '');
  document.getElementById('abHealth').value = s.health_uri || '';
  document.getElementById('abHealthIntv').value = s.health_interval || '';
  setChipValues('abIPAllow', s.ip_allow || []);
  setChipValues('abIPDeny', s.ip_deny || []);
  document.getElementById('abHTTPS').checked = s.https !== false;
  document.getElementById('abCompress').checked = !!s.compress;
  document.getElementById('abHSTS').checked = !!s.hsts;
  document.getElementById('abTLSMode').value = s.tls_mode || 'auto';
  document.getElementById('abTLSMin').value = s.tls_min_version || '';
  document.getElementById('abACMEEmail').value = s.acme_email || '';
  document.getElementById('abTLSCert').value = s.tls_cert_file || '';
  document.getElementById('abTLSKey').value = s.tls_key_file || '';
  syncBasicTLS();
  previewBasicTier();
}
function basicTierObject() {
  const o = clone(advBasicObj || {});
  o.domain = normalizeSiteDomainInput(document.getElementById('abDomain').value);
  o.upstreams = getChipValues('abUpstreams');
  o.lb_policy = document.getElementById('abPolicy').value;
  o.health_uri = document.getElementById('abHealth').value.trim();
  o.health_interval = document.getElementById('abHealthIntv').value.trim();
  o.ip_allow = getChipValues('abIPAllow');
  o.ip_deny = getChipValues('abIPDeny');
  o.https = document.getElementById('abHTTPS').checked;
  o.compress = document.getElementById('abCompress').checked;
  o.hsts = document.getElementById('abHSTS').checked;
  o.tls_mode = document.getElementById('abTLSMode').value || 'auto';
  o.tls_min_version = document.getElementById('abTLSMin').value;
  o.acme_email = document.getElementById('abACMEEmail').value.trim();
  const orig = advBasicObj && advBasicObj.domain ? String(advBasicObj.domain) : '';
  if (orig && orig.toLowerCase() !== o.domain.toLowerCase()) o.original_domain = orig;
  o.tls_cert_file = document.getElementById('abTLSCert').value.trim();
  o.tls_key_file = document.getElementById('abTLSKey').value.trim();
  // 原站点使用回读得到的 cookie 策略且用户在表单选择了 default 时，同步移除粘性 Cookie
  if (advBasicObj && advBasicObj.lb_policy === 'cookie' && !o.lb_policy) delete o.sticky_cookie;
  return o;
}
let basicTimer = null;
function previewBasicTier() {
  clearTimeout(basicTimer);
  basicTimer = setTimeout(() => previewSingleSite(basicTierObject(), document.getElementById('advBasicCaddy'), document.getElementById('advBasicJSON'), document.getElementById('advBasicStatus')), 260);
}
['abDomain', 'abPolicy', 'abHealth', 'abHealthIntv'].forEach(id => {
  const el = document.getElementById(id); if (el) { el.addEventListener('input', () => { if (id === 'abDomain') syncBasicTLS(); previewBasicTier(); }); el.addEventListener('change', previewBasicTier); }
});
['abHTTPS', 'abCompress', 'abHSTS', 'abTLSMode', 'abTLSMin', 'abACMEEmail', 'abTLSCert', 'abTLSKey'].forEach(id => {
  const el = document.getElementById(id); if (!el) return;
  const ev = el.tagName === 'SELECT' || el.type === 'checkbox' ? 'change' : 'input';
  el.addEventListener(ev, () => { syncBasicTLS(); previewBasicTier(); });
});
async function saveBasicTier() {
  if (!checkChipFields(['abUpstreams', 'abIPAllow', 'abIPDeny'])) return;
  if (!checkDomainField('abDomain')) return;
  return withBusy(document.getElementById('advBasicSaveBtn'), async () => {
    try {
      const payload = basicTierObject();
      await api('/api/sites', 'POST', payload);
      advBasicObj = null; clearDirty('advanced'); await refreshSites(); refreshStatus(); refreshHealth();
      const sel = document.getElementById('advBasicSite');
      if (sel && payload.domain) sel.value = payload.domain;
      loadBasicTier(); toast(t('保存并生效') + ' ✓');
    } catch (e) {
      const msg = fmtErr(e);
      if (!mapSiteErrorToField('abDomain', msg)) toast(msg, true);
    }
  });
}
// 数字字段的合法范围：渲染时输出 min/max/step，输入时夹取，避免提交越界值再被后端拒绝。
const ADV_NUM_RANGES = {
  health_port: { min: 1, max: 65535 },
  max_fails: { min: 0, max: 1000 },
  lb_retries: { min: 0, max: 20 },
  redir_code: { min: 300, max: 399 }
};
/* --- Tier 2: 18 options --- */
const ADV_GROUPS = [
  { title: "反代必配 · 6 项", items: [
    { id: 'health', n: "主动健康检查", c: "health_uri / health_port / health_interval", d: "定期探测上游，失败自动摘除，配多上游时几乎必填", fields: [{ k: 'health_uri', ph: '/healthz', def: '/healthz', label: '健康检查路径（可选）' }, { k: 'health_port', ph: '8080', def: 0, type: 'number', label: '健康检查端口' }, { k: 'health_interval', ph: '10s', def: '10s', label: '健康检查间隔' }], enabled: s => !!s.health_uri || !!s.health_port },
    { id: 'passive', n: "被动熔断", c: "fail_duration / max_fails", d: "后端连续报错先隔离一段时间，避免雪崩", fields: [{ k: 'fail_duration', ph: '30s', def: '30s', label: '被动熔断窗口' }, { k: 'max_fails', ph: '3', def: 3, type: 'number', label: '失败次数阈值' }], enabled: s => !!s.fail_duration || !!s.max_fails },
    { id: 'headers', n: "请求与响应头改写", c: "header_up / header_down", d: "透传 X-Forwarded-For、改 Host、补安全响应头", fields: [{ k: 'header_up', ph: 'X-Real-IP {remote_host}', def: 'X-Real-IP {remote_host}', type: 'lines', label: '请求头改写' }, { k: 'header_down', ph: 'X-Frame-Options DENY', def: 'X-Frame-Options DENY', type: 'lines', label: '响应头改写' }], enabled: s => (s.header_up || []).length > 0 || (s.header_down || []).length > 0 },
    { id: 'trusted', n: "可信代理", c: "trusted_proxies", d: "只信任指定代理送来的 X-Forwarded-*，统计量才准确", fields: [{ k: 'trusted_proxies', ph: '192.168.1.0/24', def: '192.168.1.0/24', type: 'list', label: '可信代理' }], enabled: s => (s.trusted_proxies || []).length > 0 },
    { id: 'retry', n: "失败重试", c: "lb_retries / lb_try_duration", d: "某台上游连接失败时自动换一台重试，减少偶发 502", fields: [{ k: 'lb_retries', ph: '2', def: 2, type: 'number', label: '重试次数' }, { k: 'lb_try_duration', ph: '5s', def: '5s', label: '重试时长' }], enabled: s => !!s.lb_retries || !!s.lb_try_duration },
    { id: 'sticky', n: "粘性会话", c: "lb_policy cookie", d: "同一访客固定命中同一上游，适合有本地会话的服务", fields: [{ k: 'sticky_cookie', ph: 'session', def: 'session', label: 'Cookie 名称' }], enabled: s => !!s.sticky_cookie }
  ] },
  { title: "路由与静态站 · 4 项", items: [
    { id: 'strip', n: "剥离路径前缀", c: "handle_path", d: "转发前去掉 /api 前缀，后端无需改路由", fields: [{ k: 'strip_prefix', ph: '/api', def: '/api', label: '前缀' }], enabled: s => !!s.strip_prefix },
    { id: 'rewrite', n: "内部重写", c: "rewrite / try_files", d: "SPA 刷新 404 时回退到 /index.html", fields: [{ k: 'rewrite_to', ph: '/index.html', def: '', label: 'rewrite 目标' }, { k: 'try_files', ph: '/index.html', def: '/index.html', label: 'try_files 回退' }], enabled: s => !!s.rewrite_to || !!s.try_files },
    { id: 'redir', n: "重定向与响应头", c: "redir / header", d: "旧域名跳转、CORS 等响应头设置", fields: [{ k: 'redir_to', ph: 'https://{host}{uri}', def: 'https://{host}{uri}', label: '重定向目标' }, { k: 'redir_code', ph: '308', def: 308, type: 'select', opts: [301, 302, 307, 308], label: '状态码' }, { k: 'header', ph: 'X-Frame-Options DENY', def: '', type: 'lines', label: '站点响应头' }], enabled: s => !!s.redir_to || (s.header || []).length > 0 },
    { id: 'static', n: "静态文件托管", c: "root + file_server", d: "顺手托管前端构建产物或静态资源", fields: [{ k: 'static_root', ph: 'D:/www', def: '', label: '根目录' }], enabled: s => !!s.static_root }
  ] },
  { title: "安全认证 · 3 项", items: [
    { id: 'acl', n: "IP 访问控制", c: "remote_ip", d: "按访客 IP 或网段放行/拦截：白名单非空时仅名单内可访问，黑名单始终拒绝，命中返回 403。", note: "站点前有 CDN / 反向代理时，需同时在「可信代理」填入代理网段，否则匹配到的是代理 IP", fields: [{ k: 'ip_allow', ph: '192.168.3.0/24 10.0.0.0/8', def: '192.168.3.0/24', type: 'list', label: 'IP 白名单' }, { k: 'ip_deny', ph: '203.0.113.10', def: '', type: 'list', label: 'IP 黑名单' }], enabled: s => (s.ip_allow || []).length > 0 || (s.ip_deny || []).length > 0 },
    { id: 'basic', n: "基础认证", c: "basic_auth", d: "给内部接口或面板加用户名 + 密码保护（保存时由 caddy hash-password 生成 bcrypt 哈希）", fields: [{ k: 'basic_auth_user', ph: 'admin', def: 'admin', label: '用户名' }, { k: 'basic_auth_pass', ph: '新密码（留空保持原哈希）', def: '', type: 'password', label: '密码' }], enabled: s => !!s.basic_auth_user },
    { id: 'forward', n: "外部认证", c: "forward_auth", d: "把认证交给 Authelia / Authentik 等统一登录服务", fields: [{ k: 'forward_auth_url', ph: 'https://auth.local', def: '', label: '认证地址' }, { k: 'forward_auth_uri', ph: '/oauth2/auth', def: '/oauth2/auth', label: '校验路径' }], enabled: s => !!s.forward_auth_url }
  ] },
  { title: "TLS 与观测 · 7 项", items: [
    { id: 'tls', n: "HTTPS / TLS 策略", c: "tls / protocols / hsts", d: "站点级 HTTPS 证书方式、最低 TLS 版本与 HSTS；IP / 内网站点可选内部自签。", fields: [
      { k: 'tls_mode', type: 'select', def: 'auto', opts: [{ v: 'auto', l: "自动申请（Let's Encrypt / ZeroSSL）" }, { v: 'internal', l: "内部自签（Caddy 本地 CA）" }, { v: 'custom', l: "自定义证书文件" }], label: '证书方式' },
      { k: 'tls_min_version', type: 'select', def: '', opts: [{ v: '', l: "默认（TLS 1.2 / 1.3）" }, { v: '1.2', l: 'TLS 1.2' }, { v: '1.3', l: 'TLS 1.3' }], label: '最低 TLS 版本' },
      { k: 'hsts', type: 'bool', def: true, label: 'HSTS 严格传输安全' },
      { k: 'acme_email', ph: 'me@example.com', def: '', label: 'ACME 邮箱（可选）' },
      { k: 'tls_cert_file', ph: 'C:/certs/fullchain.pem', def: '', label: '证书文件' },
      { k: 'tls_key_file', ph: 'C:/certs/privkey.pem', def: '', label: '私钥文件' }
    ], enabled: s => (s.tls_mode && s.tls_mode !== 'auto') || !!s.tls_min_version || !!s.hsts || !!s.acme_email },
    { id: 'dns', n: "DNS-01 挑战", c: "tls { dns }", d: "签泛域名证书，或 80 端口不可达时使用；需带 DNS 插件的自定义 Caddy", note: "官方二进制不含 DNS 插件，预检会提示未注册模块；请改用 xcaddy 构建的 Caddy", fields: [{ k: 'acme_dns', ph: 'alidns', def: '', label: '提供商' }], enabled: s => !!s.acme_dns },
    { id: 'email', n: "到期提醒邮箱", c: "tls email", d: "ACME 注册与证书到期提醒邮箱", fields: [{ k: 'acme_email', ph: 'me@example.com', def: '', label: '邮箱' }], enabled: s => !!s.acme_email },
    { id: 'resolvers', n: "DNS 解析器", c: "tls resolvers", d: "配合 DNS-01 指定挑战使用的解析器（如 223.5.5.5）", fields: [{ k: 'tls_resolvers', ph: '223.5.5.5', def: '', label: '解析器' }], enabled: s => !!s.tls_resolvers },
    { id: 'metrics', n: "指标暴露", c: "metrics", d: "在站点级启用 Prometheus 指标；全局按域名拆分在设置页开启", fields: [], enabled: s => !!s.metrics },
    { id: 'mask', n: "日志脱敏", c: "format filter / ip_mask", d: "掩码访客 IP（同时脱敏 request.remote_ip 与 request.client_ip）", fields: [], enabled: s => !!s.log_ip_mask },
    { id: 'roll', n: "日志轮转与保留", c: "roll_at / roll_uncompressed", d: "按时间点轮转、保留 90 天；默认 gzip 压缩，可关闭", fields: [{ k: 'log_roll_at', ph: '00:00', def: '00:00', label: '轮转时间' }, { k: 'log_keep_for', ph: '90d', def: '90d', label: '保留时长' }, { k: 'log_uncompressed', ph: '', def: true, type: 'bool', label: '关闭压缩' }], enabled: s => !!s.log_roll_at || !!s.log_keep_for || !!s.log_uncompressed }
  ] }
];
const ADV_ITEMS = ADV_GROUPS.flatMap(g => g.items);
function advEnabled(item, s) { return !!item.enabled(s); }
function advFieldValue(s, k) { const v = s[k]; return v === undefined || v === null ? '' : v; }
function advFieldDefault(f) {
  if (f.type === 'lines') return f.def ? [f.def] : [];
  if (f.type === 'list') return f.def ? String(f.def).split(/\s+/) : [];
  if (f.type === 'bool') return !!f.def;
  if (f.type === 'number') return Number(f.def || 0);
  if (f.type === 'select') {
    const numeric = Array.isArray(f.opts) && f.opts.length && typeof f.opts[0] === 'number';
    return numeric ? Number(f.def || 0) : String(f.def ?? '');
  }
  return f.def || '';
}
function renderOptionTier() {
  const box = document.getElementById('advOptions'); if (!box) return;
  const s = advOptObj || {};
  let h = '', idx = 0;
  ADV_GROUPS.forEach(g => {
    h += `<div class="opt-group-title">${esc(t(g.title))}</div><div class="opt-grid">`;
    g.items.forEach(item => {
      const on = advEnabled(item, s);
      h += `<div class="opt ${on ? 'on' : 'off'}" data-idx="${idx}"><div class="opt-top"><div class="opt-head-text"><b>${esc(t(item.n))}</b><code>${esc(item.c)}</code></div><label class="switch"><input type="checkbox" data-adv-toggle="${idx}" ${on ? 'checked' : ''}><span class="slider"></span></label></div><p>${esc(t(item.d))}</p>`;
      if (item.note) h += `<div class="opt-note">${esc(t(item.note))}</div>`;
      h += `<div class="opt-params">`;
      item.fields.forEach(f => {
        const v = advFieldValue(s, f.k);
        if (f.type === 'bool') {
          h += `<div class="opt-param chkline"><label>${esc(t(f.label || f.k))}</label><input type="checkbox" data-adv-k="${esc(f.k)}" data-adv-type="bool" ${v === true ? 'checked' : ''}></div>`;
        } else if (f.type === 'lines') {
          h += `<div class="opt-param"><label>${esc(t(f.label || f.k))}</label><textarea data-adv-k="${esc(f.k)}" data-adv-type="lines" placeholder="${esc(f.ph || '')}">${esc((v || []).join('\n'))}</textarea></div>`;
        } else if (f.type === 'list') {
          h += `<div class="opt-param"><label>${esc(t(f.label || f.k))}</label><div data-adv-chips="${esc(f.k)}"></div></div>`;
        } else if (f.type === 'select') {
          const strSel = typeof f.opts[0] === 'object';
          const cur = String(v);
          const optsHtml = f.opts.map(o => {
            const val = typeof o === 'object' ? o.v : o;
            const lab = typeof o === 'object' ? t(o.l) : String(o);
            return `<option value="${esc(val)}" ${cur === String(val) ? 'selected' : ''}>${esc(lab)}</option>`;
          }).join('');
          h += `<div class="opt-param"><label>${esc(t(f.label || f.k))}</label><select data-adv-k="${esc(f.k)}" data-adv-type="${strSel ? 'string' : 'number'}">${optsHtml}</select></div>`;
        } else if (f.type === 'number') {
          const rng = ADV_NUM_RANGES[f.k] || {};
          const attrs = (rng.min !== undefined ? ` min="${rng.min}"` : '') + (rng.max !== undefined ? ` max="${rng.max}"` : '') + ' step="1"';
          h += `<div class="opt-param"><label>${esc(t(f.label || f.k))}</label><input type="number"${attrs} data-adv-k="${esc(f.k)}" data-adv-type="number" placeholder="${esc(f.ph || '')}" value="${v === '' ? '' : esc(v)}"></div>`;
        } else if (f.type === 'password') {
          h += `<div class="opt-param"><label>${esc(t(f.label || f.k))}</label><input type="password" data-adv-k="${esc(f.k)}" data-adv-type="string" maxlength="72" placeholder="${esc(t(f.ph || ''))}" autocomplete="new-password" value=""></div>`;
        } else {
          h += `<div class="opt-param"><label>${esc(t(f.label || f.k))}</label><input type="text" data-adv-k="${esc(f.k)}" data-adv-type="string" placeholder="${esc(f.ph || '')}" value="${esc(v)}"></div>`;
        }
      });
      h += `</div></div>`;
      idx++;
    });
    h += `</div>`;
  });
  box.innerHTML = h;
  box.querySelectorAll('[data-adv-chips]').forEach(el => {
    const k = el.dataset.advChips;
    mountChipField(el, {
      compact: true, values: advOptObj[k] || [], label: t('IP 白名单'),
      onChange: vals => {
        advOptObj[k] = vals;
        dirtyPages.advanced = true;
        const card = el.closest('.opt');
        if (card) {
          const it = ADV_ITEMS[Number(card.dataset.idx)];
          const on = advEnabled(it, advOptObj);
          card.classList.toggle('on', on); card.classList.toggle('off', !on);
          const sw = card.querySelector('[data-adv-toggle]'); if (sw) sw.checked = on;
        }
        previewOptionsTier();
      }
    });
  });
  box.querySelectorAll('[data-adv-toggle]').forEach(el => el.addEventListener('change', () => {
    const item = ADV_ITEMS[Number(el.dataset.advToggle)];
    const on = el.checked;
    // 站点模式互斥：重定向 / 静态托管 / 反向代理三选一，开启时清掉冲突字段，
    // 关闭时尽量还原开启前的值；清除的内容保存在 advCleared 中避免无法恢复。
    const clearKeys = item.id === 'redir' ? ['static_root', 'upstreams', 'lb_weights']
      : item.id === 'static' ? ['redir_to', 'redir_code', 'upstreams', 'lb_weights'] : [];
    if (on && clearKeys.length) {
      advCleared[item.id] = {};
      clearKeys.forEach(k => {
        advCleared[item.id][k] = clone(advOptObj[k]);
        advOptObj[k] = (k === 'upstreams' || k === 'lb_weights') ? [] : (k === 'redir_code' ? 0 : '');
      });
    } else if (!on && item.id === 'sticky' && advOptObj.lb_policy === 'cookie') {
      // 关闭粘性会话时同步清掉回读得到的 lb_policy=cookie，避免生成不带名字的 lb_policy cookie
      advOptObj.lb_policy = '';
    }
    item.fields.forEach(f => {
      if (on) {
        const cur = advFieldValue(advOptObj, f.k);
        const empty = cur === '' || cur === 0 || cur === false || (Array.isArray(cur) && cur.length === 0 && f.type !== 'string');
        if (empty) {
          advOptObj[f.k] = advFieldDefault(f);
        }
      } else {
        if (f.type === 'lines' || f.type === 'list') advOptObj[f.k] = [];
        else if (f.type === 'number') advOptObj[f.k] = 0;
        else if (f.type === 'select') advOptObj[f.k] = advFieldDefault(f);
        else if (f.type === 'bool') advOptObj[f.k] = false;
        else advOptObj[f.k] = '';
      }
    });
    if (!on && clearKeys.length && advCleared[item.id]) {
      const saved = advCleared[item.id];
      Object.keys(saved).forEach(k => {
        const val = saved[k];
        if (val === undefined || val === null || (typeof val === 'object' && !Array.isArray(val))) return;
        const cur = advOptObj[k];
        const isEmpty = cur === undefined || cur === null || cur === '' || cur === 0 || cur === false || (Array.isArray(cur) && cur.length === 0);
        if (isEmpty) advOptObj[k] = clone(val);
      });
      delete advCleared[item.id];
    }
    renderOptionTier(); previewOptionsTier();
  }));
  box.querySelectorAll('[data-adv-k]').forEach(el => {
    const ev = el.tagName === 'SELECT' || el.type === 'checkbox' ? 'change' : 'input';
    el.addEventListener(ev, () => {
      const k = el.dataset.advK, type = el.dataset.advType;
      if (type === 'lines') advOptObj[k] = el.value.split('\n').map(x => x.trim()).filter(Boolean);
      else if (type === 'list') advOptObj[k] = el.value.trim().split(/[\s,]+/).filter(Boolean);
      else if (type === 'number') {
        const rng = ADV_NUM_RANGES[k];
        if (rng && el.value !== '' && Number.isFinite(Number(el.value))) {
          let n = Math.round(Number(el.value));
          if (rng.min !== undefined && n < rng.min) n = rng.min;
          if (rng.max !== undefined && n > rng.max) n = rng.max;
          if (String(n) !== el.value) el.value = String(n);
          advOptObj[k] = n;
        } else advOptObj[k] = Number(el.value) || 0;
      }
      else if (type === 'bool') advOptObj[k] = el.checked;
      else advOptObj[k] = el.value;
      if (type === 'lines' || type === 'list' || type === 'string') { /* keep card visual state on next render */ }
      const card = el.closest('.opt'); if (card) { const it = ADV_ITEMS[Number(card.dataset.idx)]; const on = advEnabled(it, advOptObj); card.classList.toggle('on', on); card.classList.toggle('off', !on); }
      if (type === 'string' || type === 'lines' || type === 'list') { const sw = card?.querySelector('[data-adv-toggle]'); if (sw) sw.checked = advEnabled(ADV_ITEMS[Number(card.dataset.idx)], advOptObj); }
      previewOptionsTier();
    });
  });
}
function loadOptionsTier() {
  dirtyPages.advanced = false;
  const d = document.getElementById('advOptSite')?.value || sites[0]?.domain;
  const s = sites.find(x => x.domain === d) || sites[0];
  const empty = document.getElementById('advOptEmpty');
  const box = document.getElementById('advOptions');
  const save = document.getElementById('advOptSaveBtn');
  const cmp = document.getElementById('advOptCompareCard');
  if (!s) {
    advOptObj = null;
    if (empty) empty.hidden = false;
    if (box) box.innerHTML = '';
    if (save) save.disabled = true;
    if (cmp) cmp.hidden = true;
    setPreviewText(document.getElementById('advOptCaddy'), t('先新增一个站点'));
    setPreviewText(document.getElementById('advOptJSON'), '');
    const st = document.getElementById('advOptStatus'); if (st) st.textContent = '';
    return;
  }
  if (empty) empty.hidden = true;
  if (save) save.disabled = false;
  if (cmp) cmp.hidden = false;
  advOptObj = clone(s); advCleared = {};
  renderOptionTier(); previewOptionsTier();
}
let optTimer = null;
function previewOptionsTier() {
  clearTimeout(optTimer);
  optTimer = setTimeout(() => { if (advOptObj) previewSingleSite(advOptObj, document.getElementById('advOptCaddy'), document.getElementById('advOptJSON'), document.getElementById('advOptStatus')); }, 260);
}
async function saveOptionsTier() {
  if (!advOptObj) return;
  return withBusy(document.getElementById('advOptSaveBtn'), async () => {
    try {
      const payload = clone(advOptObj);
      await api('/api/sites', 'POST', payload);
      advOptObj = null; clearDirty('advanced'); await refreshSites(); refreshStatus(); refreshHealth(); loadOptionsTier(); toast(t('保存并生效') + ' ✓');
    } catch (e) { toast(fmtErr(e), true) }
  });
}
/* --- Tier 3: raw source --- */
const advEditor = document.getElementById('advEditor');
if (advEditor) {
  advEditor.addEventListener('input', () => { updateLines(); clearTimeout(checkTimer); checkTimer = setTimeout(runCheck, 600); });
  advEditor.addEventListener('scroll', () => { const ln = document.getElementById('advLines'); if (ln) ln.scrollTop = advEditor.scrollTop; });
}
function updateLines() {
  const ed = document.getElementById('advEditor'); if (!ed) return;
  const n = Math.max(1, ed.value.split('\n').length);
  let s = ''; for (let i = 1; i <= n; i++) s += i + '\n';
  document.getElementById('advLines').textContent = s.trimEnd();
  const tval = ed.value.trim();
  document.getElementById('advFormat').textContent = tval.startsWith('{') && !/\{[\s\S]*\n[^\s"]/.test(tval) ? 'JSON' : 'Caddyfile';
}
async function loadConfig() {
  try {
    const c = await api('/api/config');
    const ed = document.getElementById('advEditor');
    let val = c.caddyfile || '';
    if (!val.trim() && c.json && Object.keys(c.json || {}).length) val = JSON.stringify(c.json, null, 2);
    if (lang === 'en' && val.trim() === '# 暂无站点') val = '# No sites configured yet';
    ed.value = val; updateLines();
    clearDirty('advanced');
    setCheckStatus(t('尚未检查'), '');
    document.getElementById('checkIssues').innerHTML = '';
  } catch (e) { toast(fmtErr(e), true) }
}
function setCheckStatus(text, cls) { const el = document.getElementById('checkStatus'); el.textContent = text; el.className = 'tag' + (cls ? ' ' + cls : ''); }
async function runCheck() {
  const content = document.getElementById('advEditor').value;
  if (!content.trim()) { setCheckStatus(t('尚未检查'), ''); document.getElementById('checkIssues').innerHTML = ''; return; }
  try {
    const r = await api('/api/config/check', 'POST', { content });
    const sx = r.syntax || { errors: [], warnings: [] };
    const issues = [];
    (sx.errors || []).forEach(x => issues.push(`<div class="issue"><b>L${x.line} · ${t('错误')}</b> ${esc(localizeCheckMsg(x.msg))}</div>`));
    (sx.warnings || []).forEach(x => issues.push(`<div class="issue warn"><b>L${x.line} · ${t('警告')}</b> ${esc(localizeCheckMsg(x.msg))}</div>`));
    if (r.adapt_checked && !r.adapt_ok && r.adapt_error) issues.push(`<div class="issue"><b>/adapt</b>${esc(localizeError(r.adapt_error))}</div>`);
    document.getElementById('checkIssues').innerHTML = issues.join('');
    let txt = '', cls = '';
    if (!sx.ok) { txt = t('静态检查未通过') + ` · ${(sx.errors || []).length} ${t('个错误')}`; cls = 'tag-red'; }
    else if (!r.adapt_checked) { txt = t('Caddy 未运行，仅完成静态检查'); }
    else if (r.adapt_ok) { txt = t('静态检查 + /adapt 预检通过') + ` · ${sx.directives} ${t('个指令')}`; cls = 'tag-green'; }
    else { txt = t('静态检查通过，/adapt 预检未通过'); cls = 'tag-red'; }
    if ((sx.warnings || []).length) txt += ` · ${sx.warnings.length} ${t('个警告')}`;
    setCheckStatus(txt, cls);
  } catch (e) { setCheckStatus(fmtErr(e), 'tag-red'); }
}
function isCommentOnlyCaddyfile(src) {
  return !String(src || '').split(/\r?\n/).some(line => { const t = line.trim(); return t && !t.startsWith('#'); });
}
async function saveAdvanced() {
  const content = document.getElementById('advEditor').value;
  const tval = content.trim();
  const clearsAll = isCommentOnlyCaddyfile(content) || tval === '{}' || tval === '{\n}' || /^\{\s*"apps"\s*:\s*\{\s*\}\s*\}$/.test(tval);
  if (clearsAll) {
    const ok = await confirmDialog({
      title: t('保存并生效'),
      lines: [t('当前内容为空或仅有注释，保存将清空所有站点，确认继续？')],
      okText: t('保存并生效'),
      danger: true
    });
    if (!ok) return;
  }
  return withBusy(document.querySelector('[data-act="save-advanced"]'), async () => {
    try {
      // 不主动指定 format，由后端按内容判断是 JSON 还是 Caddyfile（避免带全局选项块的 Caddyfile 被误判成 JSON）
      await api('/api/config', 'POST', { content });
      clearDirty('advanced');
      await refreshSites(); refreshStatus(); refreshHealth(); await loadConfig(); toast(t('保存并生效') + ' ✓');
    } catch (e) { toast(fmtErr(e), true) }
  });
}

/* ================= Settings ================= */
async function loadSettingsPage() {
  try {
    const s = await api('/api/settings');
    state = s; settings = s; renderSettings(s);
  } catch (e) { toast(fmtErr(e), true) }
}
function renderSettings(s) {
  if (!s) return;
  document.getElementById('caddyPathInput').value = s.caddy_path || '';
  document.getElementById('stStorageDir').value = s.storage_dir || '';
  document.getElementById('stBinVer').textContent = status?.version?.version || '—';
  document.getElementById('stBinSha').textContent = status?.version?.sha256 ? (status.version.sha256.slice(0, 16) + '…') : '—';
  document.getElementById('stBinAt').textContent = status?.version?.detected_at ? fmtTime(status.version.detected_at) : '—';
  document.getElementById('stAdmin').textContent = s.admin_url || '—';
  document.getElementById('swKeepRunning').checked = !!s.keep_running_on_exit;
  document.getElementById('swAutoSnapshot').checked = !!s.auto_snapshot;
  document.getElementById('swPerHost').checked = !!s.metrics_per_host;
  document.getElementById('stMode').textContent = s.mode || '—';
  document.getElementById('stListen').textContent = s.listen_addr || '—';
  document.getElementById('stData').textContent = s.data_dir || '—';
  renderRuntimeState();
  renderAuthMode();
}
async function loadSettings() { await loadSettingsPage(); refreshStatus().then(() => { if (state) renderSettings(state); }); }
async function saveSettings() {
  const body = {
    keep_running_on_exit: document.getElementById('swKeepRunning').checked,
    auto_snapshot: document.getElementById('swAutoSnapshot').checked,
    metrics_per_host: document.getElementById('swPerHost').checked
  };
  try {
    const r = await api('/api/settings', 'POST', body);
    if (r.warning) toast(r.warning, true); else toast(t('已保存') + ' ✓');
    loadSettingsPage(); refreshSites();
  } catch (e) { toast(fmtErr(e), true); loadSettingsPage(); }
}
async function saveStorageDir() {
  try {
    await api('/api/settings', 'POST', { storage_dir: document.getElementById('stStorageDir').value.trim() });
    toast(t('已保存') + ' ✓'); loadSettingsPage(); if (activePage === 'certs') loadCerts();
  } catch (e) { toast(fmtErr(e), true) }
}

/* ================= 确认弹窗 / 提交态 / 事件委托 ================= */
// 统一确认弹窗：用 DOM 文本节点渲染，目标域名、快照时间等不会被当成 HTML 解析。
let confirmResolve = null;
function confirmDialog(opts) {
  opts = opts || {};
  const mask = document.getElementById('confirmMask');
  if (!mask) return Promise.resolve(false);
  return new Promise(resolve => {
    confirmResolve = resolve;
    const titleEl = document.getElementById('confirmTitle');
    const bodyEl = document.getElementById('confirmBody');
    const okBtn = document.getElementById('confirmOk');
    const cancelBtn = document.getElementById('confirmCancel');
    titleEl.textContent = opts.title || t('请确认');
    bodyEl.textContent = '';
    (opts.lines || (opts.body ? [opts.body] : [])).forEach(line => {
      if (line && typeof line === 'object') {
        const row = document.createElement('div'); row.className = 'modal-kv';
        const k = document.createElement('span'); k.textContent = line.label || '';
        const v = document.createElement('b'); v.className = 'mono'; v.textContent = line.value || '—';
        row.appendChild(k); row.appendChild(v); bodyEl.appendChild(row);
      } else {
        const p = document.createElement('div'); p.textContent = String(line || ''); bodyEl.appendChild(p);
      }
    });
    okBtn.textContent = opts.okText || t('确认');
    okBtn.className = 'btn btn-sm ' + (opts.danger === false ? 'btn-primary' : 'btn-danger');
    const prevFocus = document.activeElement;
    const finish = val => {
      mask.hidden = true;
      document.removeEventListener('keydown', onKey, true);
      okBtn.removeEventListener('click', onOk);
      cancelBtn.removeEventListener('click', onCancel);
      mask.removeEventListener('mousedown', onMask);
      confirmResolve = null;
      if (prevFocus && prevFocus.focus) { try { prevFocus.focus(); } catch (e) { } }
      resolve(val);
    };
    const onOk = () => finish(true);
    const onCancel = () => finish(false);
    const onMask = e => { if (e.target === mask) finish(false); };
    const onKey = e => { if (e.key === 'Escape') { e.preventDefault(); finish(false); } else if (e.key === 'Tab') {
      const first = cancelBtn, last = okBtn;
      if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
    } };
    okBtn.addEventListener('click', onOk);
    cancelBtn.addEventListener('click', onCancel);
    mask.addEventListener('mousedown', onMask);
    document.addEventListener('keydown', onKey, true);
    mask.hidden = false;
    setTimeout(() => { (opts.danger === false ? okBtn : cancelBtn).focus(); }, 20);
  });
}
// 避免双击重复提交：请求进行中禁用按钮并标记 busy。
async function withBusy(btn, fn) {
  if (btn && btn.dataset.busy === '1') return;
  if (btn) { btn.dataset.busy = '1'; btn.disabled = true; btn.classList.add('is-busy'); }
  try { return await fn(); }
  finally {
    if (btn) { btn.dataset.busy = ''; btn.disabled = false; btn.classList.remove('is-busy'); }
  }
}
// CSP 禁止内联事件后，所有交互统一通过 data-act / data-change / data-input 委托分发。
const CLICK_ACTIONS = {
  'go': el => go(el.dataset.arg || 'overview'),
  'go-add-site': async () => { if (await go('sites')) openSiteForm(); },
  'detect-version': () => detectVersion(),
  'lang': el => setLang(el.dataset.arg === 'en' ? 'en' : 'zh'),
  'toggle-dark': () => toggleDark(),
  'toggle-glass': () => toggleGlass(),
  'toggle-caddy': () => toggleCaddy(),
  'logout': () => logout(),
  'quit-app': () => quitApp(),
  'open-site-form': () => openSiteForm(),
  'save-site': () => saveSite(),
  'close-site-form': () => { clearDirty('sites'); closeSiteForm(); },
  'refresh-access-logs': () => refreshAccessLogs(),
  'load-logs': () => loadLogs(),
  'load-certs': () => loadCerts(),
  'create-snapshot': () => createSnapshot(),
  'save-basic-tier': () => saveBasicTier(),
  'save-options-tier': () => saveOptionsTier(),
  'load-config': async () => { if (!(await confirmDiscard('advanced'))) return; await loadConfig(); },
  'run-check': () => runCheck(),
  'save-advanced': () => saveAdvanced(),
  'toggle-dict': () => toggleDict(),
  'save-caddy-path': () => saveCaddyPath(),
  'save-storage-dir': () => saveStorageDir(),
  'edit-site': el => editSite(el.dataset.domain || ''),
  'delete-site': el => deleteSite(el.dataset.domain || ''),
  'export-cert': el => exportCert(el.dataset.domain || ''),
  'restore-snap': el => restoreSnap(el.dataset.snap || ''),
  'export-logs': el => exportLogs(el.dataset.log || 'audit', el.dataset.fmt || 'ndjson'),
  'export-caddyfile': el => withBusy(el, () => exportConfig('caddyfile')),
  'export-bundle': el => withBusy(el, () => exportConfig('bundle')),
  'open-import': el => openImport(el.dataset.arg || 'caddyfile'),
  'close-import': () => closeImport(),
  'confirm-import': el => confirmImport(el)
};
const CHANGE_ACTIONS = {
  'policy-help': () => renderPolicyHelp(),
  'load-basic-tier': async el => {
    if (!(await confirmDiscard('advanced'))) { if (advBasicObj && advBasicObj.domain) el.value = advBasicObj.domain; return; }
    loadBasicTier();
  },
  'load-options-tier': async el => {
    if (!(await confirmDiscard('advanced'))) { if (advOptObj && advOptObj.domain) el.value = advOptObj.domain; return; }
    loadOptionsTier();
  },
  'save-settings': () => saveSettings(),
  'import-file': el => onImportFile(el)
};
const INPUT_ACTIONS = {
  'render-dict': () => renderDict(),
  'save-settings': () => saveSettings(),
  'clear-import-error': () => clearImportError()
};
document.addEventListener('click', e => {
  const el = e.target.closest ? e.target.closest('[data-act]') : null;
  if (!el || el.disabled) return;
  const fn = CLICK_ACTIONS[el.dataset.act];
  if (!fn) return;
  e.preventDefault();
  fn(el);
});
document.addEventListener('change', e => {
  const el = e.target.closest ? e.target.closest('[data-change]') : null;
  if (!el) return;
  const fn = CHANGE_ACTIONS[el.dataset.change];
  if (fn) fn(el);
});
document.addEventListener('input', e => {
  const el = e.target.closest ? e.target.closest('[data-input]') : null;
  if (!el) return;
  const fn = INPUT_ACTIONS[el.dataset.input];
  if (fn) fn(el);
});

/* ================= Init ================= */
// 跟踪站点表单 / 高级配置的未保存修改：切页、切选项卡、切换站点或关闭页面前提示。
function bindDirtyTracking() {
  const siteForm = document.getElementById('siteForm');
  if (siteForm) {
    const markSite = () => { if (!siteForm.hidden) dirtyPages.sites = true; };
    siteForm.addEventListener('input', markSite);
    siteForm.addEventListener('change', markSite);
  }
  ['tier-basic', 'tier-options', 'tier-source'].forEach(id => {
    const el = document.getElementById(id);
    if (!el) return;
    const markAdv = ev => {
      const tgt = ev.target;
      // 站点选择器与文档搜索框不产生编辑内容
      if (tgt && tgt.closest && tgt.closest('#advBasicSite, #advOptSite, #dictSearch')) return;
      if (!el.hidden) dirtyPages.advanced = true;
    };
    el.addEventListener('input', markAdv);
    el.addEventListener('change', markAdv);
  });
  window.addEventListener('beforeunload', e => {
    if (dirtyPages.sites || dirtyPages.advanced) { e.preventDefault(); e.returnValue = ''; }
  });
  // Esc 关闭站点编辑表单（确认弹窗打开时交给弹窗处理）
  document.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    const mask = document.getElementById('confirmMask');
    if (mask && !mask.hidden) return;
    if (isImportOpen()) return;
    const sf = document.getElementById('siteForm');
    if (sf && !sf.hidden) { clearDirty('sites'); closeSiteForm(); }
  });
}
bindDirtyTracking();
restorePageFromHash();
async function refreshAll() {
  await refreshStatus();
  await refreshSites();
  await refreshHealth();
  await refreshOverviewStats();
  await loadLogs();
  loadSettings();
  if (activePage === 'advanced') initAdvanced();
  if (activePage === 'stats') refreshStatsPage();
  if (activePage === 'logs') refreshAccessLogs();
  if (activePage === 'certs') loadCerts();
  if (activePage === 'snapshots') loadSnapshots();
}
initAbout();
initAuth().catch(e => { document.getElementById('boot').hidden = true; document.getElementById('loginMask').hidden = false; document.getElementById('loginErr').textContent = fmtErr(e) });
setInterval(() => {
  if (document.getElementById('appShell').hidden) return;
  refreshStatus(); refreshHealth();
  if (activePage === 'overview') refreshOverviewStats();
}, 5000);
