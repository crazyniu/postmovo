import { afterEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import { AppOffer } from './app-offer.svelte.ts';
import GetAppPage from './get-app-page.svelte';
import '../../../routes/layout.css';

const links = { iphone: 'https://apps.apple.com/app/id1', android: '' };
const address = (path: string) => new URL(path, 'https://app.postmovo.com');

afterEach(() => localStorage.clear());

it('sends a phone to its own store, and says so while that store has no app', async () => {
	const onbrowser = vi.fn();
	const view = await render(GetAppPage, { phone: 'iphone', links, onbrowser });
	await expect
		.element(page.getByRole('link', { name: m.postmovo_get_app_app_store() }))
		.toHaveAttribute('href', links.iphone);
	expect(view.container.querySelectorAll('a')).toHaveLength(1);
	await page.getByRole('button', { name: m.postmovo_get_app_browser() }).click();
	expect(onbrowser).toHaveBeenCalledOnce();
	await view.unmount();

	const android = await render(GetAppPage, { phone: 'android', links, onbrowser });
	await expect.element(page.getByText(m.postmovo_get_app_google_play_soon())).toBeVisible();
	expect(android.container.querySelector('a')).toBeNull();
});

it('goes to the next screen when a finger swipes', async () => {
	const view = await render(GetAppPage, { phone: 'iphone', links, onbrowser: () => {} });
	const stage = view.container.querySelector<HTMLElement>('.stage');
	const phone = view.container.querySelector<HTMLElement>('.phone');
	if (!stage || !phone) throw new Error('The page has no phone');
	await expect.poll(() => phone.getBoundingClientRect().width).toBeGreaterThan(100);
	const swipe = (from: number, to: number) => {
		for (const [type, clientX] of [
			['pointerdown', from],
			['pointermove', (from + to) / 2],
			['pointermove', to],
			['pointerup', to]
		] as const)
			stage.dispatchEvent(
				new PointerEvent(type, { bubbles: true, isPrimary: true, pointerId: 1, clientX })
			);
	};
	stage.setPointerCapture = () => {};
	await expect.element(page.getByText(m.postmovo_get_app_post_title())).toBeVisible();
	swipe(300, 100);
	await expect.element(page.getByText(m.postmovo_get_app_day_title())).toBeVisible();
	swipe(100, 300);
	await expect.element(page.getByText(m.postmovo_get_app_post_title())).toBeVisible();
});

it('opens the languages above the page', async () => {
	await render(GetAppPage, { phone: 'iphone', links, onbrowser: () => {} });
	await page.getByRole('button', { name: m.common_language() }).click();
	const item = page.getByRole('menuitem', { name: 'Deutsch' });
	await expect.element(item).toBeVisible();
	await expect
		.poll(() => {
			const box = item.element().getBoundingClientRect();
			const top = document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2);
			return top !== null && item.element().contains(top);
		})
		.toBe(true);
});

it('covers the web only on a phone whose store has the app, and leaves a refusal alone', () => {
	expect(new AppOffer('iphone', links).covers(address('/calendar'))).toBe(true);
	expect(new AppOffer('iphone', links).covers(address('/invite?token=t'))).toBe(false);
	expect(new AppOffer('android', links).covers(address('/calendar'))).toBe(false);
	expect(new AppOffer(null, links).covers(address('/calendar'))).toBe(false);

	new AppOffer('iphone', links).decline();
	expect(new AppOffer('iphone', links).covers(address('/calendar'))).toBe(false);
	vi.useFakeTimers({ now: Date.now() + 8 * 24 * 60 * 60 * 1000, toFake: ['Date'] });
	expect(new AppOffer('iphone', links).covers(address('/calendar'))).toBe(true);
	vi.useRealTimers();
});
