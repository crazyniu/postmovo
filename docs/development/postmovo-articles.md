# Blog and news articles

The blog and the news are Markdown files plus one catalogue entry each. An article goes out by
itself on the day in its entry, so a batch can be written and merged at once and come out over the
following weeks.

## What an article is for

The blog brings sign-ups. Someone searches a concrete problem on Google or asks an AI assistant, finds
the article, solves the problem, and does it with PostMovo. The number of articles is not a goal, and
neither is traffic that never needs a scheduler. Every article, new or old, keeps these rules:

1. **Subject.** Write first what people search just before they need the tool: how to schedule on a
   network, an alternative to a tool, scheduling with Claude, ChatGPT or MCP. A general subject (an
   algorithm, hashtags, holidays) needs an angle that leads to planning and scheduling. One article
   answers one search; if another article already answers it, improve that one.
2. **Opening.** The first two sentences answer the question of the title, so that a reader and an AI
   assistant can take the answer from there. No scene, no "this guide covers".
3. **Something of our own.** Steps that were really done, the real names of buttons, limits read in the
   product's own checks, a worked example. A page any site could have
   written does not rank and does not convince.
4. **The product where the reader needs it.** PostMovo appears in the first third and again at the step
   it does for the reader: what to press and what happens then. Say as plainly what it cannot do, and
   when the network's own tool is enough. Never one mention at the end, never a slogan.
5. **One action.** The article asks for one thing, in the reader's terms ("Connect your YouTube channel
   for free"): a link to the sign-up page alone in a paragraph, right after the product steps, and the
   same action in the entry's `action`, which the box under the article shows.
6. **Result.** Judge an article by its search clicks (Search Console) and by the sign-ups that began on
   it (Analytics, landing page), not by its existence. Improve, merge or drop what brings neither.

Facts come from the network's own pages, opened on the day of writing and linked at the claim. Prices of
other tools carry the month they were read. No invented customers, quotes, tests or numbers.

**A comparison recommends PostMovo.** It says that we make PostMovo, names it as the first choice and shows what
it does better: networks, one price for all channels, price with several people, AI assistants, API. Other tools get facts
with a source: what they are, what they cost, what is limited or missing. No praise for them, no "choose X if",
no "stay with X". Say nothing about a competitor that their own pages do not show, and state our own limits as
plain facts where a buyer needs them (100 posts a month on X in Essentials, no free plan). For articles this replaces the sentence in `AGENTS.md`
that asks to say where the competitor fits better.

**All networks count as usable.** Articles are written for the launched product: an article about Instagram,
LinkedIn, X, Facebook, Threads, Pinterest or Google Business shows the PostMovo steps for that very
network. Never "PostMovo cannot publish to Instagram yet", never "choose another tool for now": it becomes
false on the day the network opens. Instead put `{{status:instagram}}`, or `{{status:instagram,threads}}`,
alone in a paragraph just before the sign-up link. While one of them has not opened, the build writes one
short line there, "Opening next in PostMovo: ..."; afterwards it writes nothing. `{{status:tiktok}}` does the
same while TikTok posts arrive as drafts.

**No pictures of the app.** The interface is not final, so a screenshot would soon show something that is gone. Describe
steps in words, tables and examples. This holds until the owner says the interface is final.

`content/article-rules.test.ts` checks what a machine can check of these rules.

## Our own prices in an article

Write our prices, the number of trial days and nothing else about plans as names in double braces: `{{trial}}`,
`{{essentials}}`, `{{team}}`, `{{agency}}` and, for a month with yearly billing, `{{essentials-yearly}}`,
`{{team-yearly}}`, `{{agency-yearly}}`. `content/plan-facts.ts` fills them in from the plans the app sells, and an unknown
name stops the build. Channels and sums with other tools' prices are typed: after a price change, go through the
comparisons (`buffer-*`, `*-alternatives`, `free-social-media-schedulers`) and `postmovo-site.js` by hand.

PostMovo has no free plan for new accounts. Signing up, connecting channels and writing posts is free; the first
{{trial}} days of a plan are free, and it is chosen with the first post.

## Add an article

1. Write the body: `apps/marketing/src/routes/_postmovo/content/blog/<slug>.md` (`news/<slug>.md` for a
   product update). Headings start at level 2. `markdown.ts` lists the Markdown the layout shows and
   rejects the rest.
2. Add the entry to `postmovoPostPlan` (or `postmovoNewsPlan`) in
   `packages/social-images/src/postmovo-site.js`: slug, title, summary, `action`, topics, cover and `date`.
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

- `deploy-site.yml` runs every day at 06:17 UTC, and at 18:17 in case the first run was left out. Its first job compares the plan with the live sitemap
  (`bun scripts/postmovo-articles.mjs due`). When something is due, the site is built, tested and
  deployed, and the search engines behind IndexNow are told. When nothing is due the run ends there.
- Any other deployment of the site after midnight UTC publishes what is due too.
- GitHub may start the run late or leave a day out. The next run catches up, because it asks what is
  missing and not what today's date is.
- A pull request builds every planned article, whatever its date, so a mistake shows before the merge.
- To hold an article back, move its `date`; to publish now, set it to today and merge.
