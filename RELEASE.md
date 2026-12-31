# EasyCaddyUI 开发、测试与发版规范

> 参考本项目作者 Qbird（`TamKingsley/Qbird`）的 CNB 主仓 + GitHub 构建回流模式。

## 1. 平台分工

| 平台 | 角色 | 说明 |
|---|---|---|
| **CNB** `https://cnb.cool/TamKingsley/EasyCaddyUI` | **主仓库（唯一真相来源）** | 代码、Issue、PR、Release 下载地址；跑 Go CI（vet / test / build） |
| **GitHub** `https://github.com/TamKingsley/EasyCaddyUI` | **代码单向镜像 + 跨平台编译机** | 由 CNB `.cnb.yml` 的 `tencentcom/git-sync` 单向同步代码与 tag；Actions 编译 Win/Linux/Mac 全平台包并回传 CNB Release |

> CNB 不负责编译 Windows `.exe` 包；所有平台产物统一由 GitHub Actions 编译，不重复构建，保证两端资产字节一致。

## 2. 协作流程（必须走 PR）

1. **本地开发**：从 CNB `main` 拉取，建 `feat/*` / `fix/*` 分支。
2. **本地打包与测试**（合并前必做）：
   ```bash
   go vet ./... && go test ./...
   go build -o dist/easycaddyui.exe .
   ```
   把 `easycaddyui.exe` 与官方 `caddy.exe` 放同目录，双击验证：登录 → 启动 Caddy → 检测版本 → 站点增改删 → `/adapt` 预检 → 快照回滚 → 日志导出。
3. **提 PR 到 CNB `main`**：本地测试通过后以 PR 方式提交，附带测试结果；CNB CI 跑 `go vet` / `go test` / `go build`，审查通过后合并。**不直接推送 main**。
4. **打 tag 触发发版**：合并后在 CNB 打 `v0.1.0` 这类 tag：
   - `.cnb.yml` 的 `tag_push` 把 tag 单向同步到 GitHub；
   - 同时在 CNB 创建空的 **Pre-release**（`git:release`，`preRelease: true`），等待 GitHub 回传资产。
5. **GitHub 构建并回传**：
   - `.github/workflows/release.yml` 等 CI 通过；
   - 下载官方 Caddy 并核对 `caddy_<ver>_checksums.txt`；
   - 编译 6 个平台组合，产出 Full / Lite 包与 `SHA256SUMS`；
   - 发 GitHub Pre-release → `scripts/mirror-cnb-release.mjs` 校验 SHA256 后把同一批资产上传到 CNB Release，并同步发布说明。

## 3. 产物命名规范

- **Full 包**（含官方 Caddy 二进制，文件名必须带 Caddy 版本）：
  ```
  EasyCaddyUI-Full-v0.1.0-caddy-v2.11.9-windows-amd64.zip
  EasyCaddyUI-Full-v0.1.0-caddy-v2.11.9-darwin-arm64.zip
  ```
- **Lite 包**（仅 GUI，不含 Caddy）：
  ```
  EasyCaddyUI-Lite-v0.1.0-windows-amd64.zip
  ```
- **校验清单**：`SHA256SUMS`

Full 包内附 EasyCaddyUI 的 `LICENSE` / `NOTICE` 与上游 Caddy 的 `LICENSE.caddy`（Caddy 官方包仅提供 LICENSE，无 NOTICE）。

## 4. Release 说明（中英文对照）

每个版本的正文由 `scripts/generate-release-notes.mjs` 生成，并自动同步到 GitHub 与 CNB Release：

- **按版本维护源稿**：在 `RELEASE_NOTES.md` 中新增一段 `## vX.Y.Z`，按「中文 · 改进与新增能力 / English · Improvements & New Capabilities」对照撰写；首版 `v0.1.0` 以「特色与能力 / Highlights & Capabilities」为主。重点写用户可感知的改进与能力，不写开发过程性内容。
- **缺省回退**：若某版本未写源稿，脚本自动用 `git log <上一 tag>..<当前 tag>` 生成双语变更列表，不会漏发说明。
- **公共信息自动拼接**：Full / Lite 包说明（含官方 Caddy 版本与 `LICENSE.caddy`）、支持平台、`SHA256SUMS` 校验方式、责任边界、预发布标记与两端仓库链接。
- 本地预览：`TAG=v0.1.0 CADDY_VERSION=v2.11.9 node scripts/generate-release-notes.mjs`，产物为 `release-notes.md`（已加入 `.gitignore`）。
- **回填已有版本说明**：修改 `RELEASE_NOTES.md` 并合并到 `main` 后，在 GitHub Actions 运行 `Update release notes`，填入 tag（如 `v0.1.0`），即可一键同步刷新 GitHub 与 CNB 两端 Release 正文，无需重新构建资产。

## 5. 所需密钥配置

| 位置 | 名称 | 用途 |
|---|---|---|
| CNB 密钥仓库（如 `TamKingsley/qbird-secrets` 的 `github.yml`） | `GIT_USERNAME`、`GIT_ACCESS_TOKEN` | CNB → GitHub 单向同步代码与 tag |
| GitHub Actions Secrets | `CNB_TOKEN`（`repo-release:rw`）、`CNB_REPO`（`TamKingsley/EasyCaddyUI`） | 把 GitHub 构建产物回传到 CNB Release |

未配置 `CNB_TOKEN` 时，资产回传步骤会跳过，不影响 GitHub Release 发布；CNB 同步失败也不会回滚 GitHub 已发布内容。
