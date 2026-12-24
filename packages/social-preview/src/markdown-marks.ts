import type { PreviewPlatformKey } from "./model";

// PostMovo fork: the networks that turn Markdown into headings, lists and links.
const markdownNetworks = new Set<string>([
  "devto",
  "hashnode",
  "lemmy",
  "listmonk",
  "peertube",
  "piefed",
  "reddit",
  "whop",
  "wordpress",
] satisfies PreviewPlatformKey[]);

export function usesMarkdown(platform: string): boolean {
  return markdownNetworks.has(platform);
}

/** A post's words without Markdown marks, for a title or an excerpt. List marks stay: they read well as text. */
export function withoutMarks(text: string): string {
  return text
    .replaceAll(/^[ \t]{0,3}(?:#{1,6}[ \t]+|>[ \t]?)/gmu, "")
    .replaceAll(/!?\[([^\]\n]*)\]\([^)\s]*\)/gu, "$1")
    .replaceAll(/(\*\*|__|~~)(?=\S)([^\n]*?\S)\1/gu, "$2")
    .replaceAll(/(?<![\w*])([*_])(?=\S)([^\n*_]*?\S)\1(?![\w*])/gu, "$2")
    .replaceAll(/`([^`\n]+)`/gu, "$1");
}
