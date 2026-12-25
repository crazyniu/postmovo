import { CalendarDate } from '@internationalized/date';
import { expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { SocialAccount } from '#lib/api/client.ts';
import AccountTimes from './account-times.svelte';

const account = (id: string, platform: string, name: string) =>
	// SAFETY: the list reads only the ID, the network and the names of an account.
	({ id, platform, account_username: name, display_name: name }) as SocialAccount;
const accounts = [account('a', 'bluesky', 'First'), account('b', 'mastodon', 'Second')];
const props = () => ({
	accounts,
	times: {},
	date: new CalendarDate(2030, 5, 14),
	time: '16:30',
	timeZone: 'UTC',
	onTime: vi.fn(),
	onClear: vi.fn()
});
const field = (name: string) => page.getByRole('button', { name });

it('starts an own time from the time of the post', async () => {
	const given = props();
	await render(AccountTimes, given);
	await expect.element(page.getByRole('listitem')).not.toBeInTheDocument();
	await page.getByRole('switch').click();
	await expect.element(field('Second')).toHaveTextContent('Same as the post');
	await field('Second').click();
	await page.getByRole('button', { name: 'Thursday, May 16, 2030' }).click();
	expect(given.onTime).toHaveBeenCalledWith('b', new CalendarDate(2030, 5, 16), '16:30');
});

it('shows saved own times and takes them away with the switch', async () => {
	const given = props();
	await render(AccountTimes, {
		...given,
		times: { b: '2030-05-20T08:15:00Z' },
		tooSoon: ['b'],
		tooSoonText: 'Too soon'
	});
	await expect.element(page.getByRole('switch')).toBeChecked();
	await expect.element(field('Second')).toHaveTextContent(/May 20.*8:15/);
	await expect.element(page.getByText('Too soon')).toBeVisible();
	await page.getByRole('switch').click();
	expect(given.onClear).toHaveBeenCalledOnce();
});

it('is not offered for a single account', async () => {
	await render(AccountTimes, { ...props(), accounts: accounts.slice(0, 1) });
	await expect.element(page.getByRole('switch')).not.toBeInTheDocument();
});
