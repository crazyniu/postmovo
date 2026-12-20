import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import NetworkMark from './network-mark.svelte';
import '../../routes/layout.css';

it('draws a mark for every network, YouTube included', async () => {
	// Upstream's icon set draws nothing for YouTube, which left its queue slots and comments unmarked.
	for (const platform of ['youtube', 'tiktok']) {
		const view = render(NetworkMark, { platform });
		const svg = view.container.querySelector('svg');
		expect(svg?.getBoundingClientRect().width, platform).toBe(16);
		view.unmount();
	}
});
