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
  /** Setup guides of its other apps. */
  moreDocs?: readonly { name: string; docs: string }[];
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
  /** Posts arrive as drafts to finish in the network's own app. */
  draft?: boolean;
}
export interface PostmovoFeature {
  slug: string;
  name: string;
  menu: string;
  title: string;
  description: string;
}
export interface PostmovoNewsItem {
  slug: string;
  title: string;
  /** The day it goes out, as YYYY-MM-DD in UTC. An article with a later day waits. */
  date: string;
  /** The day its text last changed, when that is later. */
  updated?: string;
  cover: string;
  summary: string;
}
export interface PostmovoPost {
  slug: string;
  title: string;
  /** The day it goes out, as YYYY-MM-DD in UTC. An article with a later day waits. */
  date: string;
  /** The day its text last changed, when that is later. */
  updated?: string;
  cover: string;
  /** Topic slugs from `postmovoTopics`; the first is the post's category. */
  topics: readonly string[];
  summary: string;
  /** The one thing the article asks its reader to do, as the heading of the box under it. */
  action?: string;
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
/** Search results cut a longer title off: 60 Latin letters, or half as many full-width characters. */
export const postmovoTitleLimit: number;
/** How wide a text is in a search result: a Chinese, Japanese or Korean character counts as two. */
export function postmovoTextWidth(text: string): number;
/** A page title without the brand at its end. */
export function postmovoTitleWithoutBrand(title: string): string;
/** A title past the limit gives up the brand at its end. */
export function postmovoFitTitle(title: string): string;
export const postmovoAgents: readonly PostmovoAgent[];
export const postmovoChannels: readonly PostmovoChannel[];
export const postmovoFeatures: readonly PostmovoFeature[];
/** The day the site is built for, as YYYY-MM-DD in UTC. */
export const postmovoSiteDay: string;
/** The articles that are out on a day, newest first. */
export function postmovoPublished<Item extends { date: string }>(
  items: readonly Item[],
  day?: string,
): Item[];
/** Every article, those waiting for their day included. Pages read the lists below. */
export const postmovoNewsPlan: readonly PostmovoNewsItem[];
export const postmovoPostPlan: readonly PostmovoPost[];
/** What is out, newest first. */
export const postmovoNews: readonly PostmovoNewsItem[];
export const postmovoPosts: readonly PostmovoPost[];
export const postmovoTopics: readonly PostmovoTopic[];
