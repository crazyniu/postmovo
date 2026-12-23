<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import LinkIcon from '@lucide/svelte/icons/link';
	import PlatformGlyph from '../_components/PlatformGlyph.svelte';
	import { clientIconSrc } from './art';

	// Ways to pass an article on: copy its link, share it to a network, or open it in an AI
	// assistant with a request to read and summarise it.
	let { url, title }: { url: string; title: string } = $props();

	const encoded = $derived(encodeURIComponent(url));
	const ask = $derived(
		encodeURIComponent(`Read ${url} then summarize it and answer questions about the content`)
	);
	const networks = $derived([
		{
			id: 'threads',
			label: 'Threads',
			href: `https://www.threads.net/intent/post?text=${encoded}`
		},
		{
			id: 'facebook',
			label: 'Facebook',
			href: `https://www.facebook.com/sharer/sharer.php?u=${encoded}`
		},
		{
			id: 'linkedin',
			label: 'LinkedIn',
			href: `https://www.linkedin.com/sharing/share-offsite/?url=${encoded}`
		},
		{
			id: 'x',
			label: 'X',
			href: `https://x.com/intent/post?url=${encoded}&text=${encodeURIComponent(title)}`
		},
		{
			id: 'reddit',
			label: 'Reddit',
			href: `https://www.reddit.com/submit?url=${encoded}&title=${encodeURIComponent(title)}`
		}
	]);
	const assistants = $derived([
		{ id: 'chatgpt', label: 'ChatGPT', href: `https://chatgpt.com/?prompt=${ask}` },
		{ id: 'claude', label: 'Claude', href: `https://claude.ai/new?q=${ask}` }
	]);

	let copied = $state(false);
	let resetTimer: ReturnType<typeof setTimeout> | undefined;
	async function copy() {
		try {
			await navigator.clipboard.writeText(url);
		} catch {
			return;
		}
		copied = true;
		clearTimeout(resetTimer);
		resetTimer = setTimeout(() => (copied = false), 2000);
	}
</script>

<!-- Buttons only: the Markdown copy of a page would show them as empty list items. -->
<aside class="pm-share" aria-label="Share this article" data-agent-exclude>
	<ul>
		<li>
			<button type="button" onclick={copy} aria-label={copied ? 'Link copied' : 'Copy link'}>
				{#if copied}<Check aria-hidden="true" />{:else}<LinkIcon aria-hidden="true" />{/if}
			</button>
			<span class="pm-share-status" role="status">{copied ? 'Link copied' : ''}</span>
		</li>
		{#each networks as network (network.id)}
			<li>
				<a
					href={network.href}
					target="_blank"
					rel="nofollow noopener noreferrer"
					aria-label="Share on {network.label}"
				>
					{#if network.id === 'reddit'}
						<svg viewBox="13 13 46 46" aria-hidden="true"
							><path
								fill="currentColor"
								d="M58.3307 35.4955C58.3307 32.671 56.0384 30.3786 53.2138 30.3786C51.822 30.3786 50.594 30.9107 49.6934 31.8113C46.2139 29.3143 41.3836 27.6769 36.062 27.4722L38.3953 16.5425L45.9683 18.139C46.0502 20.0629 47.6467 21.6185 49.6116 21.6185C51.6174 21.6185 53.2548 19.9811 53.2548 17.9753C53.2548 15.9694 51.6174 14.332 49.6116 14.332C48.1788 14.332 46.9508 15.1507 46.3777 16.3788L37.9041 14.5776C37.6585 14.5367 37.4129 14.5776 37.2082 14.7004C37.0035 14.8233 36.8807 15.0279 36.7989 15.2735L34.22 27.4722C28.7756 27.6359 23.9043 29.2324 20.3839 31.8113C19.4833 30.9517 18.2143 30.3786 16.8635 30.3786C14.0389 30.3786 11.7466 32.671 11.7466 35.4955C11.7466 37.5832 12.9746 39.3434 14.7758 40.1621C14.6939 40.6533 14.653 41.1855 14.653 41.7176C14.653 49.5772 23.7815 55.9221 35.0796 55.9221C46.3777 55.9221 55.5062 49.5772 55.5062 41.7176C55.5062 41.1855 55.4653 40.6942 55.3834 40.203C57.0617 39.3843 58.3307 37.5832 58.3307 35.4955ZM23.3312 39.1387C23.3312 37.1329 24.9686 35.4955 26.9744 35.4955C28.9803 35.4955 30.6177 37.1329 30.6177 39.1387C30.6177 41.1445 28.9803 42.7819 26.9744 42.7819C24.9686 42.7819 23.3312 41.1445 23.3312 39.1387ZM43.676 48.7584C41.1789 51.2555 36.4304 51.4192 35.0387 51.4192C33.6469 51.4192 28.8575 51.2146 26.4013 48.7584C26.0329 48.39 26.0329 47.776 26.4013 47.4076C26.7698 47.0392 27.3838 47.0392 27.7522 47.4076C29.3077 48.9631 32.6644 49.5362 35.0796 49.5362C37.4948 49.5362 40.8105 48.9631 42.407 47.4076C42.7754 47.0392 43.3894 47.0392 43.7578 47.4076C44.0444 47.8169 44.0444 48.39 43.676 48.7584ZM43.021 42.7819C41.0152 42.7819 39.3778 41.1445 39.3778 39.1387C39.3778 37.1329 41.0152 35.4955 43.021 35.4955C45.0268 35.4955 46.6642 37.1329 46.6642 39.1387C46.6642 41.1445 45.0268 42.7819 43.021 42.7819Z"
							/></svg
						>
					{:else}
						<PlatformGlyph platform={network.id} class="pm-share-glyph" />
					{/if}
				</a>
			</li>
		{/each}
		{#each assistants as assistant (assistant.id)}
			<li>
				<a
					href={assistant.href}
					target="_blank"
					rel="nofollow noopener noreferrer"
					aria-label="Ask {assistant.label} about this article"
				>
					<span class="pm-share-mark" style:--pm-mark="url({clientIconSrc(assistant.id)})"></span>
				</a>
			</li>
		{/each}
	</ul>
</aside>

<style>
	.pm-share ul {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(0, 1fr);
		max-width: 400px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.pm-share li {
		position: relative;
	}
	.pm-share a,
	.pm-share button {
		display: grid;
		place-items: center;
		width: 100%;
		height: 38px;
		padding: 0;
		border: 0;
		border-radius: 10px;
		background: none;
		color: #9a9a9a;
		cursor: pointer;
		transition:
			color 0.15s,
			background 0.15s;
	}
	.pm-share a:hover,
	.pm-share button:hover {
		color: var(--pm-fg);
		background: rgb(255 255 255 / 0.06);
	}
	.pm-share a:focus-visible,
	.pm-share button:focus-visible {
		outline: 2px solid var(--pm-violet);
		outline-offset: 2px;
	}
	.pm-share :global(svg) {
		width: 20px;
		height: 20px;
	}
	.pm-share :global(.pm-share-glyph) {
		fill: currentColor;
	}
	.pm-share-mark {
		width: 20px;
		height: 20px;
		background: currentColor;
		mask: var(--pm-mark) center / contain no-repeat;
	}
	.pm-share-status {
		position: absolute;
		inset-inline-start: 8px;
		top: 40px;
		font-size: 13px;
		color: var(--pm-ok);
		white-space: nowrap;
		pointer-events: none;
	}
	@media (max-width: 1000px) {
		.pm-share a,
		.pm-share button {
			height: 44px;
		}
		.pm-share-status {
			top: 46px;
		}
	}
</style>
