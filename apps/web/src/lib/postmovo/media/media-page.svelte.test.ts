import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { client } from '#lib/api/client.ts';
import { clearPage, inApp, serve } from '../kit/page.test-support.ts';
import MediaPage from './media-page.svelte';
import '../../../routes/layout.css';

const file = (id: string, name: string, more = {}) => ({
	id,
	original_filename: name,
	mime_type: 'image/jpeg',
	size: 2048,
	width: 1200,
	height: 800,
	url: '',
	thumbnail_url: '',
	alt_text: '',
	created_at: '2026-12-20T09:00:00Z',
	tags: ['studio'],
	is_favorite: false,
	usage_count: 0,
	can_delete: true,
	source: 'upload',
	processing_status: 'ready',
	analysis_status: 'ready',
	duration_ms: 0,
	...more
});
const files = ['one', 'two', 'three', 'four'].map((name) => file(name, `${name}.jpg`));
const show = (media = files) => {
	serve({
		'/media': { media, total: media.length },
		'/media/tags': { can_edit: true, tags: [{ id: 'studio', name: 'Studio', item_count: 4 }] },
		'/media/{id}/usage': { usage: [] }
	});
	return render(MediaPage, {}, inApp);
};
/** The last request for the list. */
const asked = () =>
	vi
		.mocked(client.GET)
		.mock.calls.map((call) => JSON.stringify(call))
		.filter((call) => call.startsWith('["/media",'))
		.at(-1);

beforeEach(async () => {
	localStorage.clear();
	await page.viewport(1200, 900);
});
afterEach(clearPage);

it('chooses a range of files, and the toolbar gives way to what can be done with them', async () => {
	await show();
	const box = (name: string) => page.getByRole('checkbox', { name: `Select ${name}.jpg` });
	await box('one').click();
	await box('three').click({ modifiers: ['Shift'] });
	await expect.element(page.getByText('3 selected')).toBeVisible();
	expect(page.getByTestId('media-toolbar').elements()).toHaveLength(0);
	await expect.element(box('four')).not.toBeChecked();
	await userEvent.keyboard('{Escape}');
	await expect.element(page.getByTestId('media-toolbar')).toBeVisible();
	await expect.element(box('one')).not.toBeChecked();
});

it('opens the details of a file, and the arrow keys go through the list', async () => {
	await show();
	await page.getByRole('button', { name: 'Open details for one.jpg' }).click();
	const drawer = page.getByRole('dialog');
	await expect.element(drawer.getByRole('heading', { name: 'one.jpg' })).toBeVisible();
	await userEvent.keyboard('{ArrowRight}');
	await expect.element(drawer.getByRole('heading', { name: 'two.jpg' })).toBeVisible();
	await expect.element(drawer.getByText('2 of 4')).toBeVisible();
});

it('asks for files with a tag or without one, never both', async () => {
	await show();
	const tags = page.getByTestId('media-tags');
	await tags.click();
	await page.getByRole('menuitemcheckbox', { name: /^Studio/ }).click();
	await expect.poll(asked).toContain('studio');
	await page.getByRole('menuitemcheckbox', { name: 'Untagged' }).click();
	await expect.poll(asked).toContain('"untagged":true');
	expect(asked()).not.toContain('studio');
});

it('offers files in the trash only their way back', async () => {
	const restore = vi.spyOn(client, 'POST').mockResolvedValue({
		data: undefined,
		response: new Response(null, { status: 204 })
	});
	await show([file('old', 'old.jpg', { trashed_at: '2026-12-24T09:00:00Z' })]);
	await page.getByTestId('media-place').click();
	await page.getByRole('menuitemradio', { name: 'Trash' }).click();
	await expect.element(page.getByRole('button', { name: 'Restore' })).toBeVisible();
	expect(page.getByTestId('media-add').elements()).toHaveLength(0);
	await page.getByRole('button', { name: 'Restore' }).click();
	expect(restore.mock.calls[0]?.[0]).toContain('/media/');
	expect(JSON.stringify(restore.mock.calls[0]?.[1])).toContain('old');
});

it('shows deleted files without offering impossible file operations', async () => {
	await show([
		file('gone', 'gone.mp4', {
			mime_type: 'video/mp4',
			processing_status: 'failed',
			analysis_status: 'deleted',
			size: 0
		}),
		file('failed', 'failed.mp4', {
			mime_type: 'video/mp4',
			processing_status: 'failed',
			analysis_status: 'failed'
		})
	]);
	const gone = page.getByTestId('media-card').filter({ hasText: 'gone.mp4' });
	const failed = page.getByTestId('media-card').filter({ hasText: 'failed.mp4' });
	await expect.element(gone.getByText('Deleted 90 days after your plan ended.')).toBeVisible();
	expect(gone.getByRole('button', { name: 'Try again' }).elements()).toHaveLength(0);
	await expect.element(failed.getByRole('button', { name: 'Try again' })).toBeVisible();
	await gone.getByRole('button', { name: 'Open details for gone.mp4' }).click();
	const drawer = page.getByRole('dialog');
	await expect.element(drawer.getByRole('heading', { name: 'gone.mp4' })).toBeVisible();
	expect(drawer.getByRole('button', { name: 'Use in post' }).elements()).toHaveLength(0);
	expect(drawer.getByRole('button', { name: 'Try again' }).elements()).toHaveLength(0);
});

it('does not silently discard deleted files from a mixed Use in post selection', async () => {
	await show([file('gone', 'gone.jpg', { analysis_status: 'deleted', size: 0 }), files[0]]);
	await page.getByRole('checkbox', { name: 'Select gone.jpg' }).click();
	await page.getByRole('checkbox', { name: 'Select one.jpg' }).click();
	await expect.element(page.getByRole('button', { name: 'Use in post' })).toBeDisabled();
	await page.getByRole('checkbox', { name: 'Select gone.jpg' }).click();
	await expect.element(page.getByRole('button', { name: 'Use in post' })).toBeEnabled();
});
