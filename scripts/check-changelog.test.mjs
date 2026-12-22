import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const scriptPath = fileURLToPath(new URL("./check-changelog.mjs", import.meta.url));

test("a fragment without a changelog group is rejected", () => {
  const root = mkdtempSync(path.join(tmpdir(), "openpost-check-changelog-"));
  const check = () => spawnSync(process.execPath, [scriptPath], { cwd: root, encoding: "utf8" });
  try {
    mkdirSync(path.join(root, "changes"));
    writeFileSync(path.join(root, "CHANGELOG.md"), "# Changelog\n\n## [Unreleased]\n");
    writeFileSync(path.join(root, "changes/12.md"), "### Fixed\n\n- Keep retries bounded.\n");
    const valid = check();
    assert.equal(valid.status, 0, valid.stderr);

    writeFileSync(path.join(root, "changes/12.md"), "- Keep retries bounded.\n");
    const invalid = check();
    assert.equal(invalid.status, 1, invalid.stdout);
    assert.match(invalid.stderr, /12\.md/u);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});
