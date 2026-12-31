#!/usr/bin/env node
// Build bilingual Release notes from RELEASE_NOTES.md + shared package/verification footer.
// Used by .github/workflows/release.yml and can be run locally for patching an existing Release:
//   TAG=v0.1.0 CADDY_VERSION=v2.11.9 node scripts/generate-release-notes.mjs

import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";

const tag = (process.env.TAG ?? process.env.GITHUB_REF_NAME ?? "").trim();
const caddyVersion = (process.env.CADDY_VERSION ?? "v2.11.9").trim();
const sourceFile = process.env.RELEASE_NOTES_SOURCE ?? "RELEASE_NOTES.md";
const outputFile = process.env.OUTPUT_FILE ?? "release-notes.md";

function fail(message) {
  console.error(`[release-notes] ${message}`);
  process.exit(1);
}

if (!/^v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$/.test(tag)) {
  fail(`TAG is missing or invalid: "${tag}"`);
}

function extractSection(text, wantedTag) {
  const lines = text.split(/\r?\n/);
  let start = -1;
  for (let i = 0; i < lines.length; i += 1) {
    const m = lines[i].match(/^##\s+(\S+)/);
    if (m && m[1] === wantedTag) {
      start = i;
      break;
    }
  }
  if (start < 0) return null;
  let end = lines.length;
  for (let i = start + 1; i < lines.length; i += 1) {
    if (/^##\s+\S/.test(lines[i])) {
      end = i;
      break;
    }
  }
  return lines
    .slice(start + 1, end)
    .join("\n")
    .replace(/<!--[\s\S]*?-->/g, "")
    .trim();
}

function git(args) {
  return execFileSync("git", args, { encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] });
}

function commitsSinceTag(wantedTag) {
  try {
    const tags = git(["tag", "--sort=-version:refname"])
      .split(/\r?\n/)
      .map((t) => t.trim())
      .filter(Boolean);
    const index = tags.indexOf(wantedTag);
    const previous = index >= 0 ? tags.slice(index + 1).find((t) => {
      try {
        git(["merge-base", "--is-ancestor", t, wantedTag]);
        return true;
      } catch {
        return false;
      }
    }) : undefined;
    const range = previous ? `${previous}..${wantedTag}` : wantedTag;
    const subjects = [...new Set(
      git(["log", "--no-merges", "--pretty=format:%s", range])
        .split(/\r?\n/)
        .map((s) => s.trim())
        .filter(Boolean),
    )].slice(0, 40);
    return { previous, subjects };
  } catch {
    return { previous: undefined, subjects: [] };
  }
}

let curated;
try {
  curated = extractSection(readFileSync(resolve(sourceFile), "utf8"), tag);
} catch {
  fail(`cannot read ${sourceFile}`);
}

let body;
if (curated) {
  body = curated;
} else {
  const { previous, subjects } = commitsSinceTag(tag);
  const scope = previous ? `${previous}..${tag}` : `up to ${tag}`;
  const list = subjects.length
    ? subjects.map((s) => `- ${s}`).join("\n")
    : "- See commit history / 详见提交记录";
  body = [
    `### 中文 · 改进与新增能力（自动提取自 ${scope}）`,
    "",
    list,
    "",
    `### English · Improvements & New Capabilities (auto-generated from ${scope})`,
    "",
    list,
  ].join("\n");
  console.log(`[release-notes] no curated section for ${tag}, generated from git log (${subjects.length} commits)`);
}

const footer = `---

## 下载与校验 / Downloads & Verification

| 包 / Package | 内容 / Contents |
|---|---|
| **Full** \`EasyCaddyUI-Full-${tag}-caddy-${caddyVersion}-<os>-<arch>.zip\` | 面板 + 未修改的官方 Caddy ${caddyVersion}（Apache-2.0，附 \`LICENSE.caddy\`） / GUI + unmodified official Caddy ${caddyVersion} (Apache-2.0, with \`LICENSE.caddy\`) |
| **Lite** \`EasyCaddyUI-Lite-${tag}-<os>-<arch>.zip\` | 仅面板，需自备 Caddy / GUI only, bring your own Caddy |

- **平台 / Platforms**：Windows · Linux · macOS（amd64 / arm64）
- **校验 / Verify**：\`sha256sum -c SHA256SUMS\`；Windows PowerShell 可用 \`Get-FileHash <文件> -Algorithm SHA256\` 与 \`SHA256SUMS\` 比对 / compare with \`SHA256SUMS\`.
- **责任边界 / Scope**：Caddy 主体（HTTP/TLS/ACME/反代/日志/指标）由上游 [caddyserver/caddy](https://github.com/caddyserver/caddy) 维护；EasyCaddyUI 仅提供管理界面，Full 包中的官方 Caddy 二进制可拆卸替换，面板会自动识别其版本与 SHA-256。 / Caddy core is maintained upstream by caddyserver/caddy; EasyCaddyUI only provides the management UI, and the bundled official Caddy binary is replaceable with automatic version / SHA-256 detection.
- **预发布 / Pre-release**：当前为预发布版本，欢迎反馈与测试 / This is a pre-release; feedback and testing are welcome.
- **仓库 / Repositories**：[CNB（主仓 / primary）](https://cnb.cool/TamKingsley/EasyCaddyUI) · [GitHub（镜像与跨平台构建 / mirror & builds）](https://github.com/TamKingsley/EasyCaddyUI)
- **许可 / License**：[Apache-2.0](LICENSE)`;

const notes = `# EasyCaddyUI ${tag} · ${tag === "v0.1.0" ? "首个版本 / First Release" : "更新日志 / Release Notes"}

> 中文 / English bilingual release notes · Pre-release

${body}

${footer}
`;

writeFileSync(resolve(outputFile), notes, "utf8");
console.log(`[release-notes] wrote ${outputFile} for ${tag} (${notes.length} chars)`);
