#!/usr/bin/env bun

// Tells the search engines behind IndexNow (Bing, Yandex, Naver, Seznam, Yep) which pages changed.
// Bing's index also feeds ChatGPT search and Copilot. Google does not take part; it reads the
// sitemaps that robots.txt and Search Console name.
//
//   bun scripts/submit-indexnow.mjs snapshot <file>   before a deployment: keep the live sitemaps
//   bun scripts/submit-indexnow.mjs changed <file>    after it: submit what differs from the file
//   bun scripts/submit-indexnow.mjs all               submit every page

import { readFile, writeFile } from "node:fs/promises";

const origin = "https://postmovo.com";
const sitemaps = [`${origin}/sitemap.xml`, `${origin}/docs/sitemap.xml`];
/** Public by design: the file of this name on the site proves that the sender owns it. */
export const indexNowKey = "0e22c10cf853900a705c6555bfe68564";
const maximumURLs = 10_000;

/** Every page of a sitemap with the day it last changed. */
export function sitemapPages(xml) {
  const pages = new Map();
  for (const [, entry] of xml.matchAll(/<url>([\s\S]*?)<\/url>/gu)) {
    const location = /<loc>([^<]+)<\/loc>/u.exec(entry)?.[1]?.trim();
    if (!location) continue;
    const changed = /<lastmod>([^<]+)<\/lastmod>/u.exec(entry)?.[1]?.trim().slice(0, 10) ?? "";
    pages.set(location.replaceAll("&amp;", "&"), changed);
  }
  return pages;
}

/** New pages, pages with another date, and pages that are gone, which engines should drop. */
export function changedPages(before, after) {
  return [
    ...[...after].filter(([url, day]) => before.get(url) !== day).map(([url]) => url),
    ...[...before.keys()].filter((url) => !after.has(url)),
  ];
}

export function indexNowRequest(urls) {
  return {
    host: new URL(origin).host,
    key: indexNowKey,
    keyLocation: `${origin}/${indexNowKey}.txt`,
    urlList: urls.slice(0, maximumURLs),
  };
}

async function livePages() {
  const pages = new Map();
  for (const sitemap of sitemaps) {
    const response = await fetch(sitemap, { signal: AbortSignal.timeout(20_000) });
    if (!response.ok) throw new Error(`${sitemap} answered ${response.status}`);
    for (const [url, day] of sitemapPages(await response.text())) pages.set(url, day);
  }
  if (pages.size === 0) throw new Error("the live sitemaps list no page");
  return pages;
}

async function submit(urls) {
  if (urls.length === 0) {
    console.log("IndexNow: no page changed.");
    return;
  }
  const response = await fetch("https://api.indexnow.org/indexnow", {
    method: "POST",
    headers: { "content-type": "application/json; charset=utf-8" },
    body: JSON.stringify(indexNowRequest(urls)),
    signal: AbortSignal.timeout(30_000),
  });
  // 202 means received while the key file is still being checked.
  if (response.status !== 200 && response.status !== 202) {
    throw new Error(
      `IndexNow answered ${response.status}: ${(await response.text()).slice(0, 300)}`,
    );
  }
  console.log(`IndexNow: ${urls.length} pages submitted (${response.status}).`);
}

if (import.meta.main) {
  const [command, file] = process.argv.slice(2);
  if (command === "snapshot" && file) {
    await writeFile(file, JSON.stringify([...(await livePages())]));
  } else if (command === "changed" && file) {
    const before = new Map(JSON.parse(await readFile(file, "utf8")));
    await submit(changedPages(before, await livePages()));
  } else if (command === "all") {
    await submit([...(await livePages()).keys()]);
  } else {
    throw new Error("usage: submit-indexnow.mjs snapshot <file> | changed <file> | all");
  }
}
