interface Pages {
	failed: boolean;
	pending: boolean;
	more: boolean;
	pages: number;
	limit: number;
}

type Progress = 'complete' | 'pending' | 'incomplete';

/** Every publication bucket must finish, not just the sent-post list. */
export function matchingSelectionProgress(lists: readonly Pages[]): Progress {
	if (lists.some((list) => list.failed || (list.more && list.pages >= list.limit)))
		return 'incomplete';
	return lists.some((list) => list.pending || list.more) ? 'pending' : 'complete';
}

/** A delayed completion cannot select posts in a different view or workspace. */
export function finishMatchingSelection(
	requestedScope: string,
	currentScope: string,
	progress: Progress
): Progress | 'obsolete' {
	return requestedScope === currentScope ? progress : 'obsolete';
}
