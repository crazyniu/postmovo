/** The letters on a workspace's mark when it has no picture: two words at most, no signs. */
export function workspaceInitials(name: string | undefined): string {
	const words = (name ?? '').split(/\s+/);
	return (
		words
			.flatMap((word) => word.match(/[\p{L}\p{N}]/u)?.[0] ?? [])
			.slice(0, 2)
			.join('')
			.toUpperCase() || 'W'
	);
}
