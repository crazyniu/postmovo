import type * as PageTree from "fumadocs-core/page-tree";

// PostMovo fork: page titles are written for search results; the sidebar uses short labels,
// as Postiz's docs do. Pages without an entry keep their title.
const labels: Record<string, string> = {
  "/": "Docs home",
  "/guides": "All guides",
  "/guides/quickstart": "Quickstart",
  "/guides/accounts": "Connect channels",
  "/guides/publishing": "Write a post",
  "/guides/scheduling": "Queues and posting times",
  "/guides/calendar": "Calendar",
  "/guides/posts": "Find posts",
  "/guides/approvals": "Approvals",
  "/guides/ideas": "Ideas, tags and templates",
  "/guides/media-library": "Media library",
  "/guides/inbox": "Inbox",
  "/guides/analytics": "Analytics",
  "/guides/tracked-links": "Tracked links",
  "/guides/team": "Members and roles",
  "/guides/workspaces": "Workspaces",
  "/guides/billing": "Plans and billing",
  "/guides/notifications": "Notifications",
  "/guides/settings": "Settings",
  "/guides/ai-assistant": "AI assistant",
  "/automate": "Introduction",
  "/automate/api": "Quick start",
  "/automate/authentication": "Authentication",
  "/automate/apps": "Building apps",
  "/automate/first-post": "Your first post",
  "/automate/data-model": "Data model",
  "/automate/api/publications": "Posts and scheduling",
  "/automate/queue": "Queues and posting times",
  "/automate/ideas": "Ideas",
  "/automate/tags": "Tags",
  "/automate/api/media": "Upload media",
  "/automate/analytics": "Post metrics",
  "/automate/comments": "Comments",
  "/automate/webhooks": "Webhooks",
  "/automate/api-standards": "API standards",
  "/automate/character-limits": "Character limits",
  "/automate/api/reliability": "Errors and retries",
  "/automate/rate-limits": "Rate limits",
  "/automate/pagination": "Pagination",
  "/automate/efficient-usage": "Efficient API usage",
  "/automate/cli": "Install and sign in",
  "/automate/cli/publishing": "Publish from the terminal",
  "/automate/cli/scripts-and-ci": "Scripts and CI",
  "/automate/cli/inspect-and-recover": "Check results and retry",
  "/automate/cli/reference": "Command reference",
  "/automate/sdk": "Install and configure",
  "/automate/sdk/posts": "Posts",
  "/automate/sdk/reliability": "Jobs and retries",
  "/automate/sdk/resources": "SDK reference",
  "/automate/n8n": "Install the node",
  "/automate/n8n/build-a-workflow": "Build a workflow",
  "/automate/n8n/reliability": "Retries and failures",
  "/mcp": "Overview",
  "/mcp/mcp-guide": "Server and access",
  "/mcp/mcp-guide/use-cases": "Prompts and fixes",
  "/mcp/mcp-guide/media": "Upload media",
  "/mcp/mcp-guide/tool-reference": "Tool reference",
  "/mcp/grok-bot": "Grok Bot",
  "/mcp/skills": "Terminal agents",
  "/examples": "Overview",
  "/api-reference": "Overview",
};

/** The sidebar label for a page: a short name, or "Claude" for "Connect Claude to PostMovo". */
export function postmovoSidebarLabel(url: string, title: string): string {
  return labels[url] ?? /^Connect (.+) to PostMovo$/u.exec(title)?.[1] ?? title;
}

/**
 * The docs home opens the guides: it leads their list, so the home page shows the same menu as
 * every guide instead of a list of closed sections.
 */
export function withHomeInGuides(tree: PageTree.Root): PageTree.Root {
  const home = tree.children.find((node) => node.type === "page" && node.url === "/");
  if (!home) return tree;
  return {
    ...tree,
    children: tree.children
      .filter((node) => node !== home)
      .map((node) =>
        node.type === "folder" &&
        node.children.some((child) => child.type === "page" && child.url === "/guides")
          ? { ...node, children: [home, ...node.children] }
          : node,
      ),
  };
}

type TreeNode = {
  type: string;
  name?: unknown;
  url?: string;
  index?: TreeNode;
  children?: TreeNode[];
};

function nodeName(node: TreeNode): string | undefined {
  return typeof node.name === "string" ? node.name : undefined;
}

/**
 * Finds `url` among `nodes`: undefined when absent, otherwise the group to show (null when the
 * page has none).
 */
function findGroup(
  nodes: TreeNode[],
  url: string,
  section: string | undefined,
): string | undefined | null {
  let heading: string | undefined;
  for (const node of nodes) {
    if (node.type === "separator") heading = nodeName(node);
    if (node.type === "page" && node.url === url) return heading ?? section ?? null;
    if (node.type !== "folder") continue;
    const name = nodeName(node);
    if (node.index?.url === url) return heading ?? section ?? name ?? null;
    const found = findGroup(node.children ?? [], url, name ?? section);
    if (found !== undefined) return found;
  }
  return undefined;
}

/** The group a page sits in, shown above its title: the sidebar heading over it, or its section. */
export function postmovoPageGroup(tree: { children: TreeNode[] }, url: string): string | undefined {
  return findGroup(tree.children, url, undefined) ?? undefined;
}
