import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { clearPage, inApp, serve } from '#lib/postmovo/kit/page.test-support.ts';
import LinksPage from './links-page.svelte';
import '../../routes/layout.css';

const navigation = vi.hoisted(() => ({ goto: vi.fn(), replaceState: vi.fn() }));
// SvelteKit gives the page its navigation as a module, and the addresses are what is tested.
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	...navigation,
	beforeNavigate: vi.fn(),
	afterNavigate: vi.fn(),
	onNavigate: vi.fn()
}));

const link = (id: string, title: string) => ({
	id,
	title,
	domain: 'go.example.com',
	slug: id,
	short_url: `https://go.example.com/${id}`,
	destination: `https://example.com/${id}`,
	campaign: '',
	status: 'active',
	created_at: '2026-12-01T09:00:00Z',
	tags: [],
	revision: 1,
	clicks: 12,
	locked: false
});
const links = [link('winter', 'Winter collection'), link('fair', 'Print fair')];
const answers = {
	'/workspaces/{workspace_id}/links': {
		links,
		total: 2,
		domains: [{ id: 'd1', hostname: 'go.example.com', status: 'active', shared: false }],
		default_domain: 'go.example.com',
		can_administer: true,
		cname: 'links.example.net'
	},
	'/workspaces/{workspace_id}/links/report': {
		days: 30,
		clicks: 12,
		updated_at: '2026-12-25T00:00:00Z',
		partial: false,
		daily: [{ day: '2026-12-24', clicks: 12 }],
		links,
		breakdowns: [{ dimension: 'link', label: 'fair', clicks: 12 }],
		placements: [],
		network: []
	}
};
const show = (opened: string) => {
	serve(answers);
	return render(LinksPage, { workspaceId: 'workspace-1', opened }, inApp);
};
const wentTo = () => navigation.goto.mock.calls.map(([address]) => address);

afterEach(() => {
	clearPage();
	navigation.goto.mockClear();
	navigation.replaceState.mockClear();
});

it('opens a link at an address of its own that keeps the search', async () => {
	await show('');
	await page.getByRole('searchbox', { name: 'Search links' }).fill('winter');
	await expect
		.poll(() => navigation.replaceState.mock.calls.at(-1)?.[0])
		.toBe('/analytics/links?q=winter');
	await page.getByRole('button', { name: 'Winter collection' }).click();
	expect(wentTo()).toEqual(['/analytics/links/winter?q=winter']);
});

it('shows the link its address names, and closing leads back to the list', async () => {
	await show('fair');
	const drawer = page.getByTestId('link-drawer');
	await expect.element(drawer.getByRole('heading', { name: 'Print fair' })).toBeVisible();
	await expect
		.element(drawer.getByRole('link', { name: 'https://example.com/fair' }))
		.toBeVisible();
	await userEvent.keyboard('{Escape}');
	await expect.poll(wentTo).toEqual(['/analytics/links']);
});

it('leads from the report about all links to one of them', async () => {
	await show('clicks');
	await page.getByTestId('clicks-drawer').getByRole('button', { name: 'Print fair' }).click();
	expect(wentTo()).toEqual(['/analytics/links/fair']);
});
