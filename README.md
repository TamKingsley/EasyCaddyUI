# EasyCaddyUI

> A modern management UI for a replaceable Caddy binary · [中文](README.zh-CN.md)

[![version](https://img.shields.io/badge/version-v0.1.1-1f6feb)](https://github.com/TamKingsley/EasyCaddyUI/releases/tag/v0.1.1)
[![Go](https://img.shields.io/badge/Go-1.24%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Caddy](https://img.shields.io/badge/Caddy-v2.11.9-1F9CFF)](https://github.com/caddyserver/caddy)
[![license](https://img.shields.io/badge/license-Apache--2.0-2EA44F?logo=apache&logoColor=white)](LICENSE)
[![platform](https://img.shields.io/badge/platform-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey)](https://github.com/TamKingsley/EasyCaddyUI/releases/tag/v0.1.1)
[![PRs welcome](https://img.shields.io/badge/PRs-welcome-orange)](CONTRIBUTING.md)

| Repository | URL |
|---|---|
| GitHub (mirror & cross-platform builds) | https://github.com/TamKingsley/EasyCaddyUI |
| CNB (primary repository) | https://cnb.cool/TamKingsley/EasyCaddyUI |

---

## What is this project

EasyCaddyUI is a **graphical management UI for Caddy**. It is neither a fork of Caddy nor a rewrite of the proxy core.

- **All underlying work is done by Caddy**: HTTP/HTTPS, automatic certificates (ACME / CertMagic), reverse proxying, load balancing, logging and metrics are all performed by the official `caddy` binary.
- **This project only covers the management layer**: turning common settings into forms and advanced options, supporting hand-written Caddyfile / native JSON, reading, validating and hot-loading configuration via the Caddy Admin API (`127.0.0.1:2019`), plus start/stop control, upstream health, access statistics, log export, config snapshots and certificate status.
- **Replaceable by design**: the Full bundle simply ships the official `caddy` binary next to the GUI. EasyCaddyUI never modifies or recompiles Caddy's source; you can overwrite that file with any newer official Caddy release and the UI detects its version and SHA-256 automatically. The Lite bundle contains only the GUI and lets you point to your own Caddy binary.

## Highlights

- **What-you-see-is-what-you-get site editing**: a sectioned form with a sticky Caddyfile preview and live `/adapt` preflight; reverse proxy / static site / redirect, domains, wildcards, `localhost`, IPv4 / IPv6 and custom ports; load-balancing policies with visual diagrams, health checks and upstream health.
- **IP access control & HTTPS / TLS**: tag-style allowlist / blocklist — press Enter or comma to add, paste multiple IPs / CIDRs at once (up to 32), with instant format validation; certificate modes cover automatic ACME, internal CA (for IP / LAN) and custom certificate files, plus minimum TLS version and HSTS.
- **Three configuration tiers**: ① basic form ② 20 advanced options (proxy essentials / routing & static / security & auth / TLS & observability, each with parameter notes and equivalent config) ③ raw Caddyfile / native JSON; all go through static syntax check → `/adapt` preflight → `/load` hot reload. Snapshots support automatic, manual and pre-restore backups.
- **Observability & troubleshooting**: access stats (24h / 7d / 30d: P95, status classes, top paths, per-site aggregation, rotated `.gz` logs included), Logs (access + audit tabs with filters, search and NDJSON · CSV · TXT export), Certificates (scans Caddy storage, days left, exports PEM certificate chain only).
- **Desktop experience (Windows)**: machine-wide single instance with no black console window; closing the window minimizes to the system tray and keeps Caddy serving, while the tray menu opens the console, starts/stops Caddy or quits; port conflicts either detect an existing panel or pick the next free port; whether quitting stops the panel-managed Caddy is configurable.
- **Lightweight & bilingual**: Go standard-library single-file backend with `//go:embed` Web UI, zero third-party runtime dependencies, cross-compiled for Windows / Linux / macOS; liquid glass look by default, ZH / EN bilingual, dark / light themes — every UI string switches.

## Screenshots

| Overview | Sites & Proxy |
|---|---|
| ![Overview](docs/screenshots/overview-en.png) | ![Sites & Proxy](docs/screenshots/sites-en.png) |
| **Site form: IP access control, HTTPS / TLS & live preview** | **Advanced configuration · 20 options** |
| ![Site form](docs/screenshots/site-form-en.png) | ![Advanced configuration](docs/screenshots/advanced-en.png) |
| **Access stats** | |
| ![Access stats](docs/screenshots/stats-en.png) | |

## Scope and boundary with Caddy

| Component | Maintained by | Notes |
|---|---|---|
| Caddy core (HTTP/TLS/ACME/proxy/logs/metrics) | Upstream [caddyserver/caddy](https://github.com/caddyserver/caddy) | The Full bundle ships **official Caddy v2.11.9** (Apache-2.0) unmodified, with upstream `LICENSE` included |
| EasyCaddyUI management UI & backend | This project | Single Go binary with embedded Web UI, Apache-2.0 |
| Automatic certificate issuance & renewal | Caddy's built-in CertMagic | This project only displays status and provides export helpers |

> **Trademark notice**: `Caddy®` is a registered trademark of Stack Holdings GmbH. EasyCaddyUI is an independent community project, **not affiliated with or endorsed by the Caddy project**, and does not use the official logo.

## Quick start (Windows)

1. Extract the Full package and double-click `easycaddyui.exe` (no black console window, app icon included);
2. A chromeless desktop window opens automatically (Edge / Chrome `--app` mode) together with the local panel at `http://127.0.0.1:8090`;
3. Click **Start** to launch the bundled official Caddy, then add sites or edit advanced config for hot reloading;
4. Closing the window minimizes to the system tray and Caddy keeps serving; right-click the tray icon and choose **Quit app** to exit. By default this also stops the Caddy process started by the panel — toggle *Keep Caddy running on exit* in Settings if you prefer otherwise.

### Authentication and security model

Caddy's own Admin API listens on `127.0.0.1:2019` only and has no password concept. EasyCaddyUI follows the same model by default:

| How it runs | Password | Notes |
|---|---|---|
| Double-click / `--mode local` (default 127.0.0.1) | **Not required** | Loopback only; write APIs still enforce CSRF and Origin checks |
| `--mode web` (remote / reverse proxy) or non-loopback listen | **Required** | If `--password` is omitted, a random password is generated and written to `data/easycaddyui.log` |
| `--auth on` | Required | Forces login even on localhost |

Useful flags: `--no-gui` (web service only), `--addr`, `--data-dir`, `--caddy-path`, `--auth auto|on|off`, `--password`, `--allowed-hosts`.

If the panel stays on `127.0.0.1` behind a reverse proxy, allow the public Host explicitly with `--allowed-hosts panel.example.com` (comma-separated, supports `*.example.com` and `*`; env `EASYCADDYUI_ALLOWED_HOSTS` also works). Non-loopback listens such as `0.0.0.0` / `:8090` accept LAN IP and domain Hosts by default.

### Repository layout

```
main.go / server.go / api.go / store.go / caddy.go      ← Go backend (process control, Admin API, snapshots, logs)
caddyfile.go / stats.go / certs.go / syntax.go          ← advanced option generation & read-back, access stats, certificates, syntax check
platform_*.go / instance*.go / startup.go / tray_*.go   ← console-less build, desktop window, single instance, port conflicts, system tray
web/                                                    ← embedded Web UI (liquid glass default · ZH/EN · dark/light)
docs/screenshots/                                       ← ZH / EN interface screenshots
assets/app.ico                                          ← app icon (embedded into the Windows exe resource)
RELEASE.md                                              ← release process
```

## License: why Apache-2.0 for the management UI

The management UI and backend are licensed under **Apache-2.0**, matching Caddy's license:

- Commercial use, modification, closed-source redistribution and patent grant are permitted;
- When distributing a **Full bundle** containing the Caddy binary, you must include Caddy's `LICENSE`, state any modifications (this project makes none to the Caddy binary), and preserve copyright and trademark notices;
- The `Caddy®` trademark may not be used to imply official affiliation.

See [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Contributors

- **TamKingsley** — Creator and main contributor ([GitHub](https://github.com/TamKingsley) · [CNB](https://cnb.cool/TamKingsley))
- Community contributions are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md). Contributors are listed in the credits.

## Open-source credits

| Project | Use | License | Link |
|---|---|---|---|
| **Caddy** (v2.11.9) | Underlying web server / reverse proxy / automatic HTTPS (official binary bundled in Full) | Apache-2.0 | https://github.com/caddyserver/caddy |
| **CertMagic** | Caddy's built-in ACME certificate automation | Apache-2.0 | https://github.com/caddyserver/certmagic |
| **Caddyfile documentation** | Reference for completion dictionary and option descriptions (docs only, no code copied) | Apache-2.0 | https://caddyserver.com/docs/caddyfile |

The `assets/easycaddyui-*.svg` icon and wordmark are original designs of this project.
