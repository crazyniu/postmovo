import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFile } from "node:fs/promises";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { load } from "js-yaml";

const ci = load(await readFile(new URL("../.github/workflows/ci.yml", import.meta.url), "utf8"));
const site = load(
  await readFile(new URL("../.github/workflows/deploy-site.yml", import.meta.url), "utf8"),
);
const app = load(
  await readFile(new URL("../.github/workflows/deploy-app.yml", import.meta.url), "utf8"),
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

function waitForChecks(states) {
  // A stand-in for `gh` that answers with the next state on every call.
  const directory = mkdtempSync(path.join(os.tmpdir(), "postmovo-ci-result-"));
  try {
    writeFileSync(path.join(directory, "states"), `${states.join("\n")}\n`);
    writeFileSync(
      path.join(directory, "gh"),
      `#!/usr/bin/env bash\nhead -n 1 "${directory}/states"\nsed -i 1d "${directory}/states"\n`,
      { mode: 0o755 },
    );
    return spawnSync("bash", ["scripts/wait-for-ci-result.sh"], {
      cwd: new URL("..", import.meta.url),
      encoding: "utf8",
      timeout: 10_000,
      env: {
        ...process.env,
        PATH: `${directory}:${process.env.PATH}`,
        GITHUB_REPOSITORY: "example/postmovo",
        GITHUB_RUN_ID: "1",
        CI_RESULT_POLL_SECONDS: "0",
      },
    }).status;
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
}

test("a deployment goes on only after the checks have passed", () => {
  assert.equal(waitForChecks(["", "queued", "in_progress", "success"]), 0);
  assert.equal(waitForChecks(["in_progress", "failure"]), 1);
  assert.equal(waitForChecks(["cancelled"]), 1);
});

test("nothing live changes before the checks have passed", () => {
  for (const steps of [app.jobs.app.steps, site.jobs.site.steps]) {
    const gate = steps.findIndex((step) => step.run?.includes("wait-for-ci-result.sh"));
    const firstSecret = steps.findIndex((step) => JSON.stringify(step).includes("secrets."));
    assert.ok(gate >= 0 && gate < firstSecret);
    assert.equal(steps[gate].if, "github.event_name == 'push'");
  }
});
