<script lang="ts">
	// PostMovo fork: the page that leads a phone to the app. The app's four screens play like
	// stories: they go on by themselves, a swipe or a tap changes them, a finger that rests stops
	// them. A phone gets its own store; a computer gets both and a code to scan.
	import '@fontsource-variable/manrope/wght.css';
	import { Pause, Play } from '@lucide/svelte';
	import { cubicInOut } from 'svelte/easing';
	import { prefersReducedMotion } from 'svelte/motion';
	import { captureTelemetryEvent } from '@openpost/telemetry';
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
	import LanguageSwitcher from '#lib/components/language-switcher.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getTextDirection } from '#lib/paraglide/runtime.js';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import PhonePreview, { screenTimes } from './phone-preview.svelte';
	import Plane from './plane.svelte';
	import type { Phone } from './phone.ts';
	import { qr } from './qr.ts';
	import { storeLinks, type StoreLinks } from './store-links.ts';

	interface Props {
		/** The phone the page is open on; null on a computer. */
		phone: Phone | null;
		links?: StoreLinks;
		onbrowser: () => void;
	}
	let { phone, links = storeLinks, onbrowser }: Props = $props();

	const freeChannels = 3;
	const stories = [
		{ title: m.postmovo_get_app_post_title, text: m.postmovo_get_app_post_text },
		{ title: m.postmovo_get_app_day_title, text: m.postmovo_get_app_day_text },
		{ title: m.postmovo_get_app_comments_title, text: m.postmovo_get_app_comments_text },
		{ title: m.postmovo_get_app_insights_title, text: m.postmovo_get_app_insights_text }
	];
	const stores = {
		iphone: { get: m.postmovo_get_app_app_store, soon: m.postmovo_get_app_app_store_soon },
		android: { get: m.postmovo_get_app_google_play, soon: m.postmovo_get_app_google_play_soon }
	};
	// The channels a scheduled post flies out to, around the phone.
	const tiles = [
		{ platform: 'instagram', x: 0, y: 25 },
		{ platform: 'tiktok', x: 100, y: 31 },
		{ platform: 'youtube', x: 2, y: 47 },
		{ platform: 'threads', x: 99, y: 53 },
		{ platform: 'linkedin', x: -1, y: 69 },
		{ platform: 'bluesky', x: 101, y: 75 }
	];

	const rtl = $derived(getTextDirection() === 'rtl');
	const side = $derived(rtl ? -1 : 1);
	let index = $state(0);
	let leaving = $state(-1);
	let direction = $state(1);
	let stopped = $state(false);
	let held = $state(false);
	let away = $state(false);
	let phoneWidth = $state(0);

	function show(target: number) {
		if (target === index) return;
		direction = (target - index + stories.length) % stories.length === stories.length - 1 ? -1 : 1;
		leaving = prefersReducedMotion.current ? -1 : index;
		index = target;
	}
	const step = (by: number) => show((index + by + stories.length) % stories.length);

	let touch: { id: number; x: number; since: number } | null = null;
	let dragging = $state(false);
	let drag = $state(0);

	function press(event: PointerEvent) {
		if (!event.isPrimary || event.button !== 0) return;
		touch = { id: event.pointerId, x: event.clientX, since: event.timeStamp };
		held = true;
	}
	function pull(event: PointerEvent & { currentTarget: HTMLElement }) {
		if (event.pointerId !== touch?.id) return;
		const moved = event.clientX - touch.x;
		if (!dragging && Math.abs(moved) > 8) {
			dragging = true;
			event.currentTarget.setPointerCapture(event.pointerId);
		}
		if (dragging) drag = Math.max(-1, Math.min(1, (moved * side) / phoneWidth));
	}
	function release(event: PointerEvent & { currentTarget: HTMLElement }) {
		if (event.pointerId !== touch?.id) return;
		const quick = event.timeStamp - touch.since < 300;
		if (event.type === 'pointerup') {
			if (dragging) {
				if (Math.abs(drag) > (quick ? 0.06 : 0.25)) step(drag < 0 ? 1 : -1);
			} else if (quick) {
				const box = event.currentTarget.getBoundingClientRect();
				const share = (event.clientX - box.left) / box.width;
				step((rtl ? 1 - share : share) < 1 / 3 ? -1 : 1);
			}
		}
		touch = null;
		dragging = held = false;
		drag = 0;
	}

	function leaveFor(store: Phone) {
		away = true;
		captureTelemetryEvent('store opened', {
			store: store === 'iphone' ? 'app_store' : 'google_play'
		});
	}

	/** The page goes up like a curtain. */
	function lift(_node: Element) {
		return {
			duration: prefersReducedMotion.current ? 0 : 520,
			easing: cubicInOut,
			css: (_shown: number, gone: number) => `transform: translateY(${-gone * 100}%)`
		};
	}
