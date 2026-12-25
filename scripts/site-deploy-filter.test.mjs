import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { load } from "js-yaml";

const ci = load(await readFile(new URL("../.github/workflows/ci.yml", import.meta.url), "utf8"));
const site = load(
  await readFile(new URL("../.github/workflows/deploy-site.yml", import.meta.url), "utf8"),
);
const live = ci.jobs.changes.steps.find((step) => step.id === "live").run;

function decisions(changed) {
  // Run the actual workflow shell logic; git and probes are fixture functions.
  const script = `
    git() {
      case "$1" in
        cat-file) return 0 ;;
        merge-base) return 1 ;;
        diff) printf '%s\\n' "$CHANGED" ;;
        *) return 1 ;;
      esac
    }
    curl() { printf 'abcdef0\\n'; }
    jq() { cat; }
    ${live}
  `;
  const directory = mkdtempSync(path.join(os.tmpdir(), "postmovo-deploy-filter-"));
  const output = path.join(directory, "output");
  try {
    const result = spawnSync("bash", ["-c", script], {
      encoding: "utf8",
      env: { ...process.env, CHANGED: changed.join("\n"), GITHUB_OUTPUT: output },
    });
    assert.equal(result.status, 0, result.stderr);
    return Object.fromEntries(
      [...readFileSync(output, "utf8").matchAll(/^(app|site)=(true|false)$/gm)].map((m) => [
        m[1],
        m[2],
      ]),
    );
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

for (const [name, changed, expected] of [
  ["an agent skill only", ["skills/postmovo/SKILL.md"], { app: "false", site: "true" }],
  ["ordinary repo Markdown", ["README.md"], { app: "false", site: "false" }],
  [
    "blog article only",
    ["apps/marketing/src/routes/_postmovo/content/blog/new.md"],
    { app: "false", site: "true" },
  ],
  [
    "news article only",
    ["apps/marketing/src/routes/_postmovo/content/news/new.md"],
    { app: "false", site: "true" },
  ],
  ["app source only", ["apps/server/example.go"], { app: "true", site: "true" }],
  ["docs page", ["apps/docs/content/docs/a.mdx"], { app: "false", site: "true" }],
]) {
  test(`CI deploys the appropriate surface for ${name}`, () =>
    assert.deepEqual(decisions(changed), expected));
}

test("skill edits get a public site build before merging", () => {
  assert.ok(site.on.pull_request.paths.includes("skills/**"));
});
