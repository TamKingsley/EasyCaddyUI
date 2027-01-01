# Changelog / 更新日志

All notable changes to this project / 本项目所有重要变更。

## Unreleased

### Added / 新增
- **配置导出与导入**：新增 `GET /api/export/caddyfile`、`GET /api/export/bundle`、`POST /api/import/caddyfile`、`POST /api/import/bundle` 与「配置快照」页的导出 / 导入卡片与弹窗。可导出当前生效 Caddyfile 原文，或导出应用配置包（JSON：站点、Caddyfile 与可移植偏好——自动快照、按域名指标、退出保持运行；不包含口令哈希、监听地址等本机敏感项）。导入 Caddyfile 直接走 `/adapt` 预检 → `/load` 热加载并同步站点镜像；导入应用配置包逐个校验站点、生成 Caddyfile 后热加载并恢复偏好；均支持选文件或粘贴、导入前确认影响范围、写入前自动快照；新增 `transfer.go` 与 `transfer_test.go`。
- **标签就地编辑**：上游地址、IP 白名单 / 黑名单、可信代理的标签支持点击文字直接修改（回车 / 失焦保存、Esc 取消、清空即删除、与其他项重复自动合并），无需删除后重新输入。

### Fixed / 修复
- **英文模式残留中文**：补全三类后端来源文案的英文显示——`/api/config/check` 的语法检查提示（双引号 / 反引号 / 花括号未闭合、未知指令等 8 条，见 `localizeCheckMsg`）、后端自动生成的快照说明（手动快照、回滚前自动快照、新增 / 更新 / 删除 / 重命名站点、导入 Caddyfile / 应用配置等，见 `localizeSnapNote`，用户自填备注保持原样）、登录限速 429 的错误提示；语法提示在标签与正文间补空格；无站点时高级编辑器占位注释显示为英文。新增 `TestSyntaxIssuesAndSnapshotNotesLocalized` 并扩展后端错误扫描覆盖 `"error": fmt.Sprintf(...)` 动态错误。
- **配置解析与站点模型**：注释开头的 Caddyfile 不再被误判为空配置；站点模式（静态 / 重定向 / 反代）严格互斥并按「域名 + 协议」去重；保存高级源码时不再用旧镜像复活已删字段，快照携带站点模型并据此回滚，JSON 写入与回滚后清理过期 Caddyfile 缓存；`/api/config` 优先读取实时配置。
- **负载均衡策略闭环**：移除无法配置权重的 `weighted_round_robin` 选项，补齐 WRR 权重、`header` / `query`（`field` / `key`）与默认 cookie 名 `lb` 的双向读写；关闭粘性会话时清理裸 `lb_policy`；表单保留外部策略并支持清回 `default`。
- **运行控制**：强杀兜底确认退出后 `Stop` 返回成功；多 server 配置下站点输出按「小写域名 + 协议」稳定排序（HTTPS 优先）。
- **面板访问保护**：新增 `--allowed-hosts` / `EASYCADDYUI_ALLOWED_HOSTS`；回环监听仍只放行本机与白名单，非回环监听放行局域网 / 域名 Host，状态变更请求强制同源 Origin。
- **日志与统计**：日志脱敏补充覆盖 `client_ip`；访问日志级别按状态码映射（4xx→WARN、5xx→ERROR）；读取全部轮转日志（含 `.gz`）并复用缓存；P95 改用最近秩法。
- **证书**：证书匹配与导出忽略站点域名端口并支持泛域名，导出文件名清理 Windows 非法字符。
- **前端状态与重命名**：设置页加载正确写入全局 `settings`；站点表单与高级基础表单携带 `original_domain` 完成重命名并校验冲突。
- **测试**：新增 9 组回归测试（`pr1`~`pr9` 对应测试文件），并补充真实 Caddy `adapt` 对 ACL / `basic_auth` / 负载均衡参数的往返校验。

### Security / 安全
- **响应头与注入面**：新增 CSP（`script-src 'self'`，禁止内联脚本与 eval）与 `Permissions-Policy`；前端全部内联事件改为 `data-act` / `data-change` / `data-input` 事件委托，动态行内按钮改用 data 属性，消除拼接字符串的脚本注入面。
- **静态根目录保护**：拒绝与面板数据目录、Caddy 存储目录、站点证书 / 私钥路径重叠，以及磁盘根与用户主目录；保存与预览接口同步校验。
- **登录防护**：按来源 IP 对连续失败登录退避封禁（5 次后 30s 起逐次翻倍，封顶 15 分钟，返回 429 + `Retry-After`，封禁期间正确口令也拒绝）；HTTPS 或本机反代 https 下会话 Cookie 带 `Secure`。

