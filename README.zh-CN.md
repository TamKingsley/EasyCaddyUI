# EasyCaddyUI

> 可拆卸 Caddy 的现代图形化管理面板 · [English](README.md)

[![version](https://img.shields.io/badge/version-v0.1.0-1f6feb)](https://cnb.cool/TamKingsley/EasyCaddyUI/-/releases/tag/v0.1.0)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Caddy](https://img.shields.io/badge/Caddy-v2.11.9-1F9CFF)](https://github.com/caddyserver/caddy)
[![license](https://img.shields.io/badge/license-Apache--2.0-2EA44F?logo=apache&logoColor=white)](LICENSE)
[![platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)](https://cnb.cool/TamKingsley/EasyCaddyUI/-/releases/tag/v0.1.0)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-orange)](CONTRIBUTING.md)

| 开源地址 | 链接 |
|---|---|
| CNB（主仓库） | https://cnb.cool/TamKingsley/EasyCaddyUI |
| GitHub（镜像与跨平台构建） | https://github.com/TamKingsley/EasyCaddyUI |

---

## 这个项目是什么

EasyCaddyUI 是 **Caddy 的图形化管理页面**，不是 Caddy 的分支，也不是代理核心的重写。

- **底层实现全部是 Caddy**：HTTP/HTTPS、自动证书（ACME / CertMagic）、反向代理、负载均衡、日志、指标，均由官方 `caddy` 二进制完成。
- **本项目只负责管理层面**：把常用配置做成表单与高级选项，支持手写 Caddyfile / 原生 JSON，通过 Caddy Admin API（`127.0.0.1:2019`）读取、预检与热加载配置，并提供启停、上游健康、访问统计、日志导出、配置快照与证书状态查看。
- **可拆卸替换**：Full 包只把官方 `caddy` 二进制放在同目录，EasyCaddyUI 不修改、不重新编译 Caddy 源码；你可以随时下载新版官方 Caddy 覆盖该文件，界面会自动识别其版本与 SHA-256。Lite 包不含 Caddy，需要自行指定路径。

## 特色功能

- **站点配置所见即所得**：分区块表单 + 右侧配置预览吸顶，输入即生成 Caddyfile 并通过 `/adapt` 预检；支持反向代理 / 静态站点 / 重定向，域名、泛域名、`localhost`、IPv4 / IPv6 与自定义端口；负载均衡策略附说明与示意图，含健康检查与上游健康。
- **IP 访问控制与 HTTPS / TLS**：标签式白名单 / 黑名单，回车或逗号添加、可一次粘贴多个 IP / CIDR（最多 32 项），实时标出非法格式；证书方式支持自动 ACME、内部自签（适合 IP / 内网）、自定义证书，并可设置最低 TLS 版本与 HSTS。
- **三层配置入口**：① 基础表单 ② 20 项高级选项（反代必配 / 路由与静态站 / 安全认证 / TLS 与观测，每项带参数说明与等效配置）③ 手写源码（Caddyfile / 原生 JSON）；均走静态语法检查 → `/adapt` 预检 → `/load` 热加载。配置快照支持自动、手动与回滚前备份。
- **观测与排障**：访问统计（24h / 7d / 30d，P95、状态码分布、Top 路径、站点聚合，含轮转 `.gz` 日志）、日志（访问 + 审计双标签，筛选 / 搜索 / 导出 NDJSON · CSV · TXT）、证书（扫描 Caddy 存储、剩余天数、导出 PEM 公钥证书链）。
- **桌面体验（Windows）**：整机单实例，无黑色控制台窗口；关闭控制台窗口最小化到系统托盘并保持 Caddy 服务，右键可打开控制台 / 启停 Caddy / 退出；端口冲突自动识别已有面板或改用空闲端口；退出时是否停止面板托管的 Caddy 可在设置中切换。
- **轻量与双语**：Go 标准库单文件后端 + `//go:embed` 内嵌 Web UI，零第三方运行时依赖，提供 Windows / Linux / macOS 多平台构建；默认液态玻璃外观，中 / 英双语、深 / 浅色，全部界面文案支持切换。

## 界面预览

| 总览 | 站点与反代 |
|---|---|
| ![总览](docs/screenshots/overview-zh.png) | ![站点与反代](docs/screenshots/sites-zh.png) |
| **站点表单：IP 访问控制、HTTPS / TLS 与实时预览** | **高级配置 · 20 项** |
| ![站点表单](docs/screenshots/site-form-zh.png) | ![高级配置](docs/screenshots/advanced-zh.png) |
| **访问统计** | |
| ![访问统计](docs/screenshots/stats-zh.png) | |

## 与 Caddy 的关系与边界

| 部分 | 归属 | 说明 |
|---|---|---|
| Caddy 主体（HTTP/TLS/ACME/反代/日志/指标） | [caddyserver/caddy](https://github.com/caddyserver/caddy) 上游负责 | Full 合并包随附 **官方 Caddy v2.11.9**（Apache-2.0），原样分发，附上游 `LICENSE` |
| EasyCaddyUI 管理页面与后端 | 本项目负责 | Go 单文件后端 + 内嵌 Web UI，Apache-2.0 |
| 证书自动签发与续订 | Caddy 内置 CertMagic | 本项目仅展示状态与提供导出入口 |

> **商标声明**：`Caddy®` 是 Stack Holdings GmbH 的注册商标。EasyCaddyUI 是独立社区项目，**与 Caddy 官方无关**，未获官方背书，也不使用官方 Logo。

## 快速开始（Windows）

1. 解压 Full 包，双击 `easycaddyui.exe`（无黑色控制台窗口，带应用图标）；
2. 自动弹出无地址栏的桌面窗口（Edge / Chrome `--app` 模式），同时启动内置面板服务 `http://127.0.0.1:8090`；
3. 点击「启动」拉起同目录官方 Caddy，新增站点或编辑高级配置即可热加载；
4. 关闭桌面窗口会最小化到系统托盘，Caddy 继续对外服务；右键托盘图标可「退出程序」，默认会一并停止由面板启动的 Caddy（可在设置中改为「退出面板时保持 Caddy 运行」）。

### 登录验证与安全模型

Caddy 自带的 Admin API 默认只监听 `127.0.0.1:2019`，本身没有密码概念。EasyCaddyUI 默认沿用同样的模型：

| 运行方式 | 登录密码 | 说明 |
|---|---|---|
| 双击启动 / `--mode local`（默认 127.0.0.1） | **不需要** | 仅本机回环可访问；写接口仍校验 CSRF 与 Origin |
| `--mode web`（远程/反代）或监听非回环地址 | **必须** | 未指定 `--password` 时自动生成随机密码，写入 `data/easycaddyui.log` |
| `--auth on` | 必须 | 即使是本机也强制登录 |

常用参数：`--no-gui`（不弹桌面窗口，仅作为 Web 服务）、`--addr`、`--data-dir`、`--caddy-path`、`--auth auto|on|off`、`--password`、`--allowed-hosts`。

反代部署时若面板仍监听 `127.0.0.1`，浏览器经域名访问会携带该域名 Host：请用 `--allowed-hosts panel.example.com`（支持逗号分隔、`*.example.com`、`*`，也可设环境变量 `EASYCADDYUI_ALLOWED_HOSTS`）显式放行；监听 `0.0.0.0` / `:8090` 等非回环地址时默认不再拦截局域网 IP / 域名 Host。

### 目录结构

```
main.go / server.go / api.go / store.go / caddy.go      ← Go 后端（启停、Admin API、快照、日志）
caddyfile.go / stats.go / certs.go / syntax.go          ← 高级选项生成与回读、访问统计、证书、语法检查
platform_*.go / instance*.go / startup.go / tray_*.go   ← 无控制台构建、桌面窗口、单实例、端口冲突处理、系统托盘
web/                                                    ← 内嵌 Web UI（默认液态玻璃 · 中/英 · 深/浅色）
docs/screenshots/                                       ← 中 / 英界面截图
assets/app.ico                                          ← 应用图标（已嵌入 Windows exe 资源）
RELEASE.md                                              ← 发版流程
```

## 许可证说明（为什么管理页面用 Apache-2.0）

本项目管理页面与后端代码采用 **Apache-2.0**，与 Caddy 的许可证一致，因此：

- 允许商用、修改、闭源再分发、专利授权；
- 分发包含 Caddy 二进制的 **Full 包** 时，必须同时附带 Caddy 的 `LICENSE`，说明你做了哪些修改（本项目对 Caddy 二进制本身无修改），并保留版权与商标声明；
- 不得使用 `Caddy®` 商标暗示官方关联。

详见 [LICENSE](LICENSE) 与 [NOTICE](NOTICE)。

## 贡献者

- **TamKingsley** — 项目发起人与主要贡献者（[GitHub](https://github.com/TamKingsley) · [CNB](https://cnb.cool/TamKingsley)）
- 欢迎社区贡献，详见 [CONTRIBUTING.md](CONTRIBUTING.md)，贡献者将列入致谢名单。

## 引用的开源项目与致谢

| 项目 | 用途 | 许可证 | 链接 |
|---|---|---|---|
| **Caddy** (v2.11.9) | 底层 Web 服务器 / 反向代理 / 自动 HTTPS（Full 包随附官方二进制） | Apache-2.0 | https://github.com/caddyserver/caddy |
| **CertMagic** | Caddy 内置的 ACME 证书自动化引擎 | Apache-2.0 | https://github.com/caddyserver/certmagic |
| **Caddyfile 指令文档** | 补全字典与选项说明的语法依据（仅参考文档，未复制代码） | Apache-2.0 | https://caddyserver.com/docs/caddyfile |

项目图标与字标 `assets/easycaddyui-*.svg` 为本项目原创设计。
