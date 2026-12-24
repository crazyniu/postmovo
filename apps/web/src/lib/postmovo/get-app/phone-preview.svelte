<script lang="ts" module>
	/** How long each screen plays, in seconds. */
	export const screenTimes = [7.2, 6.6, 6.6, 5.6];
</script>

<script lang="ts">
	// A phone that plays the app's screens, drawn at the size of the design file and scaled to its
	// place. Every animation runs towards the finished screen: `idle` holds its first frame, `on`
	// plays it, and `past` shows the finished screen while it slides away.
	import { CalendarDays, ChartNoAxesColumn, Lightbulb, MessageCircle, Plus } from '@lucide/svelte';
	import Compose from './screens/compose.svelte';
	import Day from './screens/day.svelte';
	import Comments from './screens/comments.svelte';
	import Insights from './screens/insights.svelte';

	interface Props {
		index: number;
		/** The screen that slides away, or -1. */
		leaving: number;
		/** 1 when the next screen comes in from the end side, -1 from the start side. */
		direction: number;
		/** How far a finger has pulled the screens, in widths. */
		drag: number;
		dragging: boolean;
		rtl: boolean;
		width?: number;
		onsettled: () => void;
	}
	let {
		index,
		leaving,
		direction,
		drag,
		dragging,
		rtl,
		width = $bindable(0),
		onsettled
	}: Props = $props();

	const side = $derived(rtl ? -1 : 1);
	/** The app's tabs, each with the screen here that belongs to it. */
	const tabs = [
		{ icon: CalendarDays, screen: 1 },
		{ icon: Lightbulb, screen: -1 },
		{ icon: MessageCircle, screen: 2 },
		{ icon: ChartNoAxesColumn, screen: 3 }
	];

	function placeOf(screen: number): number {
		if (screen === index) return 0;
		if (screen === leaving) return -direction;
		const ahead = (screen - index + screenTimes.length) % screenTimes.length;
		return ahead === screenTimes.length - 1 ? -1 : ahead;
	}
	const phaseOf = (screen: number) =>
		screen === index ? 'on' : screen === leaving ? 'past' : 'idle';
</script>

