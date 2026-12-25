// A post cut into a thread goes back to the one it was, but only while its
// parts say nothing the one post would drop.
import type { PostItem, VariantPost } from '#lib/components/compose/draft-utils.ts';
import type { ComposerSettings } from '#lib/components/compose/settings-types.ts';

interface Parts {
	posts: readonly PostItem[];
	/** Per account, and in it per part. */
	variants: ReadonlyMap<string, Record<string, VariantPost>>;
	/** Per part, and in it per account. */
	settings: Readonly<Record<string, Record<string, ComposerSettings>>>;
	/** The parts that files are on their way to. */
	uploads: readonly string[];
}

export interface Written {
	/** What every account gets, part by part. */
	shared: string;
	/** What one account has for itself, or what is still to come, by its place. */
	own: ReadonlyMap<string, string>;
}

/** The editor may hand back an empty list where there was none. */
const some = <Item>(list: readonly Item[] | undefined) => (list?.length ? list : null);

/** What the author has written in the parts. A copy of the shared words is not an account's own. */
export function writtenIn({ posts, variants, settings, uploads }: Parts): Written {
	const own = new Map<string, string>();
	posts.forEach(({ key }, index) => {
		for (const [account, { [key]: item }] of variants) {
			if (item && !item.contentInherited)
				own.set(
					`text ${account} ${key}`,
					JSON.stringify([item.content, some(item.mentions?.spans)])
				);
			// The first part's files and settings stay with the one post.
			if (index > 0 && item && !item.mediaInherited)
				own.set(`files ${account} ${key}`, JSON.stringify(item.mediaIds));
		}
		if (index === 0) return;
		for (const [account, values] of Object.entries(settings[key] ?? {}))
			if (Object.keys(values).length) own.set(`settings ${account} ${key}`, JSON.stringify(values));
		if (uploads.includes(key)) own.set(`upload ${key}`, '');
	});
	const shared = posts.map(({ id: _, mentions, trackedLinks, ...said }) => [
		said,
		some(mentions?.spans),
		some(trackedLinks)
	]);
	return { shared: JSON.stringify(shared), own };
}

/** Nothing was written, moved or removed since. An account that left takes nothing with it. */
export function saysTheSame(before: Written, now: Written): boolean {
	return (
		before.shared === now.shared &&
		[...now.own].every(([place, value]) => before.own.get(place) === value)
	);
}
