import { readFileSync } from "node:fs";
import { copyFile, mkdir, writeFile } from "node:fs/promises";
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
      url: "https://app.postmovo.com/mcp",
    })),
  };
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
  await mkdir(mcpDirectory, { recursive: true });
  await Promise.all([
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
