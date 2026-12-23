import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  chmodSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import test from "node:test";

const root = path.resolve(import.meta.dirname, "..");
const read = (file) => readFileSync(path.join(root, file), "utf8");
const manifest = JSON.parse(read("packages/cli/package.json"));
const installer = path.join(root, "apps/marketing/static/install.sh");

test("the npm package and both installers name the same CLI release", () => {
  assert.equal(manifest.postmovo.releaseTag, `cli-v${manifest.version}`);
  assert.equal(
    read("apps/marketing/static/install.sh").match(/^VERSION="(.+)"$/mu)?.[1],
    manifest.version,
  );
  assert.equal(
    read("apps/marketing/static/install.ps1").match(/^\s*\$version = '(.+)'$/mu)?.[1],
    manifest.version,
  );
});

// Runs the installer against a `curl` that copies prepared files.
function install(t, { checksum }) {
  const dir = mkdtempSync(path.join(tmpdir(), "postmovo-installer-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const downloads = path.join(dir, "downloads");
  const bin = path.join(dir, "bin");
  mkdirSync(downloads);
  mkdirSync(bin);
  const system = execFileSync("uname", ["-s"], { encoding: "utf8" }).trim().toLowerCase();
  const arch = process.arch === "x64" ? "amd64" : process.arch;
  for (const name of ["postmovo", "postmovo-mcp"]) {
    const asset = `${name}-${system}-${arch}`;
    const body = `#!/bin/sh\necho ${name} works\n`;
    writeFileSync(path.join(downloads, asset), body);
    writeFileSync(
      path.join(downloads, `${asset}.sha256`),
      `${checksum ?? createHash("sha256").update(body).digest("hex")}  ${asset}\n`,
    );
  }
  writeFileSync(
    path.join(bin, "curl"),
    `#!/bin/sh\nprintf '%s\\n' "$2" >>"${dir}/urls"\ncp "${downloads}/$(basename "$2")" "$4"\n`,
  );
  chmodSync(path.join(bin, "curl"), 0o755);
  const target = path.join(dir, "installed");
  const result = spawnSync("sh", [installer], {
    encoding: "utf8",
    env: {
      PATH: `${bin}:${process.env.PATH}`,
      HOME: dir,
      POSTMOVO_INSTALL_DIR: target,
      GITHUB_PATH: path.join(dir, "github-path"),
    },
  });
  return { dir, target, result };
}

test("the installer checks both programs and puts them in place", (t) => {
  const { dir, target, result } = install(t, {});
  assert.equal(result.status, 0, result.stderr);
  for (const name of ["postmovo", "postmovo-mcp"]) {
    assert.equal(
      execFileSync(path.join(target, name), { encoding: "utf8" }).trim(),
      `${name} works`,
    );
  }
  assert.equal(readFileSync(path.join(dir, "github-path"), "utf8").trim(), target);
  const release = `https://github.com/crazyniu/postmovo/releases/download/cli-v${manifest.version}/`;
  const urls = readFileSync(path.join(dir, "urls"), "utf8").trim().split("\n");
  assert.equal(urls.length, 4);
  for (const url of urls) assert.ok(url.startsWith(release), url);
});

test("the installer refuses a download that does not match its checksum", (t) => {
  const { target, result } = install(t, { checksum: "0".repeat(64) });
  assert.equal(result.status, 1);
  assert.match(result.stderr, /does not match its checksum/u);
  assert.equal(existsSync(path.join(target, "postmovo")), false);
});
