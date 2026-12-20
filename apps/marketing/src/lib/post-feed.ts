// Atom feeds for the blog and news indexes, built from the same catalogue as their pages.
const siteUrl = 'https://postmovo.com';

interface FeedItem {
	slug: string;
	title: string;
	summary: string;
	date: string;
}

function escapeXml(value: string) {
	return value
		.replaceAll('&', '&amp;')
		.replaceAll('<', '&lt;')
		.replaceAll('>', '&gt;')
		.replaceAll('"', '&quot;')
		.replaceAll("'", '&apos;');
}

export function renderPostAtomFeed(
	section: '/blog' | '/news',
	title: string,
	items: readonly FeedItem[]
) {
	const [newest] = items;
	if (!newest) throw new Error(`${section} has no posts to put in its feed`);
	const indexUrl = `${siteUrl}${section}`;
	const entries = items
		.map((item) => {
			const url = `${indexUrl}/${item.slug}`;
			return `  <entry>
    <title>${escapeXml(item.title)}</title>
    <id>${escapeXml(url)}</id>
    <link href="${escapeXml(url)}" />
    <published>${item.date}T00:00:00Z</published>
    <updated>${item.date}T00:00:00Z</updated>
    <summary type="text">${escapeXml(item.summary)}</summary>
  </entry>`;
		})
		.join('\n');
	return `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>${escapeXml(title)}</title>
  <id>${indexUrl}</id>
  <link href="${indexUrl}" />
  <link href="${indexUrl}.xml" rel="self" type="application/atom+xml" />
  <author><name>PostMovo team</name></author>
  <updated>${newest.date}T00:00:00Z</updated>
${entries}
</feed>
`;
}
