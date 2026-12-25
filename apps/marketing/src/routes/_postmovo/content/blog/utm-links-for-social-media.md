A UTM link is a normal web address with a few labels at the end. The labels tell your website statistics which network, which post and which campaign a visitor came from. Without them, much of your social media traffic shows up as "direct" or as one big lump per network.

Label your links once with the scheme below, put them into the posts you schedule in PostMovo, and Google Analytics shows which post brought customers.

## What a UTM link looks like

```text
https://www.example.com/workshops?utm_source=instagram&utm_medium=social&utm_campaign=spring_workshops&utm_content=reel_kiln
```

Everything after the question mark is for the statistics. The page opens the same way with or without it. Each label has a name, an equal sign and a value, and an "&" stands between two labels. The order does not matter.

## What the parameters mean

| Parameter      | Question it answers         | Example            | Needed?                        |
| -------------- | --------------------------- | ------------------ | ------------------------------ |
| `utm_source`   | Which site or app?          | `instagram`        | Always                         |
| `utm_medium`   | What kind of channel?       | `social`           | Always                         |
| `utm_campaign` | Which effort is it part of? | `spring_workshops` | Always                         |
| `utm_content`  | Which post or button?       | `reel_kiln`        | When you want to compare posts |
| `utm_term`     | Which paid keyword?         | `pottery class`    | Only for ads in search         |

