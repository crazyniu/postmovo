<script lang="ts">
	// The app's insights: the views count up while their line is drawn.
	import { ArrowUpRight, Heart, MessageCircle, Users } from '@lucide/svelte';
	import { cubicOut } from 'svelte/easing';
	import { prefersReducedMotion, Tween } from 'svelte/motion';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocaleTag } from '#lib/i18n.ts';
	import cups from '../photos/cups.webp';

	let { phase }: { phase: 'on' | 'past' | 'idle' } = $props();

	const total = 38_240;
	const views = new Tween(0, { duration: 1700, easing: cubicOut });
	$effect(() => {
		if (prefersReducedMotion.current || phase === 'past') void views.set(total, { duration: 0 });
		else {
			void views.set(0, { duration: 0 });
			if (phase === 'on') void views.set(total, { delay: 350 });
		}
	});

	const line = 'M0 100C24 94 36 74 60 72S98 50 126 50 164 73 188 70 232 20 256 20 298 14 330 5';
	const stats = [
		{ icon: Heart, value: 1906, change: '+8%' },
		{ icon: MessageCircle, value: 143, change: '+31%' },
		{ icon: Users, value: 62, change: '+4%' }
	];
	const channels = [
		{ platform: 'instagram', share: 0.8, value: 21_400 },
		{ platform: 'tiktok', share: 0.46, value: 11_900 },
		{ platform: 'threads', share: 0.2, value: 4900 }
	];
	const number = (value: number) => Math.round(value).toLocaleString(getLocaleTag());
</script>

<div class="ga-head">
	<div><p class="ga-title" dir="auto">{m.postmovo_nav_insights()}</p></div>
	<img class="ga-me" src={cups} alt="" width="44" height="44" />
</div>
<div class="cards">
	<div class="card ga-rise" style:--at="0.1s">
		<p class="total">{number(views.current)}</p>
		<p class="ga-sub" dir="auto">{m.analytics_views()}</p>
		<span class="up ga-pop" style:--at="2.1s"><ArrowUpRight size={16} />12%</span>
		<svg class="chart" viewBox="0 -8 330 124" width="330" height="124" aria-hidden="true">
			<path class="grid" d="M0 14H330M0 58H330M0 102H330" />
			<path class="area" d="{line}V116H0Z" />
			<path class="curve" d={line} pathLength="1" />
			<circle class="dot" cx="327" cy="6" r="6" />
		</svg>
	</div>
	<div class="stats">
		{#each stats as { icon: Icon, value, change }, index (index)}
			<div class="card ga-rise" style:--at="{0.5 + index * 0.12}s">
				<Icon size={20} />
				<p class="value">{number(value)}</p>
				<p class="change">{change}</p>
			</div>
		{/each}
	</div>
	<div class="card ga-rise" style:--at="0.9s">
		{#each channels as { platform, share, value }, index (platform)}
			<div class="channel">
				<PlatformTile {platform} glyph={16} class="size-7 rounded-lg" />
				<span class="track">
					<i style:width="{share * 100}%" style:--at="{1.2 + index * 0.15}s"></i>
				</span>
				<b>{number(value)}</b>
			</div>
		{/each}
	</div>
</div>

<style>
	.cards {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 12px 20px;
	}
	.card {
		position: relative;
		padding: 14px 16px;
		border-radius: 22px;
		background: var(--ga-card);
	}
	.total {
		font: 800 46px/50px var(--ga-display);
		font-variant-numeric: tabular-nums;
		letter-spacing: -0.03em;
	}
	.up {
		position: absolute;
		top: 24px;
		right: 16px;
		display: flex;
		align-items: center;
		gap: 4px;
		padding: 5px 11px;
		border-radius: 14px;
		background: #ddf4e8;
		color: #12794f;
		font-size: 15px;
		font-weight: 600;
	}
	.chart {
		overflow: visible;
		margin-top: 10px;
	}
	.grid {
		stroke: var(--ga-fill);
		stroke-width: 1.5;
	}
	.area {
		fill: #e6dcfb;
		animation: ga-area 0.8s 1.5s backwards;
	}
	.curve {
		fill: none;
		stroke: var(--ga-brand);
		stroke-width: 4;
		stroke-linecap: round;
		stroke-dasharray: 1;
		animation: ga-curve 1.7s cubic-bezier(0.4, 0, 0.3, 1) 0.35s backwards;
	}
	.dot {
		fill: var(--ga-brand);
		stroke: #fff;
		stroke-width: 3;
		transform-origin: 327px 6px;
		animation: ga-dot-in 0.5s cubic-bezier(0.2, 1.8, 0.4, 1) 2s backwards;
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}
	.stats .card {
		padding: 13px 14px;
	}
	.stats :global(svg) {
		color: var(--ga-brand);
	}
	.value {
		margin-top: 5px;
		font: 800 25px/30px var(--ga-display);
		letter-spacing: -0.02em;
	}
	.change {
		color: #12794f;
		font-size: 13px;
		font-weight: 600;
	}
	.channel {
		display: flex;
		align-items: center;
		gap: 12px;
		padding-block: 5px;
		font-size: 15px;
	}
	.channel b {
		width: 56px;
		font-weight: 600;
		text-align: end;
	}
	.track {
		flex: 1;
		height: 11px;
		overflow: hidden;
		border-radius: 6px;
		background: var(--ga-fill);
	}
	.track i {
		display: block;
		height: 100%;
		border-radius: 6px;
		background: var(--ga-brand);
		transform-origin: left;
		animation: ga-grow 0.9s cubic-bezier(0.3, 0.9, 0.3, 1) var(--at) backwards;
	}
	@keyframes ga-area {
		from {
			opacity: 0;
		}
	}
	@keyframes ga-curve {
		from {
			stroke-dashoffset: 1;
		}
	}
	@keyframes ga-dot-in {
		from {
			opacity: 0;
			transform: scale(0);
		}
	}
	@keyframes ga-grow {
		from {
			transform: scaleX(0);
		}
	}
</style>
