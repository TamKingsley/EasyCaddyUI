# EasyCaddyUI

> A modern management UI for a replaceable Caddy binary · [中文](README.zh-CN.md)

**Version:** `v0.1.0` · **License:** [Apache-2.0](LICENSE)
**Author & Main Contributor:** [TamKingsley](https://github.com/TamKingsley)

| Repository | URL |
|---|---|
| GitHub | https://github.com/TamKingsley/EasyCaddyUI |
| CNB | https://cnb.cool/TamKingsley/EasyCaddyUI |

---

## What is this project

EasyCaddyUI is a **graphical management UI for Caddy**. It is neither a fork of Caddy nor a rewrite of the proxy core.

- **All underlying work is done by Caddy**: HTTP/HTTPS, automatic certificates (ACME / CertMagic), reverse proxying, load balancing, logging and metrics are all performed by the official `caddy` binary.
- **This project only covers the management layer**: turning common settings into forms and advanced options, supporting hand-written Caddyfile / native JSON, reading, validating and hot-loading configuration via the Caddy Admin API (`127.0.0.1:2019`), plus start/stop control, upstream health, access statistics, log export, config snapshots and certificate status.
- **Replaceable by design**: the Full bundle simply ships the official `caddy` binary next to the GUI. EasyCaddyUI never modifies or recompiles Caddy's source; you can overwrite that file with any newer official Caddy release and the UI detects its version automatically. The Lite bundle contains only the GUI and lets you point to your own Caddy binary.

## Scope and boundary with Caddy

| Component | Maintained by | Notes |
|---|---|---|
| Caddy core (HTTP/TLS/ACME/proxy/logs/metrics) | Upstream [caddyserver/caddy](https://github.com/caddyserver/caddy) | The Full bundle ships **official Caddy v2.11.9** (Apache-2.0) unmodified, with upstream `LICENSE` included |
| EasyCaddyUI management UI & backend | This project | Single Go binary with embedded Web UI, Apache-2.0 |
| Automatic certificate issuance & renewal | Caddy's built-in CertMagic | This project only displays status and provides export helpers |

> **Trademark notice**: `Caddy®` is a registered trademark of Stack Holdings GmbH. EasyCaddyUI is an independent community project, **not affiliated with or endorsed by the Caddy project**, and does not use the official logo.

## License: why Apache-2.0 for the management UI

The management UI and backend are licensed under **Apache-2.0**, matching Caddy's license:

- Commercial use, modification, closed-source redistribution and patent grant are permitted;
- When distributing a **Full bundle** containing the Caddy binary, you must include Caddy's `LICENSE`, state any modifications (this project makes none to the Caddy binary), and preserve copyright and trademark notices;
- The `Caddy®` trademark may not be used to imply official affiliation.

See [LICENSE](LICENSE) and [NOTICE](NOTICE).

## Current status

**v0.1.0 ships Demo 1 + Demo 2 + Demo 3**: a single-file Go backend (standard library only, with the Web UI embedded via `//go:embed`), cross-compiled for Windows / Linux / macOS.

- **Workspace**: Overview (KPIs, request trend, status-code distribution, site overview, upstream health, recent activity) and Sites & Proxy (basic form with live preview; reverse proxy / static site / redirect; domain or IP targets; tag-style allowlist / blocklist for multiple IPs / CIDRs; common HTTPS / TLS settings: automatic ACME, internal CA (for IP / LAN), custom certificates, minimum TLS version and HSTS)
- **Observability**: Access stats (24h / 7d / 30d: P95, status classes, top paths, per-site aggregation, rotated `.gz` logs included), Logs (access + audit tabs with filters, search and NDJSON · CSV · TXT export), Certificates (scans Caddy storage, days left, exports PEM certificate chain only)
- **Configuration**: Advanced config in three tiers (basic form, 20 advanced options, raw source with static syntax check + `/adapt` preflight + directive cheat sheet), Snapshots (auto / manual / pre-restore)
- **System**: Windows system tray (closing the console window minimizes to tray and keeps Caddy serving; right-click to open console / start or stop Caddy / quit with confirmation), port-conflict handling (detects an existing panel or offers the next free port), Settings (keep Caddy running on exit, auto snapshot, per-host metrics, Caddy storage dir, replace binary) and About (minimal by default; click the version number 5 times to reveal license and open-source dependencies)
- Sectioned site form with a sticky config preview; liquid glass look by default, ZH / EN bilingual, dark / light themes — every UI string switches

```
main.go / server.go / api.go / store.go / caddy.go      ← Go backend (process control, Admin API, snapshots, logs)
caddyfile.go / stats.go / certs.go / syntax.go          ← advanced option generation & read-back, access stats, certificates, syntax check
platform_*.go                                           ← console-less build, desktop window, single instance (setNoWindow / setLaunchWindow)
web/                                                    ← embedded Web UI (liquid glass default · ZH/EN · dark/light)
assets/app.ico                                          ← app icon (embedded into the Windows exe resource)
PRD.md / RELEASE.md                                     ← product requirements and release process
```

### Quick start (Windows)

1. Extract the Full package and double-click `easycaddyui.exe` (no black console window, app icon included);
2. A chromeless desktop window opens automatically (Edge / Chrome `--app` mode) together with the local panel at `http://127.0.0.1:8090`;
3. Click **Start** to launch the bundled official Caddy, then add sites or edit advanced config for hot reloading;
4. Closing the window (or clicking **Quit app**) stops the Caddy process started by the panel and exits.

### Authentication and security model

Caddy's own Admin API listens on `127.0.0.1:2019` only and has no password concept. EasyCaddyUI follows the same model by default:

| How it runs | Password | Notes |
|---|---|---|
| Double-click / `--mode local` (default 127.0.0.1) | **Not required** | Loopback only; write APIs still enforce CSRF and Origin checks |
| `--mode web` (remote / reverse proxy) or non-loopback listen | **Required** | If `--password` is omitted, a random password is generated and written to `data/easycaddyui.log` |
| `--auth on` | Required | Forces login even on localhost |

Useful flags: `--no-gui` (web service only), `--addr`, `--data-dir`, `--caddy-path`, `--auth auto|on|off`, `--password`.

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
