import { createRawSnippet } from 'svelte';
import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import CalendarDayDrawer from './calendar-day-drawer.svelte';
import { createCalendarDays } from './calendar-days.ts';
import { CalendarMoves } from './calendar-moves.svelte.ts';
import type { CalendarGroup } from './calendar.ts';
import '../../../routes/layout.css';

it('starts at the first post and offers a new one at the hour under the pointer', async () => {
	await page.viewport(1200, 900);
	// SAFETY: a day places its posts by these fields.
	const evening = { key: 'evening', at: '2026-12-26T18:00:00Z' } as CalendarGroup;
	const onnew = vi.fn((event: MouseEvent) => event.preventDefault());
	await render(CalendarDayDrawer, {
		open: true,
		day: '2026-12-26',
		title: 'Saturday, December 26',
		today: '2026-12-25',
		nowMinutes: 0,
		timeZone: 'UTC',
		labels: createCalendarDays(),
		posts: () => [evening],
		ready: true,
		moves: new CalendarMoves(() => ({
			canEdit: true,
			timeZone: 'UTC',
			formatDateTime: (at) => at ?? ''
		})),
		entry: createRawSnippet(() => ({ render: () => '<span>Evening post</span>' })),
		formatTime: (at: string) => at.slice(11, 16),
		newHref: (day: string, minutes: number) => `/?date=${day}&minutes=${minutes}`,
		onnew
	});
	await expect.element(page.getByText('Evening post')).toBeInViewport();

	const column = page.getByTestId('calendar-column');
	const box = column.element().getBoundingClientRect();
	column.element().dispatchEvent(
		new PointerEvent('pointermove', {
			bubbles: true,
			clientX: box.left + 10,
			clientY: box.top + (box.height * 20.6) / 24
		})
	);
	const free = page.getByTestId('calendar-new-at');
	await expect.element(free).toHaveAttribute('href', '/?date=2026-12-26&minutes=1230');
	const link = free.element();
	if (link instanceof HTMLElement) link.click();
	expect(onnew).toHaveBeenCalledOnce();
});
