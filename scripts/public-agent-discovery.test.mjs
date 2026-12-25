import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { generateMarketingDiscoveryArtifacts } from "./public-agent-discovery.mjs";

test("the site publishes its MCP server card and the API contract", async (t) => {
  const outputDirectory = await mkdtemp(path.join(os.tmpdir(), "openpost-agent-discovery-"));
  t.after(() => rm(outputDirectory, { recursive: true, force: true }));

  await generateMarketingDiscoveryArtifacts({
    outputDirectory,
    version: "4.16.0",
  });

  const generatedCard = JSON.parse(
    await readFile(path.join(outputDirectory, ".well-known/mcp/server-card.json"), "utf8"),
  );
  assert.deepEqual(generatedCard, {
    $schema: "https://static.modelcontextprotocol.io/schemas/v1/server-card.schema.json",
    name: "crazyniu/postmovo",
    version: "4.16.0",
    description: "Create, schedule, publish, and inspect social content through PostMovo.",
    title: "PostMovo MCP server",
    websiteUrl: "https://postmovo.com",
    repository: {
      url: "https://github.com/crazyniu/postmovo",
      source: "github",
    },
    icons: [{ src: "https://postmovo.com/icon.svg", mimeType: "image/svg+xml" }],
    remotes: [
      {
        type: "streamable-http",
        url: "https://mcp.postmovo.com",
        supportedProtocolVersions: ["2025-06-18", "2025-03-26"],
      },
    ],
  });
  assert.deepEqual(
    await readFile(path.join(outputDirectory, "openapi.json")),
    await readFile(path.resolve(import.meta.dirname, "../apps/web/openapi.json")),
  );

  const index = JSON.parse(
    await readFile(path.join(outputDirectory, ".well-known/agent-skills/index.json"), "utf8"),
  );
  assert.equal(index.$schema, "https://schemas.agentskills.io/discovery/0.2.0/schema.json");
  assert.deepEqual(
    index.skills.map(({ name, type }) => [name, type]),
    [["postmovo", "skill-md"]],
  );
  const [skill] = index.skills;
  assert.ok(skill.description.length <= 1024);
  const served = await readFile(path.join(outputDirectory, skill.url));
  assert.equal(skill.digest, `sha256:${createHash("sha256").update(served).digest("hex")}`);
  assert.match(served.toString("utf8"), /^---\nname: postmovo\n/);
});
