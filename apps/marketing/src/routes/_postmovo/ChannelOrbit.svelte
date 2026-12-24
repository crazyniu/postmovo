<script lang="ts">
	import type { Snippet } from 'svelte';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { play } from './motion';
	import { assistantChannels, featuredChannels } from './site';

	// Channel bubbles on two rings around a big centre mark: one connection, many channels.
	// The centre shows an agent's mark, a channel, or any custom content passed as children.
	// The pages about assistants show it, so the bubbles are channels an assistant publishes to.
	let { icon, platform, children }: { icon?: string; platform?: string; children?: Snippet } =
		$props();
	const shown = assistantChannels.slice(0, featuredChannels.length);
	const inner = shown.slice(0, 5);
	const outer = shown.slice(5);
	const place = (index: number, count: number, radius: number, offset = 0) => {
		const angle = (index / count) * Math.PI * 2 + offset;
		return `left:${50 + Math.cos(angle) * radius}%;top:${50 + Math.sin(angle) * radius}%`;
	};
</script>

<div class="pm-orbit" aria-hidden="true" use:play>
	<span class="pm-orbit-ring" style="--r:56%"></span>
	<span class="pm-orbit-ring" style="--r:92%"></span>
	<div class="pm-orbit-center">
		{#if children}{@render children()}{:else if icon}<AgentIcon
				{icon}
				size={86}
				tile={false}
			/>{:else if platform}<ChannelTile {platform} size={80} />{:else}<img
				src="/assets/brand/logo-dark.svg"
				alt=""
				width="80"
				height="80"
			/>{/if}
	</div>
	{#each inner as channel, index (channel.slug)}
		<span class="pm-orbit-item" style="{place(index, inner.length, 28, -Math.PI / 2)};--i:{index}">
			<ChannelTile platform={channel.slug} size={22} />
		</span>
	{/each}
	{#each outer as channel, index (channel.slug)}
		<span
			class="pm-orbit-item"
			style="{place(index, outer.length, 46, -Math.PI / 2.6)};--i:{index + inner.length}"
		>
			<ChannelTile platform={channel.slug} size={22} />
		</span>
	{/each}
</div>

<style>
	.pm-orbit {
		position: relative;
		width: min(460px, 100%);
		aspect-ratio: 1;
		margin: 0 auto;
	}
	.pm-orbit-ring {
		position: absolute;
		inset: calc((100% - var(--r)) / 2);
		border-radius: 50%;
		border: 1px solid rgb(255 255 255 / 0.14);
	}
	.pm-orbit-center {
		position: absolute;
		left: 50%;
		top: 50%;
		translate: -50% -50%;
		width: 30%;
		aspect-ratio: 1;
		border-radius: 50%;
		background: #fff;
		display: grid;
		place-items: center;
		overflow: hidden;
		box-shadow:
			0 0 0 10px rgb(255 255 255 / 0.1),
			0 30px 60px -20px rgb(0 0 0 / 0.6);
	}
	.pm-orbit-item {
		position: absolute;
		translate: -50% -50%;
		width: 46px;
		height: 46px;
		border-radius: 50%;
		background: #fff;
		display: grid;
		place-items: center;
		box-shadow: 0 10px 24px -10px rgb(0 0 0 / 0.6);
		animation: pm-bob 5s ease-in-out var(--bob, 0s) infinite;
	}
	/* Every other bubble bobs half a turn out of step. */
	.pm-orbit-item:nth-child(odd) {
		--bob: -2.5s;
	}
	/* Plays once on screen: the rings fade in, the centre pops, then the bubbles pop in around it,
	   inner ring first. The pop uses `scale`, so it runs together with the bob (`translate`). */
	.pm-orbit:global([data-armed]:not([data-seen])) > * {
		opacity: 0;
	}
	.pm-orbit:global([data-seen]) .pm-orbit-ring {
		animation: pm-fade 0.9s var(--pm-ease) both;
	}
	.pm-orbit:global([data-seen]) .pm-orbit-center {
		animation: pm-orbit-pop 0.55s var(--pm-spring) 0.1s both;
	}
	.pm-orbit:global([data-seen]) .pm-orbit-item {
		animation:
			pm-orbit-pop 0.5s var(--pm-spring) calc(var(--i) * 50ms + 300ms) backwards,
			pm-bob 5s ease-in-out var(--bob, 0s) infinite;
	}
	@keyframes pm-orbit-pop {
		from {
			opacity: 0;
			scale: 0.6;
		}
	}
	@keyframes pm-bob {
		50% {
			translate: -50% calc(-50% - 6px);
		}
	}
	@media (max-width: 760px) {
		.pm-orbit-item {
			width: 36px;
			height: 36px;
		}
	}
</style>
