import { readFileSync } from "node:fs";
import { copyFile, mkdir, readFile, writeFile } from "node:fs/promises";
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

async function latestReleasedVersion(changelogPath = path.join(repositoryRoot, "CHANGELOG.md")) {
  const changelog = await readFile(changelogPath, "utf8");
  const match =
    /^## \[((?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*))\] - \d{4}-\d{2}-\d{2}$/mu.exec(
      changelog,
    );
  if (!match) throw new Error("CHANGELOG.md does not contain a dated stable release");
  return match[1];
}

export async function generateMarketingDiscoveryArtifacts({ outputDirectory, version } = {}) {
  if (!outputDirectory) throw new Error("outputDirectory is required");
  const releaseVersion = version ?? (await latestReleasedVersion());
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
      jsonDocument(renderMCPServerCard(releaseVersion)),
      "utf8",
    ),
  ]);
}
