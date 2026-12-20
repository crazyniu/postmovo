export interface PostmovoSnippet {
  label: string;
  lang: string;
  code: string;
}
export interface PostmovoAgent {
  slug: string;
  name: string;
  icon: string;
  iconExt?: string;
  mono?: boolean;
  accent: string;
  kind: string;
  surface: string;
  docs: string;
  tagline: string;
  snippet: PostmovoSnippet;
  steps: string[];
}
export interface PostmovoChannel {
  slug: string;
  name: string;
  short?: string;
  color: string;
  formats: string;
  community: boolean;
  insights: boolean;
  live?: boolean;
}
export interface PostmovoNewsItem {
  slug: string;
  title: string;
  date: string;
  cover: string;
  summary: string;
}
export interface PostmovoPost {
  slug: string;
  title: string;
  date: string;
  cover: string;
  tag: string;
  summary: string;
}
export const postmovoMcpUrl: string;
export const postmovoDocsUrl: string;
export const postmovoAgents: readonly PostmovoAgent[];
export const postmovoChannels: readonly PostmovoChannel[];
export const postmovoNews: readonly PostmovoNewsItem[];
export const postmovoPosts: readonly PostmovoPost[];
