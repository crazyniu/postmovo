#!/usr/bin/env node

// The publishing plan of the blog and the news. An article goes out with the first site build on or
// after its `date` (packages/social-images/src/postmovo-site.js); the daily run of deploy-site.yml
// builds the site only when one is due.
//
//   bun scripts/postmovo-articles.mjs plan   what waits, and the next days without an article
//   bun scripts/postmovo-articles.mjs due    what should be out and is missing from the live site

import { appendFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import {
  postmovoNewsPlan,
  postmovoPostPlan,
  postmovoPublished,
  postmovoSiteDay,
} from "../packages/social-images/src/postmovo-site.js";
import { sitemapPages } from "./submit-indexnow.mjs";

const origin = "https://postmovo.com";
const everyArticle = [
  ...postmovoPostPlan.map((post) => ({ ...post, path: `/blog/${post.slug}` })),
  ...postmovoNewsPlan.map((item) => ({ ...item, path: `/news/${item.slug}` })),
];

/** The articles whose day has come and whose page is not among the live ones. */
export const dueArticles = (articles, livePages, day) =>
  postmovoPublished(articles, day).filter((article) => !livePages.has(`${origin}${article.path}`));

/** The next days, from the one after `day`, on which no article goes out. */
export function freeDays(articles, day, count) {
  const taken = new Set(articles.map((article) => article.date));
  const free = [];
  const next = new Date(`${day}T00:00:00Z`);
  while (free.length < count) {
    next.setUTCDate(next.getUTCDate() + 1);
    const candidate = next.toISOString().slice(0, 10);
    if (!taken.has(candidate)) free.push(candidate);
  }
  return free;
}

const list = (articles) =>
  articles.map((article) => `  ${article.date}  ${article.path}  ${article.title}`).join("\n");

async function reportDue() {
  // The query keeps an edge cache from answering with an older sitemap.
  const response = await fetch(`${origin}/sitemap.xml?due=${Date.now()}`, {
    signal: AbortSignal.timeout(20_000),
  });
  if (!response.ok) throw new Error(`the live sitemap answered ${response.status}`);
  const live = sitemapPages(await response.text());
  if (live.size === 0) throw new Error("the live sitemap lists no page");
  const due = dueArticles(everyArticle, live, postmovoSiteDay);
  console.log(
    due.length ? `Due on ${postmovoSiteDay}:\n${list(due)}` : `${postmovoSiteDay}: nothing is due.`,
  );
  if (process.env.GITHUB_OUTPUT) {
    await appendFile(process.env.GITHUB_OUTPUT, `count=${due.length}\n`);
  }
}

function reportPlan() {
  const waiting = everyArticle
    .filter((article) => article.date > postmovoSiteDay)
    .toSorted((a, b) => a.date.localeCompare(b.date));
  console.log(
    waiting.length ? `${waiting.length} waiting:\n${list(waiting)}` : "No article is waiting.",
  );
  console.log(`Next free days: ${freeDays(waiting, postmovoSiteDay, 10).join(", ")}`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const command = process.argv[2] ?? "plan";
  if (command === "plan") reportPlan();
  else if (command === "due") await reportDue();
  else throw new Error("usage: postmovo-articles.mjs plan | due");
}
