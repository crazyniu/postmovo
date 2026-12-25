import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { copyFile, mkdir, readdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repositoryRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const publicBrand = JSON.parse(
  readFileSync(path.join(repositoryRoot, "config/public-brand.json"), "utf8"),
);
const mcpServerCardBase = JSON.parse(
  readFileSync(
    path.join(repositoryRoot, "apps/server/internal/api/handlers/mcp_server_card_base.json"),
    "utf8",
  ),
);
function jsonDocument(value) {
  return `${JSON.stringify(value, null, 2)}\n`;
}

function renderMCPServerCard(version) {
  return {
    ...mcpServerCardBase,
    version,
    remotes: mcpServerCardBase.remotes.map((remote) => ({
      ...remote,
      url: "https://mcp.postmovo.com",
    })),
  };
}

// Skills an agent installs with `npx skills add https://postmovo.com`. The
// index follows https://schemas.agentskills.io/discovery/0.2.0/schema.json.
async function writeAgentSkills(directory) {
  const sourceDirectory = path.join(repositoryRoot, "skills");
  const skills = [];
  for (const name of (await readdir(sourceDirectory)).sort()) {
    const content = await readFile(path.join(sourceDirectory, name, "SKILL.md"));
    const description = content.toString("utf8").match(/^description: (.+)$/m)?.[1];
    if (!description) throw new Error(`skills/${name}/SKILL.md needs a description`);
    await mkdir(path.join(directory, name), { recursive: true });
    await writeFile(path.join(directory, name, "SKILL.md"), content);
    skills.push({
      name,
      type: "skill-md",
      description,
      url: `/.well-known/agent-skills/${name}/SKILL.md`,
      digest: `sha256:${createHash("sha256").update(content).digest("hex")}`,
    });
  }
  await writeFile(
    path.join(directory, "index.json"),
    jsonDocument({ $schema: "https://schemas.agentskills.io/discovery/0.2.0/schema.json", skills }),
    "utf8",
  );
}

// The version the server is built with, see .github/workflows/deploy-app.yml.
const SERVER_VERSION = "9.16.0";

export async function generateMarketingDiscoveryArtifacts({
  outputDirectory,
  version = SERVER_VERSION,
} = {}) {
  if (!outputDirectory) throw new Error("outputDirectory is required");
  const wellKnownDirectory = path.join(outputDirectory, ".well-known");
  const mcpDirectory = path.join(wellKnownDirectory, "mcp");
  const skillsDirectory = path.join(wellKnownDirectory, "agent-skills");
  await mkdir(mcpDirectory, { recursive: true });
  await mkdir(skillsDirectory, { recursive: true });
  await Promise.all([
    writeAgentSkills(skillsDirectory),
    copyFile(
      path.join(repositoryRoot, "apps/web/openapi.json"),
      path.join(outputDirectory, "openapi.json"),
    ),
    writeFile(path.join(wellKnownDirectory, "brand-facts.json"), jsonDocument(publicBrand), "utf8"),
    writeFile(
      path.join(mcpDirectory, "server-card.json"),
      jsonDocument(renderMCPServerCard(version)),
      "utf8",
    ),
  ]);
}
