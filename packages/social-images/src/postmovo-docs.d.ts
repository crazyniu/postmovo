export const postmovoDocsName: "PostMovo";
export const postmovoHiddenDocsRoutes: readonly string[];
export function isHiddenDocsRoute(route: string): boolean;
export function isHiddenDocsPage(page: string): boolean;
export function isHiddenDocsHref(href: unknown): boolean;
export function postmovoDocsText<T>(text: T, page?: string): T;
export function postmovoDocsMarkdown(markdown: string, page?: string): string;
export function postmovoDocsEntry<T extends { page: string; title: string; description?: string }>(
  entry: T,
): T;