### Changed / 体验
- **首次打开按系统语言选默认界面语言**：没有保存过语言偏好时，按浏览器 / 系统首选语言决定——首选语言为中文（`zh`、`zh-CN`、`zh-TW` 等）显示中文，其余语言（`en-US`、`ja-JP` 等）显示英文，浏览器未提供语言信息时仍默认中文；手动切换过语言后以保存的偏好为准（`resolveInitialLang` / `initLangFromSystem`，新增 `TestInitialLanguageFromSystemLocale`）。
- **危险操作确认**：删除站点、回滚快照、清空源码保存、退出程序改用确认弹窗展示目标与影响（域名 / 快照时间与站点数），支持 Esc 取消与焦点回收；保存类按钮增加提交中禁用态防重复提交。
- **英文模式补全**：后端错误文案增加英文翻译表（约 95 条，含参数化与嵌套消息，覆盖预览、toast、确认弹窗与导入报错），`data-i18n-title` / `data-i18n-aria-label` 支持静态标注，切换语言后同步刷新状态栏、最近操作、高级配置预览与指令速查；指令速查 107 条补充英文分组与说明（`syntax_en.go`），英文界面不再残留中文错误与说明。
- **输入校验与体验**：站点地址自动规范化（去 `http(s)://`、末尾斜杠、全角符号、统一小写；裸 IPv6 补方括号）；域名 / IPv4 / IPv6 / 端口字段级内联报错并聚焦；高级选项数字字段补 `min` / `max` / `step` 并夹取越界值；密码输入限制 72 字节；`#/sites` 形式的 hash 路由保持当前页并支持浏览器后退；站点表单与高级配置加入未保存更改提醒（切页 / 切选项卡 / 切换站点 / 关闭页面）；浅色次要文字对比度提升，toast 与登录错误补充无障碍属性。
- **测试**：新增 `security_hardening_test.go`、`input_ux_guard_test.go`。

## v0.1.0

