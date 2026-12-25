import { whileSamePerson } from '#lib/query/authorization-boundary.ts';

/** How many posts of a selection are deleted at the same time. */
const atOnce = 4;

/** Deletes each post. One that is refused stops none of the others: it comes back, and why. */
export async function deleteEach<Post>(
	posts: readonly Post[],
	remove: (post: Post) => Promise<void>
): Promise<{ kept: Post[]; causes: unknown[] }> {
	const waiting = whileSamePerson(posts);
	const refused = new Map<Post, unknown>();
	const work = async () => {
		for (const post of waiting) {
			try {
				await remove(post);
			} catch (cause) {
				refused.set(post, cause);
			}
		}
	};
	await Promise.all(Array.from({ length: atOnce }, work));
	const kept = posts.filter((post) => refused.has(post));
	return { kept, causes: kept.map((post) => refused.get(post)) };
}
