import { beforeEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { goBack, openWindow } from '#lib/test-fixtures/window-over-page.svelte.ts';
import ComposerModal from './composer-modal.svelte';
import '../../../routes/layout.css';

// The calendar with a new post open over it.
const goto = vi.hoisted(() => vi.fn());
const navigations = vi.hoisted(() => new Set<(navigation: { shallow: boolean }) => void>());
// SvelteKit gives a component its address and its navigation as modules.
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/state', () => import('#lib/test-fixtures/window-over-page.svelte.ts'));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('$app/navigation', () => ({
	goto,
	replaceState: vi.fn(),
	beforeNavigate: vi.fn(),
	afterNavigate: vi.fn(),
	onNavigate: (hear: (navigation: { shallow: boolean }) => void) => navigations.add(hear)
}));
// oxlint-disable-next-line anti-slop/no-module-mocking
vi.mock('./composer-modal-body.svelte', () => import('./composer-modal-body.fixture.svelte'));

const words = 'Winter blend is back. Orange peel, cocoa.';
const text = page.getByRole('textbox', { name: 'Text' });
const closing = ['https://app.example/calendar', { replace: true, reset: false }];

beforeEach(() => {
	openWindow();
	navigations.clear();
	goto.mockReset();
	goto.mockImplementation(async (_href: string, options?: { shallow?: boolean }) => {
		if (options?.shallow) openWindow();
	});
});

it('keeps the post on screen until the page lets the window go', async () => {
	render(ComposerModal);
	await text.fill(words);

	// The draft is still being saved, or its author chose to keep editing: the address stays.
	await userEvent.keyboard('{Escape}');
	await expect.poll(() => goto.mock.calls).toEqual([closing]);
	await expect.element(text).toHaveValue(words);
	expect(document.querySelector('[data-testid="composer-modal"]')?.getAttribute('data-state')).toBe(
		'open'
	);
});

it('leaves by Back like by its Close button while the post holds unsaved work', async () => {
	render(ComposerModal);
	await text.fill(words);

	goBack();
	await expect
		.poll(() => goto.mock.calls)
		.toEqual([['https://app.example/', { shallow: true }], closing]);
	await expect.element(text).toHaveValue(words);

	// Saved, or given up by its author: the guards let the navigation through.
	for (const hear of navigations) hear({ shallow: false });
	goBack();
	await expect.element(text).not.toBeInTheDocument();
	expect(goto).toHaveBeenCalledTimes(2);
});

it('closes at once by Back when nothing is lost', async () => {
	render(ComposerModal);
	await expect.element(text).toHaveValue('Winter blend is back.');

	goBack();
	await expect.element(text).not.toBeInTheDocument();
	expect(goto).not.toHaveBeenCalled();
});