</script>

<svelte:head><title>{m.postmovo_get_app_title()}</title></svelte:head>

{#snippet store(kind: Phone)}
	{#if links[kind]}
		<a class="store" href={links[kind]} rel="noreferrer" onclick={() => leaveFor(kind)}>
			<svg class="fetch" width="24" height="24" viewBox="0 0 24 24" aria-hidden="true">
				<path class="arrow" d="M12 3.5v11m-4.5-4.5 4.5 4.5 4.5-4.5" />
				<path d="M4.5 15.5V18A2.5 2.5 0 0 0 7 20.5h10a2.5 2.5 0 0 0 2.5-2.5v-2.5" />
			</svg>
			{stores[kind].get()}
		</a>
	{:else}
		<p class="store soon">{stores[kind].soon()}</p>
	{/if}
{/snippet}

<div class="get-app" class:stopped={stopped || held} data-testid="get-app" out:lift|global>
	<header>
		<span class="brand">
			<Logo width={30} height={30} decorative />
			<PostmovoWordmark class="text-[1.125rem] font-bold tracking-tight" />
		</span>
		<div class="language"><LanguageSwitcher /></div>
	</header>

	<main>
		<h1 class="sr-only">{m.postmovo_get_app_title()}</h1>
		<div class="lines">
			{#each stories as { title, text }, story (story)}
				<div class="line" class:shown={story === index} style:--from={direction * side}>
					<h2>{title()}</h2>
					<p>{text()}</p>
				</div>
			{/each}
		</div>
		<div class="bars">
			{#each stories as { title }, story (story)}
				<button
					type="button"
					aria-label={title()}
					aria-current={story === index ? 'true' : undefined}
					data-state={story === index ? 'on' : story < index ? 'done' : undefined}
					onclick={() => show(story)}
				>
					<i
						style:--time="{screenTimes[story]}s"
						onanimationend={() => {
							if (story === index) step(1);
						}}
					></i>
				</button>
			{/each}
			<button
				type="button"
				class="still"
				aria-label={stopped ? m.postmovo_get_app_play() : m.video_editor_pause()}
				onclick={() => (stopped = !stopped)}
			>
				{#if stopped}<Play size={14} fill="currentColor" />{:else}<Pause
						size={14}
						fill="currentColor"
					/>{/if}
			</button>
		</div>

		<!-- The bars above do the same for a keyboard. -->
		<div
			class="stage"
			role="presentation"
			onpointerdown={press}
			onpointermove={pull}
			onpointerup={release}
			onpointercancel={release}
		>
			<div class="place" aria-hidden="true">
				<svg class="flight" viewBox="0 0 300 300">
					<mask
						id="get-app-trail"
						maskUnits="userSpaceOnUse"
						x="-90"
						y="-20"
						width="420"
						height="340"
					>
						<path
							class="drawn"
							d="M-14 306C66 268 -12 214 22 150S84 34 150 58 236 74 268 32"
							pathLength="1"
						/>
					</mask>
					<path
						class="trail"
						mask="url(#get-app-trail)"
						d="M-14 306C66 268 -12 214 22 150S84 34 150 58 236 74 268 32"
					/>
				</svg>
				<div class="rise">
					<PhonePreview
						bind:width={phoneWidth}
						{index}
						{leaving}
						{direction}
						{drag}
						{dragging}
						{rtl}
						onsettled={() => (leaving = -1)}
					/>
				</div>
				<div class="tiles" class:out={index === 0}>
					{#each tiles as { platform, x, y }, tile (platform)}
						<span
							style:left="{x}%"
							style:top="{y}cqw"
							style:--home-x="{50 - x}cqw"
							style:--home-y="{60 - y}cqw"
							style:--at="{4.75 + tile * 0.09}s"
						>
							<i style:--bob="{2.6 + tile * 0.23}s">
								<PlatformTile {platform} glyph={24} class="size-11 rounded-[13px]" />
							</i>
						</span>
					{/each}
				</div>
				<svg class="flight" viewBox="0 0 300 300" class:away>
					<g
						class="takeoff"
						onanimationend={(event) => {
							if (away && event.target === event.currentTarget) away = false;
						}}
					>
						{#if !away}
							<g class="arrive" style:--turn={index % 2 ? 'ga-swoop-a' : 'ga-swoop-b'}>
								<g class="swoop"><g class="bob"><Plane size={50} /></g></g>
							</g>
						{:else}
							<g transform="translate(268 32) rotate(-53)"><Plane size={50} /></g>
						{/if}
					</g>
				</svg>
			</div>
		</div>

		<div class="dock">
			{#if phone}
				{@render store(phone)}
				<p class="note">{m.postmovo_get_app_note({ count: freeChannels })}</p>
			{:else}
				<div class="scan">
					<svg
						viewBox="-3 -3 {qr.size + 6} {qr.size + 6}"
						width="148"
						height="148"
						aria-hidden="true"
					>
						<path d={qr.path} fill="#17122b" />
					</svg>
					<div>
						<p>{m.postmovo_get_app_scan()}</p>
						<p class="note">{m.postmovo_get_app_note({ count: freeChannels })}</p>
					</div>
				</div>
				<div class="both">{@render store('iphone')}{@render store('android')}</div>
			{/if}
			<button type="button" class="browser" onclick={onbrowser}>
				{m.postmovo_get_app_browser()}
			</button>
		</div>
	</main>
</div>

<style>
	:global(html:has(.get-app)) {
		background: #35108a;
		scrollbar-gutter: auto;
	}

	.get-app {
		--sheet: #fff;
		--sheet-ink: #17122b;
		--sheet-ink2: #5f5876;
		--key: #612bd3;
		--key-ink: #fff;

		position: fixed;
		inset: 0;
		/* Below the menus, which open at 50. */
		z-index: 40;
		display: flex;
		flex-direction: column;
		overflow: hidden auto;
		overscroll-behavior: contain;
		background: linear-gradient(160deg, #7c3aed, #5f27d0 50%, #35108a);
		color: #fff;
		font-family: 'Inter Variable', system-ui, sans-serif;
		-webkit-tap-highlight-color: transparent;
	}
	header {
		display: flex;
		flex: none;
		align-items: center;
		justify-content: space-between;
		padding: max(10px, env(safe-area-inset-top)) 16px 4px 20px;
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 9px;
	}
	.brand :global(.postmovo-wordmark-accent) {
		fill: #fff;
	}
	.language {
		--background: rgb(255 255 255 / 0.14);
		--foreground: #fff;
		--border: rgb(255 255 255 / 0.28);
	}
	.language :global(button) {
		justify-content: center;
		min-width: 44px;
		min-height: 44px;
	}

	main {
		display: grid;
		flex: 1 0 auto;
		grid-template-rows: auto auto minmax(190px, 1fr) auto;
	}

	.lines {
		display: grid;
		padding: 8px 20px 0;
		animation: ga-lines 0.7s cubic-bezier(0.2, 0.9, 0.3, 1) 0.35s backwards;
	}
	.line {
		grid-area: 1 / 1;
		visibility: hidden;
		opacity: 0;
		transform: translateX(calc(var(--from) * -28px));
		transition:
			opacity 0.2s,
			transform 0.45s cubic-bezier(0.3, 0.9, 0.3, 1),
			visibility 0s 0.2s;
	}
	.line.shown {
		visibility: visible;
		opacity: 1;
		transform: none;
		transition-delay: 0.12s, 0.08s, 0s;
	}
	@starting-style {
		.line.shown {
			opacity: 0;
		}
	}
	h2 {
		font:
			800 clamp(1.625rem, 7.8vw, 2.125rem) / 1.16 'Manrope Variable',
			system-ui,
			sans-serif;
		letter-spacing: -0.02em;
		overflow-wrap: anywhere;
		word-break: keep-all;
		text-wrap: balance;
	}
	.line p {
		margin-top: 6px;
		color: #e6dcfb;
		font-size: 1rem;
		line-height: 1.45;
		text-wrap: pretty;
	}

	.bars {
		display: flex;
		align-items: center;
		gap: 6px;
		padding-inline: 20px 8px;
	}
	.bars button {
		display: grid;
		flex: 1;
		align-items: center;
		height: 44px;
		border-radius: 8px;
		outline-offset: -8px;
	}
	.bars button:not(.still)::before {
		grid-area: 1 / 1;
		height: 4px;
		border-radius: 2px;
		background: rgb(255 255 255 / 0.28);
		content: '';
	}
	.bars i {
		grid-area: 1 / 1;
		height: 4px;
		border-radius: 2px;
		background: #fff;
		transform: scaleX(0);
		transform-origin: left;
	}
	:global([dir='rtl']) .bars i {
		transform-origin: right;
	}
	.bars [data-state='done'] i {
		transform: none;
	}
	.bars [data-state='on'] i {
		animation: ga-time var(--time) linear forwards;
	}
	.bars .still {
		flex: none;
		justify-items: center;
		width: 40px;
		color: #fff;
	}
	button:focus-visible,
	a:focus-visible {
		outline: 3px solid #f0abfc;
	}

	.stage {
		position: relative;
		z-index: 2;
		contain: layout;
		container-type: size;
		margin-bottom: -28px;
		clip-path: inset(-100vh -100vw 0);
		cursor: grab;
		touch-action: pan-y;
		user-select: none;
		-webkit-touch-callout: none;
	}
	.stage:active {
		cursor: grabbing;
	}
	.stage :global(img) {
		pointer-events: none;
	}
	.place {
		position: absolute;
		top: 14px;
		left: 50%;
		width: min(290px, 70cqw, 84cqh);
		container-type: inline-size;
		transform: translateX(-50%);
	}
	.place::after {
		display: block;
		padding-top: 212%;
		content: '';
	}
	.rise {
		position: absolute;
		inset: 0 0 auto;
		animation: ga-in 0.95s cubic-bezier(0.2, 1.15, 0.35, 1) 0.15s backwards;
	}
	.flight {
		position: absolute;
		top: -10cqw;
		left: -25cqw;
		width: 150cqw;
		height: 150cqw;
		overflow: visible;
		pointer-events: none;
	}
	.trail {
		fill: none;
		stroke: #f0abfc;
		stroke-width: 3;
		stroke-linecap: round;
		stroke-dasharray: 7 9;
	}
	.drawn {
		fill: none;
		stroke: #fff;
		stroke-width: 12;
		stroke-dasharray: 1;
		animation: ga-trail 1.5s cubic-bezier(0.45, 0.05, 0.25, 1) 0.2s backwards;
	}
	.arrive {
		offset-path: path('M-14 306C66 268 -12 214 22 150S84 34 150 58 236 74 268 32');
		offset-distance: 100%;
		offset-rotate: auto;
		animation: ga-arrive 1.5s cubic-bezier(0.45, 0.05, 0.25, 1) 0.2s backwards;
	}
	.swoop {
		animation: var(--turn) 0.9s ease-in-out;
	}
	.bob {
		animation: ga-bob 1.9s ease-in-out infinite alternate;
	}
	.away .takeoff {
		animation: ga-away 0.9s cubic-bezier(0.5, 0, 0.9, 0.5) forwards;
	}

	.tiles span {
		position: absolute;
		margin: -22px;
		opacity: 0;
		transform: translate(var(--home-x), var(--home-y)) scale(0.2);
		transition:
			transform 0.4s ease-in,
			opacity 0.3s 0.1s;
	}
	.tiles.out span {
		opacity: 1;
		transform: none;
		transition: none;
		animation: ga-burst 0.75s cubic-bezier(0.2, 1.35, 0.4, 1) var(--at) backwards;
	}
	.tiles i {
		display: block;
		border-radius: 13px;
		box-shadow: 0 8px 18px rgb(20 4 66 / 0.35);
		animation: ga-bob var(--bob) ease-in-out infinite alternate;
	}

	.dock {
		position: relative;
		z-index: 3;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		padding: 20px 20px max(10px, env(safe-area-inset-bottom));
		border-radius: 28px 28px 0 0;
		background: var(--sheet);
		color: var(--sheet-ink);
		animation: ga-sheet 0.7s cubic-bezier(0.2, 0.9, 0.3, 1) 0.45s backwards;
	}
	.store {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		min-height: 56px;
		padding: 10px 18px;
		border-radius: 28px;
		background: var(--key);
		color: var(--key-ink);
		font-size: 1.0625rem;
		font-weight: 600;
		line-height: 1.25;
		text-align: center;
		transition:
			transform 0.18s,
			background 0.18s;
	}
	a.store:active {
		transform: scale(0.97);
	}
	@media (hover: hover) {
		a.store:hover {
			background: color-mix(in oklab, var(--key), #000 12%);
		}
	}
	.soon {
		background: color-mix(in oklab, var(--sheet-ink), transparent 91%);
		color: var(--sheet-ink);
	}
	.fetch {
		flex: none;
		fill: none;
		stroke: currentColor;
		stroke-width: 2.2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	.arrow {
		animation: ga-fetch 3.4s ease-in-out 2.4s infinite;
	}
	.note {
		margin-top: 10px;
		color: var(--sheet-ink2);
		font-size: 0.875rem;
		line-height: 1.4;
		text-align: center;
		text-wrap: balance;
	}
	.browser {
		align-self: center;
		min-height: 44px;
		padding-inline: 14px;
		border-radius: 12px;
		color: var(--sheet-ink2);
		font-size: 0.9375rem;
		font-weight: 500;
		text-decoration: underline;
		text-decoration-color: rgb(95 88 118 / 0.4);
		text-underline-offset: 4px;
	}

	/* A small phone keeps everything on one screen. */
	@media (max-width: 639px) and (max-height: 620px) {
		main {
			grid-template-rows: auto auto minmax(160px, 1fr) auto;
		}
		.lines {
			padding-top: 0;
		}
		.dock {
			padding-top: 14px;
		}
		.note {
			margin-top: 7px;
			font-size: 0.8125rem;
		}
		.tiles i {
			scale: 0.75;
		}
	}

	/* A phone on its side, a tablet or a computer: the words beside the phone, no sheet. */
	@media (min-width: 640px) {
		.get-app {
			--sheet-ink: #fff;
			--sheet-ink2: #e6dcfb;
			--key: #fff;
			--key-ink: #17122b;
		}
		main {
			grid-template: 1fr auto auto auto 1.2fr / minmax(0, 1.05fr) minmax(0, 1fr);
			column-gap: 24px;
			width: 100%;
			max-width: 1120px;
			margin-inline: auto;
			padding-inline: 20px;
		}
		.lines {
			grid-area: 2 / 1;
		}
		.bars {
			grid-area: 3 / 1;
			max-width: 420px;
		}
		.dock {
			grid-area: 4 / 1;
			align-items: flex-start;
			padding: 12px 20px;
			border-radius: 0;
			background: none;
		}
		.stage {
			grid-area: 1 / 2 / -1 / 3;
			margin-bottom: 0;
		}
		.place {
			top: 50%;
			width: min(330px, 76cqw, 43cqh);
			transform: translate(-50%, -50%);
		}
		.note {
			text-align: start;
		}
		.browser {
			align-self: flex-start;
			padding-inline: 0;
			text-decoration-color: rgb(255 255 255 / 0.4);
		}
	}
	@media (min-width: 1000px) {
		h2 {
			font-size: 3.25rem;
		}
		.line p {
			margin-top: 14px;
			font-size: 1.1875rem;
		}
	}
	@media (min-width: 640px) and (max-height: 480px) {
		header {
			margin-bottom: -12px;
		}
		h2 {
			font-size: 1.625rem;
		}
		.dock {
			padding-block: 4px;
		}
		.place {
			top: 8px;
			width: min(270px, 66cqw);
			transform: translateX(-50%);
		}
	}
	.scan {
		display: flex;
		align-items: center;
		gap: 20px;
		margin-block: 12px 20px;
	}
	.scan svg {
		flex: none;
		border-radius: 18px;
		background: #fff;
	}
	.scan p:first-child {
		font-size: 1.0625rem;
		font-weight: 600;
	}
	.both {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
	}

	/* A computer window that is not tall keeps the stores on the screen. */
	@media (min-width: 1000px) and (min-height: 481px) and (max-height: 760px) {
		h2 {
			font-size: 2.625rem;
		}
		.line p {
			margin-top: 8px;
			font-size: 1.0625rem;
		}
		.scan {
			margin-block: 4px 14px;
		}
		.both .store {
			min-height: 48px;
			padding-inline: 14px;
			font-size: 0.9375rem;
		}
	}

	.stopped :global(:is(*, *::before, *::after)) {
		animation-play-state: paused !important;
	}

	@keyframes ga-time {
		to {
			transform: scaleX(1);
		}
	}
	@keyframes ga-lines {
		from {
			opacity: 0;
			transform: translateY(26px);
		}
	}
	@keyframes ga-in {
		from {
			opacity: 0;
			transform: translateY(45%) rotate(5deg);
		}
	}
	@keyframes ga-sheet {
		from {
			opacity: 0;
			transform: translateY(100%);
		}
	}
	@keyframes ga-trail {
		from {
			stroke-dashoffset: 1;
		}
	}
	@keyframes ga-arrive {
		from {
			offset-distance: 0%;
		}
	}
	@keyframes -global-ga-swoop-a {
		40% {
			transform: translate(-16px, 14px) rotate(20deg);
		}
	}
	@keyframes -global-ga-swoop-b {
		40% {
			transform: translate(-16px, 14px) rotate(20deg);
		}
	}
	@keyframes ga-bob {
		from {
			transform: translateY(-3px);
		}
		to {
			transform: translateY(4px);
		}
	}
	@keyframes ga-away {
		20% {
			transform: translate(-14px, 12px);
		}
		to {
			transform: translate(190px, -360px);
		}
	}
	@keyframes ga-burst {
		from {
			opacity: 0;
			transform: translate(var(--home-x), var(--home-y)) scale(0.2);
		}
		30% {
			opacity: 1;
		}
	}
	@keyframes ga-fetch {
		0%,
		24%,
		100% {
			transform: none;
		}
		8% {
			transform: translateY(-4px);
		}
		16% {
			transform: translateY(2.5px);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.get-app :global(:is(*, *::before, *::after)) {
			animation: none !important;
			transition: none !important;
		}
		.bars [data-state='on'] i {
			transform: none;
		}
		.still {
			display: none;
		}
	}
</style>
