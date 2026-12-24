import { CalendarDate } from '@internationalized/date';
import { QueryClientProvider } from '@tanstack/svelte-query';
import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { browserTimezone } from '#lib/browser-timezone.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import ComposerScheduleDialog from './composer-schedule-dialog.svelte';
import '../../routes/layout.css';

function open(timezone: string) {
	return render(
		ComposerScheduleDialog,
		{
			open: true,
			workspaceId: 'w',
			timezone,
			timeSlots: ['09:00'],
			weekStartsOn: 1,
			selectedDate: new CalendarDate(2099, 1, 15),
			selectedTime: '09:00',
			onSuggest: vi.fn(),
			onSchedule: vi.fn()
		},
		{ wrapper: QueryClientProvider, wrapperProps: { client: queryClient } }
	);
}

it('names the time on this device when the workspace runs in another zone', async () => {
	await page.viewport(1280, 900);
	// No machine that runs the tests is set to UTC+14.
	await open('Pacific/Kiritimati');
	await expect.element(page.getByTestId('schedule-elsewhere')).toBeVisible();
	await expect.element(page.getByText('Kiritimati', { exact: false })).toBeVisible();
	// Typing a time stays the first thing the dialog offers.
	await expect
		.element(page.getByLabelText(m.compose_schedule_time(), { exact: true }))
		.toHaveFocus();
});

it('says a time once when both clocks agree', async () => {
	await open(browserTimezone());
	await expect.element(page.getByTestId('schedule-dialog-shell')).toBeVisible();
	await expect.element(page.getByTestId('schedule-elsewhere')).not.toBeInTheDocument();
});