### Added / 新增
- **HTTPS / TLS 常用设置**：站点新增 `tls_mode`（`auto` / `internal` / `custom`）、`tls_min_version`（1.2 / 1.3）、`tls_cert_file` / `tls_key_file`、`hsts` 字段；生成 `tls internal`、`tls <cert> <key>`、ACME 邮箱 / DNS-01 与 `protocols` 合并块，以及 `Strict-Transport-Security` 响应头；HTTP 站点不输出 TLS / HSTS。站点表单、基础表单与高级选项（新增「HTTPS / TLS 策略」卡片，高级选项增至 20 项）三处可用；IP / localhost 地址会提示并默认切换到内部自签。新增 `TestSiteTLSSettings` 覆盖校验、生成、DNS 合并与镜像回填。
- **多 IP 标签输入与布局优化**：站点的 IP 白名单 / 黑名单改为多值标签输入，支持回车 / 逗号添加、直接粘贴多个 IP 或 CIDR、自动去重、上限 32 项、格式即时提示与逐个移除，三处编辑入口统一；站点表单改为分区块（基础与上游 / 访问控制 / HTTPS 与 TLS），右侧配置预览列改为吸顶并去掉大块留白，负载均衡说明改为左文右图的紧凑布局。
- **站点 IP 访问控制（白名单 / 黑名单）**：站点新增 `ip_allow` / `ip_deny` 字段，生成 Caddy `remote_ip` 匹配器与 `handle` 拦截块（命中返回 403，顺序在反代与 `handle_path` 之前）；白名单非空时仅允许名单内 IP / 网段访问，黑名单始终拒绝；支持单个 IP、IPv4 / IPv6 CIDR，空格或逗号分隔。在站点表单、高级配置「① 基础表单」与「② 高级选项 → 安全认证 → IP 访问控制」三处均可配置，实时预览与 `/adapt` 预检同步支持；新增 `TestSiteIPAccessControl` 覆盖校验、生成顺序与镜像合并。
- **系统托盘与关闭行为（Windows）**：GUI 模式常驻系统托盘（应用图标、左键 / 双击打开控制台、右键菜单「打开控制台 / 启动或停止 Caddy / 退出 EasyCaddyUI」）；关闭控制台窗口不再退出面板，而是留在托盘并弹出气泡提示，Caddy 继续服务；真正退出时按「退出面板时保持 Caddy 运行」决定是否停止托管 Caddy，若会停掉正在服务的 Caddy 先二次确认；面板状态每 3 秒刷新到托盘提示。`--no-gui` 与非 Windows 平台保持原行为。
- **启动端口冲突处理**：端口被占用时不再直接弹出 bind 错误框。先探测 `/api/auth/status` 判断是否为已有 EasyCaddyUI 面板（包括没有单实例锁的旧版本）：命中则记录日志、提示并直接打开已有面板窗口；若是其它程序占用，GUI 模式询问是否改用下一个空闲端口启动，`--no-gui` 输出明确错误并退出。
- **Demo 2 高级配置**：20 项高级选项表单（反代必配 / 路由与静态站 / 安全认证 / TLS 与观测），每项带参数说明、启停开关与等效 Caddyfile + JSON 实时预览；高级配置三层入口（基础表单 / 高级选项 / 手写源码），统一走「静态检查 → `/adapt` 预检 → `/load` 热加载」。
- **静态语法检查与指令速查**：`POST /api/config/check` 离线检查引号、反引号、注释与花括号配对并区分 warning / error，Caddy 运行时叠加 `/adapt` 预检；`GET /api/reference` 内置 107 条指令 / 子指令 / 匹配器 / 占位符说明，前端支持分组与搜索。
- **Demo 3 访问统计**：`GET /api/stats?range=24h|7d|30d` 从 `data/access.log` 及轮转 `.gz` 日志聚合请求量、P95 / 平均延迟、状态段与状态码分布、Top 路径与站点聚合；总览与统计页展示 SVG 趋势图（柱状 + P95 折线）与环形状态码图。
- **日志页**：访问日志（级别 / 关键词 / 行数 / 跟随刷新）与面板审计日志双 Tab，支持 NDJSON / CSV / TXT 导出（`GET /api/logs/export?scope=audit|access&format=`）。
- **证书页**：`GET /api/certs` 扫描 Caddy 存储目录 `certificates/**/*.crt`，展示域名、签发者、到期与剩余天数；`GET /api/certs/export?domain=` 导出 PEM 公钥证书链；提示未匹配到证书的 HTTPS 站点。
- **站点表单补齐**：健康检查间隔、压缩开关、编辑站点、静态 / 重定向站点按类型展示、`POST /api/sites/preview` 实时预览与 `/adapt` 预检。
- **设置项补齐**：关闭面板时保持 Caddy 运行、写入前自动快照（默认开启）、Caddy 存储目录、全局 `metrics { per_host }`（切换时自动重应用配置）。
- **配置快照**：支持手动创建（备注）、记录来源与站点数，回滚前自动生成「回滚前自动快照」。
- **关于页**：居中紧凑布局，默认展示版本号、许可证与开源地址；版本号胶囊可点击，连点 5 次展开「许可与开源依赖」（责任边界、依赖列表与版本识别），不再出现彩蛋或作者署名；Lite 包自动隐藏随附 Caddy 版本。
- **界面重做**：统一 32 / 28px 控件高度与 8px 圆角，去掉渐变背景、彩色提示竖条与 emoji 图标；侧栏新增 Caddy 二进制运行状态灯；关于页、空状态、设置页与站点表单统一视觉语言，中英双语同步（含输入框占位符与按钮提示）。
- **新增文件**：`caddyfile.go`、`stats.go`、`certs.go`、`syntax.go`、`api.go`、`advanced_test.go`、`platform_windows_test.go`。