Google asks you to [always use the first three](https://support.google.com/analytics/answer/10917952). If one is missing, reports show "(not set)" in its place. There are a few more, such as `utm_id` for a campaign number, which small teams can ignore.

## A naming scheme you can copy

The labels are free text, so Analytics will accept anything. That is the trouble. `Instagram`, `instagram` and `ig` become three different sources, because [values are case sensitive](https://support.google.com/analytics/answer/10917952).

Agree on this once and keep it in a shared file:

| Parameter      | Rule                                             | Allowed values                                                                                                          |
| -------------- | ------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------- |
| `utm_source`   | The network's full name                          | `instagram`, `facebook`, `tiktok`, `youtube`, `linkedin`, `x`, `threads`, `bluesky`, `pinterest`, `telegram`, `discord` |
| `utm_medium`   | `social` for normal posts, `paid_social` for ads | `social`, `paid_social`                                                                                                 |
| `utm_campaign` | Topic, then date if it repeats                   | `spring_workshops`, `newsletter`, `sale_2027_11`, `always_on`                                                           |
| `utm_content`  | Format, then a short name                        | `reel_kiln`, `story_sale`, `bio`, `pinned`, `comment`                                                                   |

And four rules for everything:

- Lower case only
- Underscores and no spaces. A space turns into `%20` or a plus sign
- No accents or symbols
- No personal data. The address is visible to everyone who gets the link

### Why the medium should be "social"

Google Analytics sorts visits into groups such as Organic Social and Email. A visit counts as [Organic Social](https://support.google.com/analytics/answer/9756891) when the source is on Google's list of social sites, or when the medium is one of these words: `social`, `social-network`, `social-media`, `sm`, `social network`, `social media`.

That list is useful for newer networks. If you write `utm_medium=social`, the visit lands in the right group even if Google has never heard of the network. If you invent a medium such as `post` or `story`, it may end up under "Unassigned". For ads, a medium that starts with `paid`, such as `paid_social`, puts the visit under Paid Social as long as Google knows the source as a social site.

## How to build the links

### By hand

1. Copy the address of the page you want to link to.
2. Add a question mark. If the address already has one, add "&" instead.
3. Add the labels, each joined with "&".
4. If the address ends with an anchor such as `#prices`, the labels go before it.
5. Open the link once in a private window and check that the page loads.

### With a form

Google offers a free [Campaign URL Builder](https://ga-dev-tools.google/campaign-url-builder/). You fill in the fields, and it puts the address together.

### With a spreadsheet

This is the best way for a team, because the sheet is also your record. Put the page in A, source in B, medium in C, campaign in D and content in E:

```text
=A2&"?utm_source="&LOWER(B2)&"&utm_medium="&LOWER(C2)&"&utm_campaign="&LOWER(D2)&"&utm_content="&LOWER(E2)
```

`LOWER` fixes capital letters for you. Give column B a drop-down list with the allowed names, and nobody can invent a new one.

## Put the tagged link into your posts

1. Paste the tagged address into the sheet or a note, one line per network.
2. In PostMovo, choose **New connection** on the **Connections** page and connect your networks, for example [LinkedIn](/channels/linkedin), [Facebook](/channels/facebook) and [Telegram](/channels/telegram).
3. Choose **Create post**, choose the channels and write the post.
4. Open each network's row, turn on **Write a different text** and paste the link with that network's name as the source.
5. If you own a domain, choose **Track** when the composer asks. Readers then see a short link such as `go.example.com/spring`, and [the click report](https://postmovo.com/docs/guides/tracked-links) shows clicks per channel, countries and devices. The UTM labels stay intact behind it.
6. Choose **Queue** under **When to post**. Next week, the visits stand in Google Analytics under their own names.

{{status:linkedin,facebook}}

[Schedule your first tagged post for free](https://app.postmovo.com/register)

## Where to put them

| Place                         | Tag it like this                                                 |
| ----------------------------- | ---------------------------------------------------------------- |
| Link in your bio              | `utm_content=bio`, one link per network                          |
| Link in a post                | `utm_content` with the name of the post                          |
| Story link                    | `utm_content=story_` and the topic                               |
| Pinned post or comment        | `utm_content=pinned` or `comment`                                |
| Video description             | `utm_content` with a short name of the video                     |
| A partner's or creator's post | `utm_source` is the network, `utm_content` is the partner's name |
| Flyer with a QR code          | `utm_source=flyer`, `utm_medium=print`                           |

The bio link is the one to start with. It takes five minutes and stays in place for months. What to write around it is covered for [Instagram](/blog/instagram-bio-ideas-for-business) and [TikTok](/blog/link-in-tiktok-bio).

## How to read them in Google Analytics 4

1. In Google Analytics, open Reports and choose [Acquisition › Traffic acquisition](https://support.google.com/analytics/answer/12923437).
2. The table starts with the default channel group. Organic Social is one of the rows.
3. Change the dimension at the top of the first column to **Session source / medium**. Now you see `instagram / social` next to `youtube / social`.
4. Change it to **Session campaign** to compare campaigns.
5. For single posts, add **Session manual ad content** as a second dimension with the plus sign. That is where `utm_content` appears.
6. Look at the key events column to see which visits led to a booking or an order. Mark the action as a [key event](https://support.google.com/analytics/answer/9267568) first, or the column stays empty.

If you do not find the report in your menu, type "Traffic acquisition" into the search field at the top. The menu can be changed per account.

An example of what you can then see:

| Session source / medium | Sessions | Bookings | Rate |
| ----------------------- | -------- | -------- | ---- |
| `instagram / social`    | 420      | 6        | 1.4% |
| `youtube / social`      | 95       | 7        | 7.4% |
| `telegram / social`     | 60       | 5        | 8.3% |

These numbers are invented, but the pattern is worth looking for. The network with the most visits is not always the one that brings customers. [Choosing KPIs](/blog/social-media-kpis) shows how to turn such numbers into a target, and they fit into [a one-page monthly report](/blog/social-media-report-template).

## Short links and tracked links

A UTM link is long and ugly. In a post it looks like spam, and on networks that count links in full it eats your characters. There are three ways around it:

- **Hide it behind a button or a link card,** where the network shows only the domain.
- **Use a short link** that forwards to the long address. The labels arrive intact as long as the service passes on the full address. Test it once.
- **Use a short address on your own domain,** such as `example.com/spring`, that forwards to the tagged page.

UTM labels and link counting answer different questions. UTM labels show what visitors did on your site. A tracked short link shows how many people clicked, even if the page belongs to someone else and you cannot see its statistics.

In PostMovo you use both together. Every channel gets its own short link on a subdomain you own, such as `go.example.com`, and the Links page shows clicks per day and referring sites. A workspace admin connects the domain once.

## Mistakes to avoid

- **UTM labels on links inside your own site.** The labels say how somebody arrived. On your menu or a banner on your home page, they claim that the visitor came from your own banner, and the real origin gets blurred. Use events for clicks inside your site.
- **Mixed spelling.** `Facebook`, `facebook` and `fb` are three rows. Fix it in the spreadsheet and not in the report, because old data cannot be renamed.
- **The network as the medium.** `utm_medium=instagram` breaks the grouping. The network is the source.
- **A campaign name per post.** Then every campaign has one visit. The post goes into `utm_content`.
- **Copying the address from your browser.** If you opened a tagged link yourself, the labels are still in the address bar. Remove everything after the question mark before you share it elsewhere.
- **Expecting a full count.** Visitors who decline analytics cookies or use a blocker may be missing. Networks also count clicks in their own way. Compare posts with each other and do not expect two systems to agree.

## Frequently asked questions

### What does UTM stand for?

Urchin Tracking Module. Urchin was the statistics program that Google bought and turned into Google Analytics. The name stayed.

### Are UTM parameters free?

Yes. They are text in an address. You need no tool and no account, only a statistics program on your website that reads them, and most do.

### Do UTM links hurt SEO?

Links from social posts are not a problem. Avoid them inside your own site, and let each page name its clean address as the canonical one, which most website systems do by themselves.

### Should I use UTM links on every social media post?

On every post that links to your website, yes, if you want to compare posts. If that is too much work, tag the bio link and the links of real campaigns.

### Why does my social traffic show up as direct?

Because the app opened the page without saying where the visitor came from, and the link had no labels. Tagged links solve it for your own posts. Links that others share by copy and paste stay a mystery.
