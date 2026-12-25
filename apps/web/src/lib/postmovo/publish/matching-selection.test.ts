import { expect, it } from 'vitest';
import { finishMatchingSelection, matchingSelectionProgress } from './matching-selection.ts';

const complete = {
	failed: false,
	pending: false,
	more: false,
	pages: 1,
	limit: 10
};
const scope = 'workspace-a:all';
const settle = (buckets: (typeof complete)[], current = scope) =>
	finishMatchingSelection(scope, current, matchingSelectionProgress(buckets));

it('does not finish until independent paginated buckets finish', async () => {
	const draft = { ...complete, more: true, pending: true };
	let finish!: () => void;
	const request = new Promise<void>((resolve) => (finish = resolve));
	const fetched = request.then(() => {
		draft.pending = false;
		draft.more = false;
	});
	expect(settle([complete, draft, complete, complete])).toBe('pending');
	finish();
	await fetched;
	expect(settle([complete, draft, complete, complete])).toBe('complete');
});

it('reports a failed next page rather than pretending the server is exhausted', () => {
	expect(settle([complete, { ...complete, failed: true, more: true }, complete, complete])).toBe(
		'incomplete'
	);
});

it('refuses a truncated published or nonpublished list, but not an exhausted one at the limit', () => {
	expect(
		settle([complete, complete, complete, { ...complete, more: true, pages: 25, limit: 25 }])
	).toBe('incomplete');
	expect(settle([{ ...complete, more: true, pages: 10 }, complete, complete, complete])).toBe(
		'incomplete'
	);
	expect(settle([complete, complete, complete, { ...complete, pages: 25, limit: 25 }])).toBe(
		'complete'
	);
});

it('ignores a delayed successful load in a changed workspace or filter', async () => {
	let finish!: () => void;
	const request = new Promise<void>((resolve) => (finish = resolve));
	let currentScope = scope;
	const result = request.then(() => settle([complete, complete, complete, complete], currentScope));
	currentScope = 'workspace-b:all';
	finish();
	expect(await result).toBe('obsolete');
	expect(settle([complete], 'workspace-a:drafts')).toBe('obsolete');
});
