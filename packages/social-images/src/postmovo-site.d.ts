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
export interface PostmovoFeature {
  slug: string;
  name: string;
  menu: string;
  title: string;
  description: string;
}
export interface PostmovoAuthor {
  slug: string;
  name: string;
}
export interface PostmovoNewsItem {
  slug: string;
  /** A pen name slug from `postmovoAuthors`; one is picked from the slug when omitted. */
  author?: string;
  title: string;
  date: string;
  cover: string;
  summary: string;
}
export interface PostmovoPost {
  slug: string;
  /** A pen name slug from `postmovoAuthors`; one is picked from the slug when omitted. */
  author?: string;
  title: string;
  date: string;
  cover: string;
  /** Topic slugs from `postmovoTopics`; the first is the post's category. */
  topics: readonly string[];
  summary: string;
}
export interface PostmovoTopic {
  slug: string;
  name: string;
  color: string;
  nav?: boolean;
  title: string;
  description: string;
}
export const postmovoMcpUrl: string;
export const postmovoDocsUrl: string;
export const postmovoAgents: readonly PostmovoAgent[];
export const postmovoChannels: readonly PostmovoChannel[];
export const postmovoAuthors: readonly PostmovoAuthor[];
export function postmovoAuthorFor(item: { slug: string; author?: string }): PostmovoAuthor;
export const postmovoFeatures: readonly PostmovoFeature[];
export const postmovoNews: readonly PostmovoNewsItem[];
export const postmovoPosts: readonly PostmovoPost[];
export const postmovoTopics: readonly PostmovoTopic[];
