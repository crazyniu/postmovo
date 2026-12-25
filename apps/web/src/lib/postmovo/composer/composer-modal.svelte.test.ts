import { expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import ComposerModal from './composer-modal.svelte';
import '../../../routes/layout.css';

// The calendar with a new post open over it.
const goto = vi.hoisted(() => vi.fn());
// SvelteKit gives a component its address and its navigation as modules.
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => ({
	page: {
		url: new URL('https://app.example/calendar'),
		route: { id: '/calendar' },
		params: {},
		shallow: { url: new URL('https://app.example/'), route: { id: '/' }, params: {} }
	}
}));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	goto,
	replaceState: vi.fn(),
	beforeNavigate: vi.fn(),
	afterNavigate: vi.fn(),
	onNavigate: vi.fn()
}));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('./composer-modal-body.svelte', () => import('./composer-modal-body.fixture.svelte'));

it('keeps the post on screen until the page lets the window go', async () => {
	render(ComposerModal);
	const text = page.getByRole('textbox', { name: 'Text' });
	await text.fill('Winter blend is back. Orange peel, cocoa.');

	// The draft is still being saved, or its author chose to keep editing: the address stays.
	await userEvent.keyboard('{Escape}');
	await expect
		.poll(() => goto.mock.calls)
		.toEqual([['https://app.example/calendar', { replace: true, reset: false }]]);
	await expect.element(text).toHaveValue('Winter blend is back. Orange peel, cocoa.');
	expect(document.querySelector('[data-testid="composer-modal"]')?.getAttribute('data-state')).toBe(
		'open'
	);
});
