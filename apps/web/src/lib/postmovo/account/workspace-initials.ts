/** The letters on a workspace's mark when it has no picture: two words at most. */
export function workspaceInitials(name: string | undefined): string {
	const words = (name ?? '').split(/\s+/).filter(Boolean).slice(0, 2);
	return (
		words
			.map((word) => Array.from(word)[0] ?? '')
			.join('')
			.toUpperCase() || 'W'
	);
}
