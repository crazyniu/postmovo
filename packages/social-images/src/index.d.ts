export type SocialImageKind = "home" | "workflow" | "document" | "docs";

export interface SocialEntry {
  id: string;
  path: string;
  key: string;
  title: string;
  socialTitle: string;
  description: string;
  label: string;
  kind: SocialImageKind;
  canonical: string;
  imageUrl: string;
  imageAlt: string;
  priority?: string;
  subject?: string;
  platform?: string;
  agentDiscovery?: {
    membership: "primary" | "unlisted";
  };
}

export interface MarketingRouteEntry extends SocialEntry {
  priority: string;
  /** ISO date the page's content last changed. */
  lastModified?: string;
  agentRepresentation: "static";
  agentDiscovery: {
    membership: "primary" | "unlisted";
  };
}

export type DocumentationDiscoverySection =
  | "user-guide"
  | "providers"
  | "cli"
  | "mcp"
  | "installation"
  | "self-hosting"
  | "configuration"
  | "operations"
  | "api"
  | "development";

export interface DocumentationPageEntry extends SocialEntry {
  page: string;
  route: string;
  agentRepresentation:
    | {
        membership: "ordinary";
        sizeException?: { reviewed: true; reason: string };
      }
    | { membership: "special"; reason: string };
  agentDiscovery:
    | { membership: "primary"; section?: DocumentationDiscoverySection }
    | {
        membership: "optional" | "unlisted";
        section?: DocumentationDiscoverySection;
      };
  agentCorpus:
    | { membership: "included"; section: DocumentationDiscoverySection }
    | { membership: "excluded"; reason: string };
}

export const marketingSiteUrl: "https://postmovo.com";
export const docsBasePath: "/docs";
export const docsSiteUrl: "https://postmovo.com/docs";
export function docsPath(pathname?: string): string;
export function docsSocialImageKey(route: string): string;
export function docsSocialImageUrlForRoute(route: string): string;
export const marketingRouteManifest: readonly MarketingRouteEntry[];
export const marketingSocialEntries: readonly MarketingRouteEntry[];
export const docsSocialEntries: readonly DocumentationPageEntry[];
export const docsUnpublishedCanonicals: readonly string[];

export function normalizeMarketingPath(pathname: string): string;
/** The list a `<list>/page/<n>` path continues and its page number; page 1 for every other path. */
export function splitMarketingListPage(pathname: string): { path: string; page: number };
export function marketingTelemetryPath(pathname: string): string;
export function documentationTelemetryPath(pathname: string): string;
export function canonicalMarketingUrl(pathname: string): string;
export function marketingAgentMarkdownUrl(entry: MarketingRouteEntry): string | undefined;
export function resolveMarketingSocial(pathname: string): MarketingRouteEntry;
export function marketingPrerenderEntries(
  section: "/agents" | "/features" | "/channels" | "/news" | "/blog",
): { slug: string }[];
export function docsRouteFromPage(page: string): string;
export function docsDescriptionForPage(page: string): string;
export function resolveDocsSocial(input: {
  page: string;
  title?: string;
  description?: string;
}): SocialEntry;
