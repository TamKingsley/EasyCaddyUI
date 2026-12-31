#!/usr/bin/env node
// Patch the description of an existing CNB Release from the generated release-notes.md.
// Requires CNB_TOKEN (repo-release:rw), CNB_REPO ("TamKingsley/EasyCaddyUI"), RELEASE_TAG.

import { readFile } from "node:fs/promises";
import { resolve } from "node:path";

const API = "https://api.cnb.cool";
const headers = {
  Accept: "application/vnd.cnb.api+json",
  Authorization: `Bearer ${process.env.CNB_TOKEN}`,
  "Content-Type": "application/json",
};
const repo = process.env.CNB_REPO ?? "TamKingsley/EasyCaddyUI";
const tag = process.env.RELEASE_TAG;
const notesFile = process.env.RELEASE_NOTES_FILE ?? "release-notes.md";

if (!process.env.CNB_TOKEN || !tag) {
  console.error("[patch-cnb-notes] CNB_TOKEN and RELEASE_TAG are required");
  process.exit(1);
}

const unwrap = (data) => (data && typeof data === "object" && "data" in data ? data.data : data);
async function request(method, path, body) {
  const response = await fetch(`${API}${path}`, {
    method,
    headers,
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  });
  const text = await response.text();
  if (!response.ok) throw new Error(`${method} ${path} -> ${response.status}: ${text}`);
  return text ? JSON.parse(text) : null;
}

const notes = (await readFile(resolve(notesFile), "utf8")).trim();
const release = unwrap(await request("GET", `/${repo}/-/releases/tags/${encodeURIComponent(tag)}`));
if (!release?.id) throw new Error(`release ${tag} not found on CNB`);
await request("PATCH", `/${repo}/-/releases/${release.id}`, { body: notes });
console.log(`[patch-cnb-notes] updated CNB release ${tag} description`);
