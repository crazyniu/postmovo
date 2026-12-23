import assert from "node:assert/strict";
import test from "node:test";

import { parseNpmPackResult, parseNpmViewResult } from "./npm-registry.mjs";

test("npm pack metadata accepts npm 11 and npm 12 output", () => {
  const pack = { filename: "postmovo.tgz", integrity: "sha512-local" };
  assert.deepEqual(
    parseNpmPackResult(JSON.stringify([pack]), "@postmovo/n8n-nodes-postmovo"),
    pack,
  );
  assert.deepEqual(
    parseNpmPackResult(
      JSON.stringify({ "@postmovo/n8n-nodes-postmovo": pack }),
      "@postmovo/n8n-nodes-postmovo",
    ),
    pack,
  );
  assert.throws(
    () => parseNpmPackResult("{}", "@postmovo/n8n-nodes-postmovo"),
    /did not return metadata/u,
  );
});

test("npm view metadata accepts npm 11 and npm 12 output", () => {
  const metadata = {
    name: "@postmovo/n8n-nodes-postmovo",
    version: "0.1.0",
    "dist.integrity": "sha512-local",
  };
  assert.deepEqual(parseNpmViewResult(JSON.stringify(metadata), metadata.name), metadata);
  assert.deepEqual(parseNpmViewResult(JSON.stringify([metadata]), metadata.name), metadata);
  assert.throws(() => parseNpmViewResult("[]", metadata.name), /did not return metadata/u);
});

test("npm view scalar fields accept npm 11 and npm 12 output", () => {
  assert.equal(
    parseNpmViewResult(JSON.stringify("sha512-local"), "package integrity"),
    "sha512-local",
  );
  assert.equal(
    parseNpmViewResult(JSON.stringify(["sha512-local"]), "package integrity"),
    "sha512-local",
  );
});