### Fixed / 修复
- **启动报端口占用**：旧实例（或其它数据目录的面板）占用 `127.0.0.1:8090` 时，新版本会先识别已有面板并打开其控制台，不再弹出 `bind: Only one usage of each socket address` 错误；端口被其他程序占用时可一键改用空闲端口。
- **整机单实例**：由「端口探测」改为系统级互斥体（Windows 命名互斥体 `Global\`，无权限时回退 `Local\`；Unix 文件锁），第二次启动在 GUI 模式打开已有面板窗口、`--no-gui` 模式记录后退出，不再受 `--addr` / `--data-dir` 不同影响；实例状态文件记录当前面板地址与 PID，优雅退出时清理。
- **站点地址支持 IP 与端口**：域名输入框现支持域名、泛域名、`localhost`、IPv4、IPv6 及可选端口（如 `192.168.1.10:8080`、`[::1]:8080`），以 `caddy adapt` 真实预检验证；`SitesFromConfig` 反解析补回自定义监听端口并按 `automatic_https.skip` 还原 HTTP / HTTPS，修复带端口站点刷新或再次保存后端口丢失、被误判为 HTTPS 的问题。
- **负载均衡策略说明**：策略下拉改为「名称 + 标签 + 说明 + 适用场景 + 分流示意图」，与原型保持一致，中英双语。
- **空状态与加载观感**：无站点时高级配置预览、站点列表、总览速览与下拉框显示引导式空状态（禁用保存按钮、隐藏无效对照卡），不再出现大片空白像加载失败。
- **运行状态歧义**：设置页与状态接口明确区分「运行中 · 面板托管 / 外部实例」与「Admin API 已连接 / 未连接」；此前显示的「未运行」是旧版 `v0.1.0` 未识别外部 Caddy 实例所致。
- **界面风格**：统一按钮、输入框、分段控件与下拉框高度及圆角，修复设置页「应用路径 / 保存目录」等小按钮与输入框不齐；移除「安全基线（不可关闭）」等生硬表述。
- **英文界面按钮提示**：`syncThemeLabel` 在切换语言后同步更新深浅色与外观按钮 title；补充存储目录输入框英文占位符。
- **桌面窗口被隐藏**：`HideWindow`（`SW_HIDE`）会隐藏 Edge/Chrome `--app` 的首个窗口，导致面板「启动了却看不见」；桌面窗口与默认浏览器回落改用 `setLaunchWindow`（仅 `CREATE_NO_WINDOW`），控制台子进程继续使用 `setNoWindow`。
- **Edge 更新提示**：桌面窗口启动参数增加 `--disable-background-networking`、`--disable-component-update`，消除部分机器启动时弹出的「无法更新 Microsoft Edge」窗口。
- **Edge 同步提示**：本机登录 Windows Microsoft 账号时，Edge 会在应用配置目录内隐式登录并弹出「正在所有设备上同步浏览数据」；启动参数增加 `--disable-sync` 与 `msImplicitSignin` 等特性开关，配置目录升级为 `gui-profile-v2` 并清理旧目录（旧目录可能残留账号与同步状态）。
- **黑框复现说明**：新版所有子进程均已隐藏控制台；此前复现是因为运行了 `dist/` 中早于无黑窗修复的旧 `v0.0.1` 可执行文件。现已重新打包 `v0.1.0` 并移除旧包。
- **高级选项回读**：`handle_path` 等嵌套 `subroute` 下 `encode`（压缩）回读丢失；现按子树计算并继承父级路由标志，同时避免跨站点串用。
- **英文界面语言切换**：`applyLang()` 调用了不存在的 `renderOverviewTrend`，导致切换语言时抛出异常；已更正为 `drawOverviewTrend`。
- **图表刻度**：Y 轴按 1/2/5×10ⁿ 步长 5 等分，修复 `20 / 13 / 7 / 0` 这类不均刻度。
- **界面细节**：站点速览表窄屏不再换行；源码编辑器行号与文本区等高对齐；站点名称超长省略。

## v0.0.1

### Added / 新增
- Go 单文件后端（仅标准库 + `//go:embed`）：Caddy 启停、Admin API `/adapt` 预检与 `/load` 热加载、快照回滚、上游健康、审计日志导出。
- 内嵌 Web UI：默认液态玻璃、中/英双语、深/浅色；登录页改为品牌分栏布局。
- Windows 无控制台构建（`-H=windowsgui`）并嵌入应用图标与清单，日志写入 `data/easycaddyui.log`。
- 双击自动打开无地址栏桌面窗口（Edge / Chrome `--app`），支持单实例与关闭窗口自动退出；新增「退出程序」。
- 本机默认免密码（与 Caddy Admin API 一致），Web / 非本机监听强制启用登录；写接口保持 CSRF / Origin 校验。
- 参考 Qbird 的 CNB 主仓单向同步 GitHub、GitHub 编译回传 CNB 的发版流程与 CI 配置。
- EasyCaddyUI 蓝色主题品牌图标与横版字标（原创 SVG）。
- 可交互管理面板原型：总览、站点与反代、高级配置（三层编辑器）、访问统计、实时日志、证书与 TLS、配置快照、设置、关于。
- 深色/浅色、中/英双语、扁平/液态玻璃外观切换与偏好记忆。
- 每个配置选项的用途说明与负载均衡请求分流示意图。
- 手写 Caddyfile 的静态语法检查（花括号配对、顶层指令拼写）与 `/adapt` 预检说明。
- 上游节点健康卡片与日志导出入口（NDJSON / CSV / TXT / 轮转 `.gz`）。
- 可拆卸 Caddy 二进制卡片：替换后自动/手动识别 `caddy version` 版本。
- 中英双语 README、Apache-2.0 LICENSE、NOTICE、贡献指南与版本/责任边界说明。

### Fixed / 修复
- 每次点击/轮询状态都会弹出黑色控制台窗口：`caddy version` 探测子进程未设置 `CREATE_NO_WINDOW`（GUI 子系统无控制台，子进程会各自新建控制台）；现已统一隐藏，并按二进制指纹缓存版本与 SHA-256，状态接口不再重复启动子进程。

### Scope / 边界
- Full 包随附官方 Caddy v2.11.9（Apache-2.0，原样分发）；本项目仅负责管理页面，Caddy 主体由上游负责。
