import { page, userEvent } from 'vitest/browser';
import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import WhenToPost from './when-to-post.svelte';

const props = {
	date: undefined,
	time: null,
	timeZone: 'UTC',
	onTiming: vi.fn(),
	onDate: vi.fn(),
	onTimeZone: vi.fn()
};

it('says that a date is missing once the picker was closed without one', async () => {
	await render(WhenToPost, { ...props, timing: 'schedule' });
	const field = page.getByTestId('date-time-field');
	const missing = page.getByRole('alert');
	await expect.element(field).toBeVisible();
	expect(missing.query()).toBeNull();

	await field.click();
	await expect.element(page.getByTestId('date-time-field-time')).toHaveValue('09:00');
	expect(missing.query()).toBeNull();
	await userEvent.keyboard('{Escape}');

	await expect.element(missing).toHaveTextContent('Pick a date and time');
	await expect.element(field).toHaveAttribute('aria-invalid', 'true');
});

it('asks for no date where one is optional', async () => {
	await render(WhenToPost, { ...props, timing: 'draft' });
	await page.getByTestId('date-time-field').click();
	await userEvent.keyboard('{Escape}');
	await expect.element(page.getByTestId('date-time-field-time')).not.toBeInTheDocument();
	expect(page.getByRole('alert').query()).toBeNull();
});