<div class="phone" style:--tilt="{drag * side * 9}deg" class:dragging>
	<div class="window" bind:clientWidth={width}>
		<div class="glass" dir="ltr" style:transform="scale({width / 402})">
			<div class="status">
				<span>11:20</span><i class="island"></i>
				<svg width="62" height="16" viewBox="0 0 62 16" fill="currentColor">
					<path
						d="M0 11h3v4H0zM5 8.5h3V15H5zM10 5.5h3V15h-3zM15 2h3v13h-3zM24 6.2a11 11 0 0 1 15 0l-1.7 1.9a8.5 8.5 0 0 0-11.6 0zM27.4 9.9a6 6 0 0 1 8.2 0l-4.1 4.6z"
					/>
					<rect x="44" y="3" width="16" height="10" rx="3" />
				</svg>
			</div>
			{#each screenTimes as _, screen (screen)}
				{@const place = placeOf(screen)}
				<div
					class="screen"
					data-phase={phaseOf(screen)}
					style:transform="translateX({(place + drag) * side * 100}%)"
					style:visibility={screen === index ||
					screen === leaving ||
					(drag !== 0 && Math.abs(place) === 1)
						? 'visible'
						: 'hidden'}
					ontransitionend={(event) => {
						if (event.target === event.currentTarget && screen === index) onsettled();
					}}
				>
					{#if screen === 0}<Compose />
					{:else if screen === 1}<Day />
					{:else if screen === 2}<Comments />
					{:else}<Insights phase={phaseOf(screen)} />{/if}
					{#if screen > 0}
						<div class="tabs">
							<div>
								{#each tabs as { icon: Icon, screen: own } (own)}
									<span class:own={own === screen}><Icon size={24} /></span>
								{/each}
							</div>
							<span class="new"><Plus size={28} /></span>
						</div>
					{/if}
				</div>
			{/each}
		</div>
	</div>
</div>

<style>
	.phone {
		width: 100%;
		padding: 2.6%;
		border-radius: 16% / 7.4%;
		background: #0b0714;
		box-shadow:
			0 0 0 1px rgb(255 255 255 / 0.16),
			0 28px 60px -12px rgb(20 4 66 / 0.65);
		transform: perspective(1000px) rotateY(var(--tilt));
		transition: transform 0.55s cubic-bezier(0.3, 0.9, 0.3, 1);
	}
	.window {
		position: relative;
		overflow: hidden;
		aspect-ratio: 402 / 874;
		border-radius: 13.4% / 6.2%;
		background: #f6f5fa;
	}
	.glass {
		--ga-bg: #f6f5fa;
		--ga-card: #fff;
		--ga-fill: #ece9f4;
		--ga-soft: #eee7fc;
		--ga-ink: #17122b;
		--ga-ink2: #5f5876;
		--ga-brand: #612bd3;
		--ga-trail: #d65cfb;
		--ga-text: 'Inter Variable', system-ui, sans-serif;
		--ga-display: 'Manrope Variable', system-ui, sans-serif;

		position: absolute;
		top: 0;
		left: 0;
		width: 402px;
		height: 874px;
		color: var(--ga-ink);
		font: 400 16px/22px var(--ga-text);
		transform-origin: 0 0;
	}
	.status {
		position: absolute;
		inset: 0 0 auto;
		z-index: 1;
		display: flex;
		align-items: center;
		justify-content: space-between;
		height: 56px;
		padding: 4px 26px 0 48px;
		font-weight: 600;
	}
	.island {
		position: absolute;
		top: 12px;
		left: 139px;
		width: 124px;
		height: 36px;
		border-radius: 18px;
		background: #000;
	}
	.screen {
		position: absolute;
		inset: 0;
		padding-top: 60px;
		transition: transform 0.55s cubic-bezier(0.3, 0.9, 0.3, 1);
	}
	.tabs {
		position: absolute;
		right: 16px;
		bottom: 26px;
		left: 16px;
		display: flex;
		gap: 8px;
	}
	.tabs div,
	.tabs .new {
		height: 66px;
		border-radius: 33px;
		box-shadow: 0 6px 22px rgb(23 18 43 / 0.16);
	}
	.tabs div {
		display: flex;
		flex: 1;
		padding: 4px;
		background: var(--ga-card);
	}
	.tabs span {
		display: grid;
		flex: 1;
		place-items: center;
		border-radius: 29px;
		color: var(--ga-ink2);
	}
	.tabs .own {
		background: var(--ga-soft);
		color: var(--ga-brand);
	}
	.tabs .new {
		flex: none;
		width: 66px;
		background: var(--ga-brand);
		color: #fff;
	}
	.dragging,
	.dragging .screen {
		transition: none;
	}

	.screen:global([data-phase='idle']) :global(:is(*, *::before, *::after)) {
		animation-play-state: paused !important;
	}
	.screen:global([data-phase='past']) :global(:is(*, *::before, *::after)) {
		animation: none !important;
	}

	/* What the four screens share. */
	.screen {
		:global(.ga-head) {
			display: flex;
			align-items: center;
			gap: 12px;
			min-height: 52px;
			padding-inline: 20px;
		}
		:global(.ga-head > div:first-child) {
			flex: 0 1 auto;
			margin-inline-end: auto;
		}
		:global(.ga-title) {
			font: 800 30px/36px var(--ga-display);
			letter-spacing: -0.02em;
		}
		:global(.ga-title::first-letter) {
			text-transform: uppercase;
		}
		:global(.ga-sub) {
			color: var(--ga-ink2);
			font-size: 15px;
			line-height: 20px;
		}
		:global(.ga-round) {
			display: grid;
			place-items: center;
			width: 44px;
			height: 44px;
			border-radius: 50%;
			background: var(--ga-card);
		}
		:global(.ga-me) {
			border-radius: 50%;
		}
		:global(.ga-pop) {
			animation: ga-pop 0.5s cubic-bezier(0.2, 1.6, 0.4, 1) var(--at, 0s) backwards;
		}
		:global(.ga-rise) {
			animation: ga-rise 0.6s cubic-bezier(0.2, 0.9, 0.3, 1) var(--at, 0s) backwards;
		}
		:global(.ga-drop) {
			animation: ga-drop 0.6s cubic-bezier(0.25, 1.4, 0.4, 1) var(--at, 0s) backwards;
		}
		:global(.ga-show) {
			animation: ga-show 0.18s var(--at, 0s) backwards;
		}
		:global(.ga-press) {
			animation: ga-press 0.35s var(--at, 0s);
		}
		/* Where a finger touches. */
		:global(.ga-tap) {
			position: absolute;
			top: 50%;
			left: 50%;
			width: 46px;
			height: 46px;
			margin: -23px;
			border-radius: 50%;
			background: rgb(23 18 43 / 0.32);
			opacity: 0;
			animation: ga-tap 0.6s ease-out calc(var(--at) - 0.2s);
		}
	}
	@keyframes -global-ga-pop {
		from {
			opacity: 0;
			transform: scale(0.5);
		}
	}
	@keyframes -global-ga-rise {
		from {
			opacity: 0;
			transform: translateY(36px);
		}
	}
	@keyframes -global-ga-drop {
		from {
			opacity: 0;
			transform: translateY(-46px) rotate(-8deg) scale(1.12);
		}
	}
	@keyframes -global-ga-show {
		from {
			opacity: 0;
		}
	}
	@keyframes -global-ga-press {
		45% {
			transform: scale(0.93);
		}
	}
	@keyframes -global-ga-tap {
		from {
			opacity: 0;
			transform: scale(1.5);
		}
		35% {
			opacity: 1;
			transform: scale(0.85);
		}
		to {
			opacity: 0;
			transform: scale(1.6);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.phone,
		.screen {
			transition: none;
		}
		.screen :global(:is(*, *::before, *::after)) {
			animation: none !important;
		}
	}
</style>
