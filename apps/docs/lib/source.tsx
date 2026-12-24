import { defineDocs } from "fumadocs-mdx/macro";
import { loader } from "fumadocs-core/source";
import { openapiPlugin } from "fumadocs-openapi/server";
import { icons } from "lucide-react";
import { createElement } from "react";
import { docsPath } from "@openpost/social-images";
import { postmovoDocsSource } from "./postmovo-docs";
import { postmovoSidebarLabel } from "./postmovo-sidebar";

const clientIcons = new Set([
  "amp",
  "antigravity",
  "chatgpt",
  "claude",
  "cline",
  "codex",
  "cursor",
  "devin",
  "factory",
  "gemini",
  "github-copilot",
  "goose",
  "grok",
  "hermes",
  "junie",
  "kilocode",
  "kiro",
  "lmstudio",
  "manus",
  "mistral",
  "openclaw",
  "opencode",
  "perplexity",
  "qwen",
  "raycast",
  "vscode",
  "warp",
  "zed",
]);
const monochromeClients = new Set([
  "chatgpt",
  "cline",
  "cursor",
  "devin",
  "github-copilot",
  "goose",
  "grok",
  "kilocode",
  "lmstudio",
  "manus",
  "opencode",
  "raycast",
  "warp",
  "zed",
]);

const docs = defineDocs({ dir: "content/docs" });
export const source = loader({
  baseUrl: "/",
  source: postmovoDocsSource(docs.toFumadocsSource()),
  plugins: [
    openapiPlugin(),
    {
      transformPageTree: {
        file(node) {
          return typeof node.name === "string"
            ? { ...node, name: postmovoSidebarLabel(node.url, node.name) }
            : node;
        },
      },
    },
  ],
  icon: documentationIcon,
});

function documentationIcon(name: string | undefined) {
  if (name && clientIcons.has(name))
    return (
      <img
        src={docsPath(`/clients/${name}.${name === "hermes" ? "png" : "svg"}`)}
        alt=""
        width={16}
        height={16}
        loading="lazy"
        className={
          monochromeClients.has(name)
            ? "docs-client-icon docs-client-monochrome"
            : "docs-client-icon"
        }
      />
    );
  if (name && name in icons) return createElement(icons[name as keyof typeof icons]);
}
