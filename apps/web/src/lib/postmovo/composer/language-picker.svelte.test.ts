import { expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import LanguagePicker from './language-picker.svelte';

const props = { id: 'language', label: 'Language', platform: 'bluesky' };

it('finds a language by its name', async () => {
	const onChange = vi.fn();
	await render(LanguagePicker, { ...props, value: '', onChange });
	const trigger = page.getByRole('combobox', { name: 'Language' });
	await expect.element(trigger).toHaveTextContent('None');
	await trigger.click();
	await page.getByPlaceholder('Search options').fill('germ');
	await page.getByRole('option', { name: 'German' }).click();
	expect(onChange).toHaveBeenCalledWith('de');
});

it('shows the names of several languages and stops at the limit of the network', async () => {
	const onChange = vi.fn();
	await render(LanguagePicker, { ...props, limit: 2, value: 'en, de', onChange });
	await expect.element(page.getByRole('combobox', { name: 'Language' })).toBeDisabled();
	await page.getByRole('button', { name: 'Remove English' }).click();
	expect(onChange).toHaveBeenCalledWith('de');
});
