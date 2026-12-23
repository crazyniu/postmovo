# Blog and news articles

The blog and the news are Markdown files plus one catalogue entry each. An article goes out by
itself on the day in its entry, so a batch can be written and merged at once and come out over the
following weeks.

## Add an article

1. Write the body: `apps/marketing/src/routes/_postmovo/content/blog/<slug>.md` (`news/<slug>.md` for a
   product update). Headings start at level 2. `markdown.ts` lists the Markdown the layout shows and
   rejects the rest.
2. Add the entry to `postmovoPostPlan` (or `postmovoNewsPlan`) in
   `packages/social-images/src/postmovo-site.js`: slug, title, summary, topics, cover and `date`.
3. Add the cover in both widths (`<cover>.webp` at 1280 pixels, `<cover>-640.webp`) to
   `assets/marketing/postmovo/`, and name them in `art.ts`, `cover-sources.ts` and
   `scripts/asset-surfaces.ts`.

Articles are published as PostMovo. There are no personal bylines.

## Plan a batch

`date` is the day an article goes out, in UTC. `bun scripts/postmovo-articles.mjs plan` lists what
waits and the next free days. Give each article a day of its own; a test refuses more than two blog
posts on one day. Never date an article before the day it is merged: the date is what readers and
search engines are told.

Until its day an article is in no page, list, feed, sitemap or index, and a link to it from another
article shows as plain words. It is no secret, though: the source is in the public repository from the
merge on, and its title and summary are in the site's script files.

To see a later day's site: `POSTMOVO_SITE_DAY=2027-01-31 bun run build -- marketing`.

## How an article goes out

- `deploy-site.yml` runs every day at 06:17 UTC. Its first job compares the plan with the live sitemap
  (`bun scripts/postmovo-articles.mjs due`). When something is due, the site is built, tested and
  deployed, and the search engines behind IndexNow are told. When nothing is due the run ends there.
- Any other deployment of the site after midnight UTC publishes what is due too.
- GitHub may start the run late or leave a day out. The next run catches up, because it asks what is
  missing and not what today's date is.
- A pull request builds every planned article, whatever its date, so a mistake shows before the merge.
- To hold an article back, move its `date`; to publish now, set it to today and merge.
