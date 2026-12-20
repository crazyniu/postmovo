// PostMovo fork: the snippet a workspace adds to every new post.

/**
 * The text a new post starts with: two empty lines to write in, then the
 * snippet marked to be added to new posts, if there is one.
 */
export function autoSnippetText(
	snippets: readonly { body: string; auto_add: boolean }[]
): string | undefined {
	const snippet = snippets.find((item) => item.auto_add);
	return snippet?.body.trim() ? `\n\n${snippet.body.trim()}` : undefined;
}
