import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import PostNetworks from './post-networks.svelte';
import type { PostChannel } from './post-views.ts';
import '../../../routes/layout.css';

const channel = (fields: Partial<PostChannel>): PostChannel => ({
	id: 'one',
	name: 'Little Joy',
	platform: 'mastodon',
	url: '',
	status: 'Scheduled',
	problem: '',
	...fields
});

it('leads to the post where it is out, and opens the details where it is not', async () => {
	const onopen = vi.fn();
	await render(PostNetworks, {
		pictures: true,
		onopen,
		channels: [
			channel({ url: 'https://social.example/@joy/1', status: 'Published' }),
			channel({ id: 'two', platform: 'x', status: 'Failed', problem: 'The text is too long.' })
		]
	});
	const link = page.getByTestId('post-network-link');
	expect(link.elements()).toHaveLength(1);
	await expect.element(link).toHaveAttribute('href', 'https://social.example/@joy/1');
	const refused = document.querySelector<HTMLButtonElement>('button[aria-hidden]');
	expect(refused?.title).toBe('Little Joy · Failed\nThe text is too long.');
	refused?.click();
	expect(onopen).toHaveBeenCalledOnce();
});
