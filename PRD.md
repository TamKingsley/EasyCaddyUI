# EasyCaddyUI · 产品需求与实施文档（PRD）

> 版本：`v0.1.0`（Demo 1 + Demo 2 + Demo 3 实施基线） · 作者 / 主要贡献者：TamKingsley
> 英文 README：[README.md](README.md) · 中文 README：[README.zh-CN.md](README.zh-CN.md)

## 1. 定位与边界

EasyCaddyUI 是 **Caddy 的图形化管理页面**，只服务 UI 管理层面；底层 HTTP/TLS/ACME/反向代理/日志/指标实现全部由官方 `caddy` 二进制完成。

- **不修改、不重新编译 Caddy 源码**。Full 包 = GUI 单文件 + 同目录官方 Caddy v2.11.9 二进制，可随时替换。
- Caddy 主体由上游 [caddyserver/caddy](https://github.com/caddyserver/caddy)（Apache-2.0）负责；本项目管理页面与后端采用 Apache-2.0。
- `Caddy®` 为 Stack Holdings GmbH 注册商标，本项目为非官方社区项目，不使用官方 Logo。

## 2. 技术栈与约束

| 项 | 选择 | 理由 |
|---|---|---|
| 后端 | Go（≥1.24，仅标准库） | 与 Caddy 同语言，交叉编译一条命令出 Win/Linux/Mac；零第三方依赖，静态单文件 |
| 前端 | 原生 HTML/CSS/JS，`//go:embed` 内嵌 | 不上 Node 构建链，产物直接焊进 exe；默认液态玻璃，可切扁平，中英双语，深浅色 |
| 配置通道 | Caddy Admin API `127.0.0.1:2019` | `GET /config/`、`POST /adapt`、`POST /load`、`POST /stop`、`GET /metrics` |
| 持久化 | 本地 JSON 文件（`data/`，0600 权限） | Demo 1 不引入 SQLite；仅存设置、快照与 UI 审计日志 |
| 密码派生 | `crypto/pbkdf2` + SHA-256（210000 轮） | 标准库内实现，避免外部依赖；Web 模式强制密码 |

## 3. Demo 1 范围

### 做（In Scope）

1. 单二进制启动：`--mode local|web`、`--addr`、`--caddy-path`、`--admin`、`--data-dir`、`--password`
2. Caddy 托管：`caddy run --resume` 启动（恢复 `autosave.json`）、`POST /stop` 优雅关闭；同时支持「连接外部已运行的 Caddy」
3. 二进制版本识别：执行 `<caddy> version` 解析 `vX.Y.Z`，计算 SHA-256；替换文件后一键刷新
4. 站点管理：读取现有配置 → 增删改反代站点 → 生成 Caddyfile → `POST /adapt` 预检 → `POST /load` 热加载
5. 配置快照：写入前自动快照，失败可一键回滚
6. 上游节点健康：解析 `GET /metrics` 的 `caddy_reverse_proxy_upstreams_healthy{upstream="..."}`
7. 高级模式：直接粘贴 Caddyfile / 原生 JSON，走同一条预检与热加载链路
8. 日志查看与导出：UI 审计日志（NDJSON / CSV / TXT）
9. 安全基线：登录、会话 Cookie、CSRF Token、Host/Origin 校验、输入白名单、路径限目录
10. 界面：默认液态玻璃、扁平切换、深色模式、中英双语、关于页（开源地址、责任边界、致谢）

### Demo 2 / Demo 3（v0.1.0 已落地）

1. 20 项高级选项表单：反代必配 / 路由与静态站 / 安全认证 / TLS 与观测 四组，数据驱动渲染，每项带参数说明、启停开关与等效 Caddyfile + JSON 实时预览
2. 高级配置三层入口：① 基础表单 ② 高级选项 · 20 项 ③ 手写源码；三者最终都走「静态检查 → `/adapt` 预检 → `/load` 热加载」
3. 静态语法检查 + 指令速查：离线扫描引号 / 反引号 / 注释 / 花括号配对，按上下文区分未知指令（warning）与结构错误（error）；内置 107 条指令/子指令/匹配器/占位符文档与搜索
4. 访问统计：读取 `data/access.log` 及轮转文件（含 `.gz`），内存缓存聚合 24h / 7d / 30d 请求量、P95 / 平均延迟、状态段与具体状态码分布、Top 路径与按站点聚合；SVG 柱状 + P95 折线图与环形状态码图
5. 日志页：访问日志（级别 / 关键词过滤、跟随刷新、行数限制）与面板审计日志双 Tab，支持 NDJSON / CSV / TXT 导出
6. 证书状态与导出：扫描 Caddy 存储目录 `certificates/**/*.crt`，展示域名、签发者、到期时间与剩余天数（Let's Encrypt / Caddy Local CA 识别），支持导出 PEM 公钥证书链；未签发证书的 HTTPS 站点给出提示
7. 站点基础表单补齐：健康检查间隔、压缩开关、编辑站点、按类型展示静态 / 重定向站点、保存前实时预览与 `/adapt` 预检；站点地址支持域名、泛域名、`localhost`、IPv4、IPv6 及可选端口（如 `192.168.1.10:8080`、`[::1]:8080`），带端口站点刷新或再次保存后端口不丢失
8. 设置项补齐：退出面板时保持 Caddy 运行、写入前自动快照、Caddy 存储目录、全局 `metrics { per_host }`（开启/关闭时自动重新生成并应用配置）
9. 关于页：居中紧凑布局，默认仅展示版本号、许可证与开源地址（Lite 包自动隐藏「随附 Caddy 版本」）；版本号胶囊可点击，连点 5 次展开「许可与开源依赖」（责任边界、依赖列表与版本识别），不显示彩蛋或作者署名

### 不做（Out of Scope，后续版本）

- CodeMirror / 社区 Caddy LSP 代码提示（当前为内置静态检查 + 指令速查）
- 多机集群（Fleet）、Inno Setup 安装包

## 4. 架构与目录

```mermaid
flowchart LR
  B[浏览器 / 桌面窗口] -->|会话 Cookie + CSRF| G[EasyCaddyUI 单文件 Go 后端]
  G -->|exec: caddy run --resume| C[官方 caddy 二进制]
  G -->|127.0.0.1:2019 Admin API| C
  G <-->|设置 / 快照 / 审计日志| D[(data/*.json)]
  C -->|JSON access log + /metrics| M[(日志与指标)]
  G -->|GET /metrics| M
```

```
EasyCaddyUI/
├─ go.mod, main.go          # 入口与命令行参数
├─ store.go                 # 设置、快照、PBKDF2、会话与 CSRF
├─ caddy.go                 # Admin API 客户端、进程托管、版本探测、站点↔配置转换
├─ caddyfile.go             # Site 校验、Caddyfile 生成、高级字段镜像合并
├─ stats.go                 # 访问日志解析、内存缓存聚合与导出
├─ certs.go                 # Caddy 存储目录证书扫描与 PEM 导出
├─ syntax.go                # 离线 Caddyfile 静态语法检查与指令速查字典
├─ api.go / server.go       # 业务接口、HTTP 路由、鉴权、Host/Origin 与 CSRF 中间件
├─ platform_windows.go / platform_unix.go  # 桌面窗口启动、默认浏览器回落
├─ instance*.go                           # 整机单实例锁（命名互斥体 / 文件锁）与实例状态文件
├─ proc_windows.go / proc_unix.go          # 子进程无控制台封装（setNoWindow / setLaunchWindow）
├─ static.go                # //go:embed all:web
├─ web/                     # 真实嵌入式前端（index.html / app.js / style.css）
├─ advanced_test.go         # 真实 Caddy /adapt 回读、统计、证书、语法检查测试
├─ index.html               # 高保真交互原型（参考设计，不参与编译）
└─ PRD.md / README*.md / LICENSE / NOTICE
```

## 5. 后端 API 设计

所有 `/api/*` 除 `/api/auth/status`、`/api/login` 外均要求会话 Cookie；所有写操作要求 `X-CSRF-Token`。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/auth/status` | 返回 `{authenticated, mode, uiVersion, bundled, bundledCaddyVersion}`；`bundled` 标识是否 Full 包随附 Caddy |
| POST | `/api/login` | 校验密码，下发 HttpOnly/SameSite Cookie 与 CSRF Token |
| POST | `/api/logout` | 销毁会话 |
| GET | `/api/status` | Caddy 运行状态、版本、路径、SHA-256、模式 |
| POST | `/api/caddy/start` / `stop` / `detect` / `path` | 启停、重新识别版本、切换 Caddy 路径 |
| GET | `/api/sites` | 从 `/config/` 解析站点并用本地镜像补齐高级字段；未运行时读本地镜像 |
| POST | `/api/sites` | 新增 / 更新站点（反代 / 静态 / 重定向，含 20 项高级字段）：快照 → `/adapt` → `/load` |
| POST | `/api/sites/preview` | 单站点 Caddyfile 预览；Caddy 运行时附带 `/adapt` 预检结果，不改线上配置 |
| DELETE | `/api/sites/{domain}` | 删除站点，同上安全链路 |
| GET | `/api/health` | 解析 `/metrics` 的上游健康指标 |
| GET | `/api/config` | 返回当前 Caddyfile 与原生 JSON |
| POST | `/api/config` | 高级模式：提交 Caddyfile 或 JSON，预检并热加载 |
| POST | `/api/config/check` | 静态语法检查 + `/adapt` 预检（JSON 配置校验合法性），返回 issues 与 adapted |
| GET | `/api/reference` | 指令速查字典（约 100 条指令 / 子指令 / 匹配器 / 占位符） |
| GET | `/api/stats?range=24h\|7d\|30d` | JSON access log 聚合统计（总量、P95、状态段 / 状态码、Top 路径、站点） |
| GET | `/api/access-logs?limit=&level=&q=` | 访问日志尾行（支持级别与关键词过滤） |
| GET | `/api/logs` / `GET /api/logs/export?scope=audit\|access&format=` | 审计 / 访问日志查看与导出（NDJSON / CSV / TXT） |
| GET | `/api/snapshots` / `POST /api/snapshots` / `POST /api/snapshots/{id}/restore` | 快照列表、手动创建与回滚（回滚前自动快照） |
| GET | `/api/certs` / `GET /api/certs/export?domain=` | 证书扫描结果（含未签发 HTTPS 站点）与 PEM 公钥证书链导出 |
| GET | `/api/settings` / `POST /api/settings` | 设置读取与更新（保持运行、自动快照、per-host 指标、Caddy 存储目录） |

## 6. 核心流程与安全基线

**保存配置的唯一链路**：输入白名单校验 → 写前快照 → 生成 Caddyfile → `POST /adapt` 预检（不改线上）→ `POST /load` 热加载（失败自动保留旧配置）→ 写本地镜像与审计日志。

**安全基线（不可关闭）**：

1. Admin API 仅绑定 `127.0.0.1:2019`，拒绝非本机地址访问
2. Web 模式必须有管理员密码；local 模式首次启动自动生成随机密码并打印在控制台
3. `Host` / `Origin` 白名单校验；写操作校验 CSRF Token
4. Caddy 路径与快照/日志目录规范化并限制在允许范围；`exec.Command` 绝对路径、不经 shell
5. 站点地址（域名 / 泛域名 / localhost / IPv4 / IPv6 / 可选端口）与上游地址严格白名单校验，拒绝空白、引号、路径穿越字符；前端统一转义输出
6. 密码 PBKDF2-SHA256 存储（随机盐），Cookie `HttpOnly` + `SameSite=Lax`

## 7. 验收标准

1. `go build -o dist/easycaddyui .` 成功；设置 `GOOS=windows/linux/darwin` 可交叉编译
2. 无 Caddy 二进制时面板仍可打开，明确提示「未找到 Caddy，请放置或指定路径」，不崩溃
3. 有 Caddy 时：启动 → 版本识别显示 `vX.Y.Z` + SHA-256 → 读取站点 → 新增反代 → `/adapt` 预检 → `/load` 生效 → 删除站点 → 快照回滚
4. 错误配置被 `/adapt` 拒绝，线上配置保持不变；未登录或跨站 Origin 的写请求被拒绝
5. 中/英切换、深浅色、默认液态玻璃/扁平切换、关于页开源地址与责任边界显示正确

## 8. 里程碑

- **Demo 1**（v0.0.1，已完成）：单文件 Go 后端 + 内嵌 Web UI、Caddy 托管与热加载、快照回滚、审计日志、安全基线
- **Demo 2**（v0.1.0，已完成）：20 项高级选项表单、高级配置三层入口、静态语法检查（含 `/adapt` 预检）、约 100 条指令速查
- **Demo 3**（v0.1.0，已完成）：JSON access log 内存聚合统计与图表、访问日志查看/导出、证书扫描与 PEM 导出；统计不引入 SQLite（按文件指纹缓存于内存，零第三方依赖）
- **后续**：Inno Setup 安装包、社区 Caddy LSP 桥接、Cross-platform Web 包

## 实现修订（v0.0.1 桌面化与鉴权）

- **桌面窗口**：双击默认启动本地面板，并通过 Edge/Chrome `--app` 打开无地址栏窗口；关闭窗口或点击「退出程序」时优雅停止由面板托管的 Caddy 后退出。`--no-gui` 退回纯 Web 服务。
- **无控制台黑框**：Windows 构建使用 `-ldflags "-H=windowsgui -s -w"`，日志写入 `data/easycaddyui.log`。
- **应用图标**：`assets/app.ico` 由品牌 SVG 精确生成，经 `rsrc_windows_amd64.syso` / `rsrc_windows_arm64.syso` 嵌入 exe。
- **鉴权模型**：本机回环 `local` 模式默认免密码（与 Caddy Admin API 一致），但仍校验 CSRF 与 Host/Origin；`--mode web`、非回环监听或 `--auth on` 强制登录，未提供 `--password` 时自动生成随机密码并写入日志。
- **登录页**：仅在需要登录时显示，采用品牌分栏布局，不再是空白居中卡片。

## 实现修订（v0.0.1 无黑窗修复）

- **根因**：GUI 子系统构建（`-H=windowsgui`）没有控制台，`exec` 启动的控制台子进程会各自新建一扇控制台窗口。版本探测 `caddy version` 未设置 `CREATE_NO_WINDOW`，而 `/api/status` 每次都会调用它，前端点击与 5 秒轮询因此反复弹黑窗。
- **修复**：所有子进程统一走 `setNoWindow`（`CREATE_NO_WINDOW`），包括版本探测与 `rundll32` 回落；版本信息按「路径 + 大小 + 修改时间」指纹缓存，状态接口不再重复启动子进程或重算 50MB 的 SHA-256，仅在设置页「替换并检测」时强制刷新。

## 实现修订（v0.1.0 Demo 2 / Demo 3 与体验修复）

### 高级配置（Demo 2）
- **20 项高级选项**：主动健康检查（`health_uri` / `health_port` / `health_interval`）、被动熔断（`fail_duration` / `max_fails`）、请求与响应头改写（`header_up` / `header_down`）、可信代理（`trusted_proxies`）、失败重试（`lb_retries` / `lb_try_duration`）、粘性会话（`lb_policy cookie`）、剥离路径前缀（`handle_path`）、内部重写（`rewrite` / `try_files`）、重定向与响应头（`redir` / `header`）、静态文件托管（`root` + `file_server`）、IP 访问控制（`remote_ip` 白名单 / 黑名单，命中返回 403，站点表单与基础字段同步提供）、基础认证（`basic_auth`，明文密码经 `caddy hash-password` 转 bcrypt，不落盘）、外部认证（`forward_auth`）、IP 访问控制采用多值标签输入（支持直接粘贴多个 IP / CIDR，最多 32 项，带格式提示）；HTTPS / TLS 常用设置（证书方式：自动 ACME / 内部自签 `tls internal` / 自定义证书，最低 TLS 版本，HSTS，ACME 邮箱；IP 与 localhost 站点自动提示改用内部自签）、DNS-01 挑战（`tls { dns }`）、到期提醒邮箱（`tls email`）、DNS 解析器（`tls resolvers`）、指标暴露（`metrics`）、日志脱敏（`format filter` + `ip_mask 16 32`）、日志轮转与保留（`roll_at` / `roll_keep_for` / `roll_uncompressed`）。
- **生成与回读**：表单 → Caddyfile → `/adapt` 预检 → `/load` 热加载；实时配置由 Caddy 原生 JSON 回读，无法由 JSON 还原的高级字段由 `data/sites.json` 镜像补齐。修复了 `handle_path` 等嵌套 `subroute` 下 `encode`（压缩）回读丢失的问题：每层路由标志按子树计算并继承父级，不跨站点串用。
- **校验规则**：`tls resolvers` 必须与 `dns` 同用（官方二进制不含 DNS 插件，仅生成配置）；`forward_auth` 默认 `/oauth2/auth`；重定向目标须为 `http(s)://` 或 `/` 开头；头字段拒绝分号、引号、反斜杠与非法花括号（允许 `{placeholder}`）。
- **静态语法检查**：离线扫描引号 / 反引号 / 注释 / 花括号配对，按上下文识别未知指令（warning）与结构错误（error）；Caddy 运行时叠加 `/adapt` 预检（静态通过但 adapt 失败时 `ok=false` 并附 `adapt_error`）。
- **指令速查**：`GET /api/reference` 提供 107 条指令 / 子指令 / 匹配器 / 占位符说明，前端支持分组展示与关键词搜索。

### 观测能力（Demo 3）
- **访问统计**：按文件「路径 + 大小 + 修改时间」指纹缓存解析结果（上限 30 万条），读取 `data/access.log` 与 `access-*.log(.gz)` 轮转文件；统计 24h / 7d / 30d 请求量、P95 / 平均延迟、总流量、2xx/3xx/4xx/5xx 分布与具体状态码、Top 路径与站点聚合；零第三方依赖，不修改原始日志。
- **日志页**：访问日志与面板审计日志双 Tab；访问日志支持级别、关键词、行数过滤与跟随刷新；导出支持 NDJSON / CSV / TXT，访问日志导出沿用当前过滤条件。
- **证书**：扫描 Caddy 存储目录（`settings.storage_dir` → `data/caddy-data` → `%AppData%\Caddy` 等）下 `certificates/**/*.crt`，解析非 CA 证书的域名、签发者、有效期与剩余天数，识别 Let's Encrypt / Caddy Local CA；导出仅提供 PEM 公钥证书链，不导出私钥；列出尚未匹配到证书的 HTTPS 站点。
- **设置**：新增「关闭面板时保持 Caddy 运行」「写入前自动快照（默认开启）」「全局指标 per-host（`metrics { per_host }` 仅能位于全局块，切换时若 Caddy 运行中会自动重新生成并应用）」「Caddy 存储目录」。

### 体验与修复
- **闪黑框结论**：Caddy 二进制本身不会弹出控制台窗口；复现时运行的是 `dist/` 中早于「无黑窗修复」的旧 `v0.0.1` 可执行文件。新版本全部子进程（版本探测、`caddy run`、密码哈希、默认浏览器回落、桌面窗口启动）统一经 `proc_windows.go` 的 `setNoWindow` 或 `setLaunchWindow` 启动，并在 GUI 模式下实测启动、检测版本、启动 Caddy、保存带基础认证的站点、状态轮询期间无任何控制台窗口出现。
- **桌面窗口可见性**：`setNoWindow` 同时设置 `HideWindow` + `CREATE_NO_WINDOW`；但 `HideWindow`（`SW_HIDE`）会隐藏 Edge/Chrome 的首个窗口，导致面板窗口「启动了却看不见」。新增 `setLaunchWindow` 仅设置 `CREATE_NO_WINDOW`（对 GUI 子系统进程无副作用），用于启动桌面窗口与默认浏览器回落。
- **Edge 更新提示**：桌面窗口启动参数追加 `--disable-background-networking`、`--disable-component-update`，避免部分机器每次启动弹出「无法更新 Microsoft Edge」。
- **Edge 同步提示**：本机登录 Windows Microsoft 账号时，Edge 会在 `--user-data-dir` 指定的配置目录里隐式登录并弹出「正在所有设备上同步浏览数据」。启动参数追加 `--disable-sync` 与 `msImplicitSignin` / `msSignIn` / `msSyncPromo` / `EdgeSync` / `FirstRunExperience` 特性关闭，配置目录升级为 `gui-profile-v2` 并清理旧 `gui-profile`（旧目录可能残留账号与同步状态）；仅涉及浏览器自身状态，不涉及面板数据。
- **整机单实例**：新增 `instance.go` / `instance_windows.go` / `instance_unix.go`。Windows 用命名互斥体 `Global\EasyCaddyUI.SingleInstance`（无全局对象权限时回退 `Local\`），Unix 用文件锁；锁由内核在进程退出或崩溃时自动释放。首次启动成功后写入实例状态文件（URL / PID / 地址）供下次启动定位；第二次启动在 GUI 模式下直接打开已有面板窗口，`--no-gui` 模式下记录日志后退出，不再依赖端口探测，也不受 `--addr` / `--data-dir` 不同的影响。新增 `instance_test.go` 覆盖状态文件往返与锁互斥。
- **系统托盘与关闭行为（Windows）**：新增 `tray_windows.go` / `tray_other.go` / `tray.go`（纯 Win32 `Shell_NotifyIcon`，无第三方依赖）。GUI 模式常驻托盘；关闭控制台窗口改为最小化到托盘并弹出气泡，Caddy 继续服务；托盘菜单提供「打开控制台 / 启动或停止 Caddy / 退出 EasyCaddyUI」，退出前若会停止正在服务的托管 Caddy 则二次确认；`--no-gui` 与非 Windows 平台保持原行为。
- **启动端口冲突处理**：新增 `startup.go`（`probePanelAt` / `resolvePanelListener`）。端口被占用时先请求公开的 `/api/auth/status` 识别是否已有 EasyCaddyUI 面板（含旧版本实例），命中则提示并直接打开已有控制台；被其它程序占用时 GUI 询问是否使用下一个空闲端口，`--no-gui` 记录明确错误。新增 `startup_test.go` 覆盖空闲端口、已有面板、其它程序占用与取消启动。
- **关于页极简 + 许可信息**：居中布局，默认仅显示版本号胶囊、许可证与开源地址；Lite 包（`bundled=false`）自动隐藏「随附 Caddy 版本」；连续点击版本号胶囊 5 次（间隔 ≤ 4 秒）展开「许可与开源依赖」（责任边界、依赖列表与版本识别），不出现「彩蛋」字样或作者署名；3 次点击时给出轻提示。
- **界面去 AI 化重构**：统一 32 / 28px 控件高度与 8px 圆角，移除渐变背景、彩色提示竖条与 emoji；侧栏新增 Caddy 二进制运行状态灯；负载均衡策略下拉改为「名称 + 标签 + 说明 + 适用场景 + 分流示意图」；无站点时高级配置、站点列表、总览速览与下拉框展示引导式空状态（禁用保存、隐藏无效对照卡）而非大片空白；设置页明确显示「运行中 · 面板托管 / 外部实例」与「Admin API 已连接 / 未连接」。
- **带端口站点回读**：Caddy 会把 `http://127.0.0.1:8080` 拆成 host matcher 与 `listen: [":8080"]`，`SitesFromConfig` 现按监听端口还原站点地址，并结合 `automatic_https.skip` 判定 HTTP / HTTPS，避免带端口站点刷新或再次保存后端口丢失；新增 `TestSitesFromConfigKeepsCustomPortAndScheme` 覆盖 IPv4 / IPv6 / 自定义 HTTPS / 默认 443。
- **英文界面同步**：切换语言后同步更新深浅色与外观按钮的 `title`，补齐存储目录占位符与 Web 模式常驻示例的英文说明。
- **前端细节**：趋势图 Y 轴刻度按 1/2/5×10ⁿ 步长 5 等分；站点速览表窄屏不换行；源码编辑器行号与文本区等高对齐；修复英文模式下语言切换调用未定义趋势图函数的问题。
- **验证**：API 端到端 84 项断言全部通过（真实 Caddy v2.11.9：站点增删改、静态/重定向/基础认证、访问统计、日志导出、语法检查与 `/adapt` 预检、快照、设置、证书扫描与导出）、`go vet` / `go test` 通过、Lite 模式（无 Caddy）关于页与启动验证通过、GUI 窗口与无黑框实测通过。
