import { defineDocs } from "fumadocs-mdx/macro";
import { loader } from "fumadocs-core/source";
import { openapiPlugin } from "fumadocs-openapi/server";
import { icons } from "lucide-react";
import { createElement } from "react";
import { docsPath } from "@openpost/social-images";
import { postmovoDocsSource } from "./postmovo-docs";
import { postmovoSidebarLabel } from "./postmovo-sidebar";

const clientIcons = new Set([
  "antigravity",
  "chatgpt",
  "claude",
  "codex",
  "cursor",
  "devin",
  "gemini",
  "github-copilot",
  "grok",
  "hermes",
  "openclaw",
  "opencode",
  "perplexity",
  "vscode",
]);
const monochromeClients = new Set([
  "chatgpt",
  "cursor",
  "devin",
  "github-copilot",
  "grok",
  "opencode",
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
