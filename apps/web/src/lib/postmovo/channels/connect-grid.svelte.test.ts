import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import ConnectGrid from './connect-grid.svelte';
import '../../../routes/layout.css';

type Network = { platform: string; name: string; ready: boolean };

it('offers each network with its account kinds and signs in on choice', async () => {
	const onselect = vi.fn();
	const providers: Network[] = [
		{ platform: 'instagram', name: 'Instagram', ready: true },
		{ platform: 'pinterest', name: 'Pinterest', ready: false },
		{ platform: 'youtube', name: 'YouTube', ready: true }
	];
	render(ConnectGrid<Network>, {
		providers,
		key: (provider) => provider.platform,
		testId: (provider) => provider.platform,
		title: (provider) => provider.name,
		enabled: (provider) => provider.ready,
		connecting: () => false,
		note: (provider) => (provider.ready ? '' : 'Waiting for setup'),
		onselect
	});

	const instagram = page.getByTestId('provider-card-instagram');
	await expect.element(instagram).toHaveTextContent('Business, Creator, or Personal');
	await instagram.click();
	expect(onselect).toHaveBeenCalledExactlyOnceWith(providers[0]);

	const pinterest = page.getByTestId('provider-card-pinterest');
	await expect.element(pinterest).toBeDisabled();
	await expect.element(pinterest).toHaveTextContent('Waiting for setup');

	// YouTube shows its own mark rather than an empty brand square.
	const youtube = page.getByTestId('provider-card-youtube');
	await expect.element(youtube).toHaveTextContent('Channel');
	expect(youtube.element().querySelector('svg path')).not.toBeNull();
});
