#!/usr/bin/env node
// eskystudio — official CLI for the Esky Studio public API (eskystudio.space).
// Dependency-free: talks to the documented REST API over fetch only.
//
// Usage:
//   eskystudio overview
//   eskystudio page /about
//   eskystudio blog "agent readiness" [--limit 5]
//   eskystudio work
//   eskystudio company
//   eskystudio health
//   eskystudio openapi
//   eskystudio --help
//   eskystudio --version

import process from "node:process";

const BASE = process.env.ESKYSTUDIO_API ?? "https://eskystudio.space/api";

const USAGE = `eskystudio — official CLI for the Esky Studio API

Usage:
  eskystudio overview              Studio overview (services, work, contact)
  eskystudio page <path>           Page reference (e.g. /about)
  eskystudio blog <query> [n]      Search blog posts (default 5)
  eskystudio work                  List case studies
  eskystudio company               Structured company information
  eskystudio health                Health check
  eskystudio openapi               Print the OpenAPI spec URL
  eskystudio --help | --version

Environment:
  ESKYSTUDIO_API   Override the API base (default ${BASE})

Docs: https://eskystudio.space/developers`;

function parseArgs(argv) {
  const flags = { limit: undefined };
  const rest = [];
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--limit") flags.limit = argv[++i];
    else if (a === "-h" || a === "--help") flags.help = true;
    else if (a === "-v" || a === "--version") flags.version = true;
    else rest.push(a);
  }
  return { flags, rest };
}

async function get(path, params = {}) {
  const url = new URL(BASE + path);
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== "") url.searchParams.set(k, String(v));
  }
  const res = await fetch(url, { headers: { accept: "application/json" } });
  const text = await res.text();
  let body;
  try {
    body = JSON.parse(text);
  } catch {
    body = text;
  }
  if (!res.ok) {
    const problem = body && typeof body === "object" ? body : { status: res.status, detail: text };
    const err = new Error(problem.detail || problem.title || `HTTP ${res.status}`);
    err.problem = problem;
    err.status = res.status;
    throw err;
  }
  return body;
}

function print(data) {
  process.stdout.write(JSON.stringify(data, null, 2) + "\n");
}

async function main() {
  const { flags, rest } = parseArgs(process.argv.slice(2));
  if (flags.help) return process.stdout.write(USAGE + "\n");
  if (flags.version) {
    const { readFile } = await import("node:fs/promises");
    const { fileURLToPath } = await import("node:url");
    const { dirname, join } = await import("node:path");
    const pkg = JSON.parse(await readFile(join(dirname(fileURLToPath(import.meta.url)), "..", "package.json"), "utf8"));
    return process.stdout.write(pkg.version + "\n");
  }

  const [command, ...args] = rest;
  switch (command) {
    case "overview":
      return print(await get("/studio/overview"));
    case "page": {
      if (!args[0]) throw new Error("Usage: eskystudio page <path>");
      return print(await get("/pages", { path: args[0] }));
    }
    case "blog": {
      if (!args[0]) throw new Error("Usage: eskystudio blog <query> [n]");
      const limit = flags.limit ?? args[1];
      return print(await get("/blog/search", { query: args[0], limit }));
    }
    case "work":
    case "case-studies":
      return print(await get("/work/case-studies"));
    case "company":
      return print(await get("/company"));
    case "health":
      return print(await get("/health"));
    case "openapi":
      return process.stdout.write("https://eskystudio.space/openapi.json\n");
    default:
      process.stdout.write(USAGE + "\n");
      return process.exitCode = command ? 1 : 0;
  }
}

main().catch((err) => {
  process.stderr.write(
    `eskystudio: ${err.message}\n` +
      (err.problem?.hint ? `hint: ${err.problem.hint}\n` : "") +
      (err.status ? `status: ${err.status}\n` : "")
  );
  process.exitCode = 1;
});
