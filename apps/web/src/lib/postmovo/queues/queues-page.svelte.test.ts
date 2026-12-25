import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { client } from '#lib/api/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { createPostDates } from '../publish/post-dates.ts';
import { accepted, clearPage, renderPage } from '../kit/page.test-support.ts';
import QueuesPage from './queues-page.svelte';
import '../../../routes/layout.css';

const account = (id: string, display_name: string) => ({
	id,
	display_name,
	platform: 'mastodon',
	account_username: display_name,
	is_active: true
});
const post = (hour: number, channel: string) => ({
	id: `post-${channel}-${hour}`,
	workspace_id: 'workspace-1',
	status: 'scheduled',
	source_text: `${channel} at ${hour}`,
	scheduled_at: `2027-01-02T${String(hour).padStart(2, '0')}:00:00Z`,
	segments: [],
	media: [],
	renditions: [
		{
			id: `rendition-${channel}-${hour}`,
			social_account_id: channel,
			platform: 'mastodon',
			status: 'scheduled'
		}
	]
});
const slot = (day: number, active = true) => ({
	id: `slot-${Math.random()}`,
	local_day_of_week: day,
	is_active: active
});
const show = () =>
	renderPage(QueuesPage, {
		'/accounts': [account('a', 'Little Joy'), account('b', 'Joy Shop')],
		'/social-sets': [],
		'/publications': [
			...Array.from({ length: 12 }, (_, index) => post(20 - index, 'a')),
			post(3, 'b')
		],
		'/posting-schedules': [slot(1), slot(1), slot(4), slot(5, false)],
		'/posting-schedules/channel-settings': { effective_timezone: 'America/New_York' }
	});

beforeEach(() => page.viewport(1280, 1000));
afterEach(clearPage);

const waiting = () =>
	page
		.getByTestId('queues-waiting-post')
		.elements()
		.map((row) => row.querySelector('button')?.textContent?.trim());

it('says how often and in which zone a queue posts, and lists what goes out next', async () => {
	show();
	const row = page.getByTestId('queue').first();
	await expect.element(row).toHaveTextContent('3 · 2 days');
	await expect.element(row).toHaveTextContent('America/New York');
	await expect.poll(waiting).toHaveLength(10);
	expect(waiting().slice(0, 2)).toEqual(['b at 3', 'a at 9']);
	const more = page.getByRole('link', { name: '+3 more' });
	await expect.element(more).toHaveAttribute('href', '/publications?status=scheduled&sort=oldest');

	await page.getByRole('searchbox', { name: 'Search' }).fill('shop');
	await expect.poll(waiting).toEqual(['b at 3']);
});

it('pauses a queue from its row once that is confirmed', async () => {
	const send = vi.spyOn(client, 'POST').mockResolvedValue(accepted({}));
	show();
	await page.getByRole('button', { name: 'More actions' }).first().click();
	await page.getByRole('menuitem', { name: 'Pause queue' }).click();
	const question = page.getByRole('alertdialog');
	await expect.element(question).toHaveTextContent('Little Joy');
	expect(send).not.toHaveBeenCalled();
	await question.getByRole('button', { name: 'Pause queue' }).click();
	expect(send).toHaveBeenCalledExactlyOnceWith('/accounts/{id}/queue/pause', {
		params: { path: { id: 'a' } }
	});
});

it('lists the next time and channels only for the queues that are shown', async () => {
	const first = post(3, 'a');
	renderPage(QueuesPage, {
		'/accounts': [account('a', 'Little Joy'), account('b', 'Joy Shop')],
		'/social-sets': [],
		'/publications': [
			{
				...first,
				source_text: 'Split post',
				renditions: [
					...first.renditions,
					{
						...post(20, 'b').renditions[0],
						schedule_override: post(20, 'b').scheduled_at
					}
				]
			},
			{ ...post(9, 'b'), source_text: 'Shop first' },
			{
				...post(12, 'b'),
				source_text: 'Failed elsewhere',
				status: 'failed',
				actual_run_at: '2027-01-01T08:00:00Z',
				renditions: [
					{ ...first.renditions[0], id: 'rendition-failed', status: 'failed' },
					...post(12, 'b').renditions
				]
			}
		],
		'/posting-schedules': [],
		'/posting-schedules/channel-settings': { effective_timezone: 'UTC' }
	});
	await expect.poll(waiting).toEqual(['Split post', 'Shop first', 'Failed elsewhere']);
	await page.getByRole('searchbox', { name: 'Search' }).fill('shop');
	await expect.poll(waiting).toEqual(['Shop first', 'Failed elsewhere', 'Split post']);
	const split = page.getByTestId('queues-waiting-post').nth(2);
	const dates = createPostDates(workspaceCtx.settings.timezone || 'UTC');
	await expect.element(split).toHaveTextContent(dates.moment(post(20, 'b').scheduled_at));
	await expect.element(split).toHaveTextContent('Joy Shop');
	await expect.element(split).not.toHaveTextContent('Little Joy');
});
