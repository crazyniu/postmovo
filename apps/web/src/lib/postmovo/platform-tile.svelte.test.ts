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

it('gives a thin-lined mark more room and weight, still inside its tile', async () => {
	const view = render(Host, { platform: 'threads' });
	const svg = page.getByTestId('host').element().querySelector('svg');
	expect(svg).not.toBeNull();
	if (!svg) return;
	const width = svg.getBoundingClientRect().width;
	expect(width).toBeGreaterThan(8);
	expect(width).toBeLessThan(12);
	expect(Number.parseFloat(getComputedStyle(svg).strokeWidth)).toBeGreaterThan(0);
	view.unmount();
});

it('draws a mark with its own colours in white', async () => {
	const view = render(Host, { platform: 'slack' });
	const paths = [...page.getByTestId('host').element().querySelectorAll('path')];
	expect(paths).toHaveLength(4);
	for (const path of paths) expect(getComputedStyle(path).fill).toBe('rgb(255, 255, 255)');
	view.unmount();
});
