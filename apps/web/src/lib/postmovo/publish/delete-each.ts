/** How many posts of a selection are deleted at the same time. */
const atOnce = 4;

/** Deletes each post. One that is refused stops none of the others: it comes back with the reason. */
export async function deleteEach<Post>(
	posts: readonly Post[],
	remove: (post: Post) => Promise<void>
): Promise<{ kept: Post[]; cause?: unknown }> {
	const waiting = [...posts];
	const refused = new Map<Post, unknown>();
	const work = async () => {
		for (let post = waiting.shift(); post !== undefined; post = waiting.shift()) {
			try {
				await remove(post);
			} catch (cause) {
				refused.set(post, cause);
			}
		}
	};
	await Promise.all(Array.from({ length: atOnce }, work));
	const kept = posts.filter((post) => refused.has(post));
	return { kept, cause: kept.length ? refused.get(kept[0]!) : undefined };
}
