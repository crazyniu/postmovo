import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { client } from '#lib/api/client.ts';
import FeedsPage from '../feeds/feeds-page.svelte';
import { accepted, clearPage, inApp, serve } from '../kit/page.test-support.ts';
import CreatePage from './create-page.svelte';
import '../../../routes/layout.css';

const idea = (id: string, text: string, draft_text = '') => ({
	id,
	workspace_id: 'workspace-1',
	text,
	draft_text,
	source_url: '',
	source_author: '',
	source_excerpt: '',
	media_ids: [],
	reference_ids: [],
	planned_date: '',
	voice_profile_id: '',
	revision: 3,
	created_at: '2026-12-20T09:00:00Z',
	updated_at: '2026-12-20T09:00:00Z'
});
const ideas = [
	idea('hall', 'Tour of the print hall', 'Doors and machines.'),
	idea('ink', 'Fluorescent ink'),
	idea('fair', 'Print fair')
];
const board = {
	groups: [{ id: 'plan', name: 'Planned', position: 0 }],
	placements: [
		{ item_id: 'ink', group_id: 'plan', position: 0 },
		{ item_id: 'fair', group_id: 'plan', position: 1 }
	]
};
const showBoard = () => {
	serve({
		'/scratchpad': { items: ideas, total: ideas.length },
		'/idea-board': board,
		'/accounts': [],
		'/tags': { tags: [] },
		'/tags/assignments': { posts: [], ideas: [] }
	});
	return render(CreatePage, { workspaceId: 'workspace-1' }, inApp);
};
const card = (name: string) => page.getByRole('button', { name, exact: true });
const group = (name: string) => page.getByRole('region', { name });

beforeEach(() => page.viewport(1200, 900));
afterEach(clearPage);

it('saves the whole new order of the group an idea is dropped in', async () => {
	const send = vi.spyOn(client, 'POST').mockResolvedValue(accepted(board));
	await showBoard();
	await userEvent.dragAndDrop(card('Tour of the print hall'), card('Print fair'), {
		targetPosition: { x: 5, y: 1 }
	});
	await expect.poll(() => JSON.stringify(send.mock.calls)).toContain('/idea-board/place');
	expect(JSON.stringify(send.mock.calls)).toContain(
		'"group_id":"plan","item_ids":["ink","hall","fair"]'
	);
});

it('hides what does not hold the searched words, and then nothing can be dragged', async () => {
	await showBoard();
	await page.getByRole('searchbox', { name: 'Search ideas' }).fill('MACHINES');
	await expect.element(card('Tour of the print hall')).toBeVisible();
	expect(card('Print fair').elements()).toHaveLength(0);
	await expect.element(group('Planned')).toBeVisible();
	expect(document.querySelector('[data-idea="hall"]')?.getAttribute('draggable')).toBe('false');
});

it('saves an idea with what was changed in the drawer', async () => {
	const put = vi.spyOn(client, 'PUT').mockResolvedValue(accepted(ideas[0]));
	await showBoard();
	await card('Tour of the print hall').click();
	const drawer = page.getByTestId('idea-editor');
	await expect
		.element(drawer.getByRole('textbox', { name: 'Post text' }))
		.toHaveValue('Doors and machines.');
	await drawer.getByRole('textbox', { name: 'Title' }).fill('The print hall');
	await drawer.getByRole('button', { name: 'Save idea' }).click();
	await expect.poll(() => put.mock.calls.length).toBe(1);
	const sent = JSON.stringify(put.mock.calls[0]);
	expect(sent).toContain('"text":"The print hall","draft_text":"Doors and machines."');
	expect(sent).toContain('"expected_revision":3');
	await expect.poll(() => drawer.elements()).toHaveLength(0);
});

it('keeps a story of a feed as an idea with where it comes from', async () => {
	const send = vi.spyOn(client, 'POST').mockResolvedValue(accepted(ideas[0]));
	serve({
		'/feeds': {
			feeds: [
				{
					id: 'press',
					url: 'https://press.example/feed',
					title: 'The Press Room',
					item_count: 1,
					last_error: '',
					fetched_at: '2026-12-24T09:00:00Z'
				}
			]
		},
		'/feeds/items': {
			items: [
				{
					id: 'story',
					feed_id: 'press',
					title: 'Screen printing is back',
					url: 'https://press.example/back',
					excerpt: 'In small towns.',
					published_at: '2026-12-24T08:00:00Z'
				}
			]
		}
	});
	await render(FeedsPage, { workspaceId: 'workspace-1' }, inApp);
	await page.getByRole('button', { name: 'Save as idea' }).click();
	await expect.poll(() => send.mock.calls.length).toBe(1);
	const sent = JSON.stringify(send.mock.calls[0]);
	expect(sent).toContain('"text":"Screen printing is back"');
	expect(sent).toContain('"source_url":"https://press.example/back"');
	expect(sent).toContain('"source_author":"The Press Room"');
});
