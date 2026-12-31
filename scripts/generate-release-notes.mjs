#!/usr/bin/env node
// Build bilingual Release notes from RELEASE_NOTES.md + shared package/verification footer.
// Used by .github/workflows/release.yml and can be run locally for patching an existing Release:
//   TAG=v0.1.0 CADDY_VERSION=v2.11.9 node scripts/generate-release-notes.mjs

import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";

const tag = (process.env.TAG ?? process.env.GITHUB_REF_NAME ?? "").trim();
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
    "### 中文 · 改进与新增能力",
    "",
    list,
    "",
    "### English · Improvements & New Capabilities",
    "",
    list,
  ].join("\n");
  console.log(`[release-notes] no curated section for ${tag}, generated from git log (${subjects.length} commits)`);
}

const notes = `# EasyCaddyUI ${tag} · ${tag === "v0.1.0" ? "首个版本 / First Release" : "版本说明 / Release Notes"}

> 预发布版本 / Pre-release

${body}
`;

writeFileSync(resolve(outputFile), notes, "utf8");
console.log(`[release-notes] wrote ${outputFile} for ${tag} (${notes.length} chars)`);
