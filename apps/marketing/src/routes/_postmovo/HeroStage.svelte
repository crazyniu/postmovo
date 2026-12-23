<script lang="ts">
	import type { Snippet } from 'svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { rest } from './motion';

	// The hero band of the AI-agent pages: copy on the start side, art with floating channel
	// tiles on the end side, all on a gradient of the page's accent colour.
	let {
		accent = '#6a16d1',
		label,
		badge,
		title,
		bullets = [],
		lead,
		actions,
		note,
		art
	}: {
		accent?: string;
		label: string;
		badge: Snippet;
		title: string;
		bullets?: readonly string[];
		lead?: string;
		actions: Snippet;
		note?: Snippet;
		art: Snippet;
	} = $props();

	// Fixed spots around the art, as in a scattered sticker sheet.
	const tiles = [
		{ platform: 'telegram', x: 4, y: 10, r: -8 },
		{ platform: 'x', x: 14, y: 34, r: 6 },
		{ platform: 'youtube', x: 2, y: 58, r: -6 },
		{ platform: 'pinterest', x: 12, y: 82, r: 8 },
		{ platform: 'discord', x: 40, y: 4, r: 6 },
		{ platform: 'facebook', x: 70, y: 6, r: -6 },
		{ platform: 'linkedin', x: 90, y: 16, r: 8 },
		{ platform: 'tiktok', x: 92, y: 42, r: -8 },
		{ platform: 'threads', x: 94, y: 66, r: 6 },
		{ platform: 'instagram', x: 84, y: 88, r: -6 }
	];
</script>

<section class="pm-hstage" style:--accent={accent}>
	<div class="pm-wrap pm-hstage-grid">
		<div class="pm-hstage-copy">
			<span class="pm-hstage-badge pm-enter">{@render badge()}{label}</span>
			<h1 class="pm-enter" style:--i={1}>{title}</h1>
			{#if bullets.length}
				<ul class="pm-enter" style:--i={2}>
					{#each bullets as bullet (bullet)}<li>{bullet}</li>{/each}
				</ul>
			{/if}
			{#if lead}<p class="pm-hstage-lead pm-enter" style:--i={3}>{lead}</p>{/if}
			<div class="pm-hstage-actions pm-enter" style:--i={4}>{@render actions()}</div>
			{#if note}<div class="pm-hstage-note pm-enter" style:--i={5}>{@render note()}</div>{/if}
		</div>
		<div class="pm-hstage-art" aria-hidden="true" use:rest>
			<div class="pm-hstage-centre pm-enter" style:--i={2}>{@render art()}</div>
			{#each tiles as tile, index (tile.platform)}
				<span
					class="pm-hstage-tile"
					style:inset-inline-start="{tile.x}%"
					style:top="{tile.y}%"
					style:--r="{tile.r}deg"
					style:--i={index}><ChannelTile platform={tile.platform} size={34} /></span
				>
			{/each}
		</div>
	</div>
</section>

<style>
	.pm-hstage {
		position: relative;
		overflow: hidden;
		padding: 64px 0 72px;
		background:
			radial-gradient(
				60% 80% at 75% 35%,
				color-mix(in oklab, var(--accent) 70%, transparent),
				transparent 70%
			),
			linear-gradient(
				160deg,
				color-mix(in oklab, var(--accent) 72%, #000) 0%,
				color-mix(in oklab, var(--accent) 52%, #000) 60%,
				color-mix(in oklab, var(--accent) 28%, #0e0e0e) 100%
			);
	}
	.pm-hstage-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 40px;
		align-items: center;
	}
	.pm-hstage-copy {
		display: grid;
		gap: 22px;
		justify-items: start;
	}
	.pm-hstage-badge {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		font-weight: 600;
		font-size: 15px;
	}
	.pm-hstage h1 {
		font-size: clamp(38px, 5vw, 62px);
		line-height: 1.04;
	}
	.pm-hstage ul {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 8px;
		font-size: 17px;
	}
	.pm-hstage li {
		display: flex;
		gap: 12px;
		align-items: baseline;
	}
	.pm-hstage li::before {
		content: '';
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--pm-pink);
		flex: none;
		translate: 0 -3px;
	}
	.pm-hstage-lead {
		font-size: 17.5px;
		line-height: 1.55;
		max-width: 560px;
		color: rgb(255 255 255 / 0.92);
	}
	.pm-hstage-actions {
		display: flex;
		gap: 12px;
		flex-wrap: wrap;
	}
	.pm-hstage-actions :global(.pm-btn:not(.pm-btn--primary)) {
		border-color: rgb(255 255 255 / 0.7);
	}
	.pm-hstage-note {
		font-size: 12.5px;
		line-height: 1.5;
		color: rgb(255 255 255 / 0.75);
		max-width: 520px;
	}
	.pm-hstage-note :global(a) {
		color: inherit;
		text-decoration: underline;
		text-underline-offset: 2px;
	}
	.pm-hstage-art {
		position: relative;
		width: 100%;
		max-width: 520px;
		aspect-ratio: 1.05;
		justify-self: center;
	}
	.pm-hstage-centre {
		position: absolute;
		inset: 16% 18% 10%;
		display: grid;
		place-items: center;
	}
	.pm-hstage-centre :global(img) {
		max-width: 100%;
		max-height: 100%;
		width: auto;
		height: auto;
		filter: drop-shadow(0 28px 36px rgb(0 0 0 / 0.4));
		animation: pm-hstage-float 7s ease-in-out infinite;
	}
	.pm-hstage-tile {
		position: absolute;
		translate: -50% -50%;
		padding: 8px;
		border-radius: 16px;
		background: #fff;
		box-shadow: 0 14px 28px -12px rgb(0 0 0 / 0.55);
		rotate: var(--r);
		animation: pm-hstage-float 6s ease-in-out calc(var(--i) * -0.7s) infinite;
	}
	/* On a full page load the copy and art rise (`.pm-enter`) and the tiles pop in one by one;
	   the pop uses `scale`, so it runs together with the float. */
	:global(html.landing) .pm-hstage-tile {
		animation:
			pm-hstage-pop 0.5s var(--pm-spring) calc(var(--i) * 60ms + 350ms) backwards,
			pm-hstage-float 6s ease-in-out calc(var(--i) * -0.7s) infinite;
	}
	.pm-hstage-tile :global(.pm-tile) {
		display: grid;
	}
	/* The calm loop of the art and the tiles. People who ask for reduced motion get neither this
	   nor the entrance: `site.css` turns all animation off for them. */
	@keyframes pm-hstage-float {
		50% {
			transform: translate3d(0, -10px, 0);
		}
	}
	@keyframes pm-hstage-pop {
		from {
			opacity: 0;
			scale: 0.6;
		}
	}
	@media (max-width: 960px) {
		.pm-hstage-grid {
			grid-template-columns: 1fr;
		}
		.pm-hstage-art {
			max-width: 420px;
		}
	}
	@media (max-width: 640px) {
		.pm-hstage {
			padding: 40px 0 32px;
		}
		.pm-hstage-tile {
			padding: 6px;
			border-radius: 12px;
		}
		.pm-hstage-tile :global(.pm-tile) {
			width: 26px !important;
			height: 26px !important;
		}
	}
</style>
