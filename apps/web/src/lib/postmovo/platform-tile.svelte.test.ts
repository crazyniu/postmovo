import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import Host from './platform-tile-host.fixture.svelte';
import '../../routes/layout.css';

it('keeps badge marks inside their tile where the host sizes every svg', async () => {
	for (const platform of ['tiktok', 'facebook']) {
		const view = render(Host, { platform });
		const host = page.getByTestId('host').element();
		const svg = host.querySelector('svg');
		expect(svg).not.toBeNull();
		// The sidebar's `[&_svg]:size-4` once blew the 8px mark up past its 12px tile.
		expect(svg?.getBoundingClientRect().width).toBe(8);
		view.unmount();
	}
});
