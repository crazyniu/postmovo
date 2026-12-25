<script lang="ts">
	import BadgeCheck from '@lucide/svelte/icons/badge-check';
	import ChartColumn from '@lucide/svelte/icons/chart-column';
	import House from '@lucide/svelte/icons/house';
	import Image from '@lucide/svelte/icons/image';
	import Inbox from '@lucide/svelte/icons/inbox';
	import Lightbulb from '@lucide/svelte/icons/lightbulb';
	import Link from '@lucide/svelte/icons/link';
	import Pointer from '@lucide/svelte/icons/mouse-pointer-2';
	import Plus from '@lucide/svelte/icons/plus';
	import SquarePen from '@lucide/svelte/icons/square-pen';
	import Unplug from '@lucide/svelte/icons/unplug';
	import ChannelTile from './ChannelTile.svelte';
	import { avatars, media } from './art';
	import { play } from './motion';

	// The calendar with sample posts beside the app's own sidebar. Drawn in HTML, not a screenshot.
	// `focus` is the network the page is about: most of the posts go there.
	let { focus }: { focus?: string } = $props();

	const pages = [
		{ name: 'Home', icon: House },
		{ name: 'Connections', icon: Unplug },
		{ name: 'Posts', icon: SquarePen, open: true },
		{ name: 'Analytics', icon: ChartColumn },
		{ name: 'Inbox', icon: Inbox },
		{ name: 'Create', icon: Lightbulb },
		{ name: 'Approvals', icon: BadgeCheck },
		{ name: 'Links', icon: Link },
		{ name: 'Media library', icon: Image }
	];

	const days = ['Mon 14', 'Tue 15', 'Wed 16', 'Thu 17', 'Fri 18'];
	const events = $derived([
		{ day: 0, row: 0, time: '9:00', platform: focus ?? 'youtube', image: 2, tone: '#612bd3' },
		{ day: 1, row: 1, time: '11:30', platform: 'tiktok', image: 3, tone: '#8b5cf6' },
		{ day: 2, row: 0, time: '10:00', platform: focus ?? 'instagram', image: 0, tone: '#d65cfb' },
		{ day: 3, row: 2, time: '14:15', platform: 'linkedin', avatar: 5, tone: '#5b8cff' },
		{ day: 4, row: 1, time: '18:00', platform: focus ?? 'facebook', image: 1, tone: '#a78bfa' },
		// `moved` is the post the sample drags into place, from the free slot above it. While the
		// card around the sample is pointed at (`use:demo`), it goes on to Thursday at `later`.
		{
			day: 2,
			row: 2,
			time: '16:45',
			later: '11:30',
			platform: 'youtube',
			avatar: 3,
			tone: '#c084fc',
			moved: true
		}
	]);
</script>

<div class="pm-cal pm-window" aria-hidden="true" use:play>
	<aside>
		<b><img src="/assets/brand/logo-dark.svg" alt="" width="20" height="20" />PostMovo</b>
		{#each pages as page, index (page.name)}
			<span class="pm-cal-page" data-open={page.open ? '' : undefined} style:--i={index}>
				<page.icon />{page.name}
			</span>
		{/each}
	</aside>
	<div class="pm-cal-main">
		<div class="pm-cal-head">
			<b>December 14 – 18</b><span>Week</span><em class="pm-cal-new"><Plus />Create post</em>
		</div>
		<div class="pm-cal-grid">
			{#each days as day (day)}<div class="pm-cal-day">{day}</div>{/each}
			{#each days as day, dayIndex (day)}
				<div class="pm-cal-col">
					{#each events.filter((event) => event.day === dayIndex) as event (event.time)}
						<div
							class="pm-cal-ev"
							data-moved={event.moved ? '' : undefined}
							style:--tone={event.tone}
							style:--i={events.indexOf(event)}
							style:grid-row={event.row + 1}
						>
							<span class="pm-cal-ev-time"
								><span>{event.time}</span>{#if event.later}<i>{event.later}</i>{/if}</span
							>
							{#if event.image !== undefined}
								<img src={media[event.image]} alt="" width="80" height="44" loading="lazy" />
							{:else if event.avatar !== undefined}
								<img
									class="pm-cal-ev-face"
									src={avatars[event.avatar]}
									alt=""
									width="80"
									height="44"
									loading="lazy"
								/>
							{/if}
							<ChannelTile platform={event.platform} size={14} class="pm-cal-ev-tile" />
							{#if event.moved}<Pointer class="pm-cal-hand" />{/if}
						</div>
					{/each}
				</div>
			{/each}
		</div>
	</div>
</div>

<style>
	.pm-cal {
		display: grid;
		grid-template-columns: 158px 1fr;
		text-align: start;
		background: #111111;
	}
	aside {
		display: grid;
		align-content: start;
		gap: 2px;
		padding: 14px 10px;
		border-inline-end: 1px solid rgb(255 255 255 / 0.07);
		background: #0c0c0c;
	}
	aside b {
		display: flex;
		align-items: center;
		gap: 7px;
		padding: 0 8px 10px;
		font-size: 13px;
	}
	.pm-cal-new {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		background: var(--pm-brand);
		color: #fff;
		border-radius: 999px;
		padding: 5px 11px 5px 8px;
		font-style: normal;
		font-weight: 650;
		font-size: 11.5px;
		white-space: nowrap;
	}
	.pm-cal-new :global(svg) {
		width: 13px;
		height: 13px;
	}
	.pm-cal-page {
		display: flex;
		align-items: center;
		gap: 9px;
		border-radius: 7px;
		padding: 6px 8px;
		color: #b4b4b4;
		font-size: 12px;
		line-height: 1.35;
		white-space: nowrap;
		overflow: hidden;
	}
	.pm-cal-page :global(svg) {
		flex: none;
		width: 15px;
		height: 15px;
	}
	.pm-cal-page[data-open] {
		background: rgb(255 255 255 / 0.08);
		color: #fff;
	}
	.pm-cal-main {
		padding: 14px;
		min-width: 0;
	}
	.pm-cal-head {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-bottom: 12px;
	}
	.pm-cal-head b {
		flex: 1;
		min-width: 0;
	}
	.pm-cal-head span {
		font-size: 11.5px;
		background: rgb(97 43 211 / 0.28);
		border-radius: 999px;
		padding: 3px 10px;
		color: #d8b4fe;
	}
	.pm-cal-grid {
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: 6px;
	}
	.pm-cal-day {
		font-size: 11px;
		color: var(--pm-faint);
		text-align: center;
		padding-bottom: 4px;
	}
	.pm-cal-col {
		display: grid;
		grid-template-rows: repeat(3, 84px);
		gap: 6px;
		background: repeating-linear-gradient(to bottom, #1c1c1c 0 84px, transparent 84px 90px);
		border-radius: 8px;
	}
	.pm-cal-ev {
		position: relative;
		background: color-mix(in oklab, var(--tone) 20%, #1c1c1c);
		border: 1px solid color-mix(in oklab, var(--tone) 50%, transparent);
		border-radius: 9px;
		padding: 5px;
		display: grid;
		gap: 4px;
		align-content: start;
	}
	.pm-cal-ev-time {
		font-size: 10px;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
	.pm-cal-ev img {
		width: 100%;
		height: 46px;
		object-fit: cover;
		border-radius: 6px;
	}
	.pm-cal-ev img.pm-cal-ev-face {
		object-position: center 25%;
	}
	:global(.pm-cal-ev-tile) {
		position: absolute;
		top: 4px;
		inset-inline-end: 4px;
	}
	/* Plays once on screen: the pages fade in, posts pop into their slots one after another, the
	   16:45 post is dragged down from the slot above, then "Create post" pulses. */
	.pm-cal:global([data-armed]:not([data-seen])) .pm-cal-page,
	.pm-cal:global([data-armed]:not([data-seen])) .pm-cal-ev {
		opacity: 0;
	}
	.pm-cal:global([data-seen]) .pm-cal-page {
		animation: pm-fade 0.5s var(--pm-ease) calc(var(--i) * 45ms) both;
	}
	.pm-cal:global([data-seen]) .pm-cal-ev {
		animation: pm-pop 0.5s var(--pm-spring) calc(var(--i) * 90ms + 150ms) both;
	}
	.pm-cal:global([data-seen]) .pm-cal-ev[data-moved] {
		z-index: 1;
		animation:
			pm-pop 0.5s var(--pm-spring) calc(var(--i) * 90ms + 150ms) both,
			pm-cal-drag 1.5s cubic-bezier(0.2, 0.7, 0.2, 1) 1.4s backwards;
	}
	.pm-cal:global([data-seen]) .pm-cal-new {
		animation: pm-cal-pulse 0.7s var(--pm-ease) 3.1s;
	}
	/* One slot is the card's own height plus the 6px gap: lift, slide down, settle. */
	@keyframes pm-cal-drag {
		0% {
			translate: 0 calc(-100% - 6px);
			scale: 1;
			rotate: 0deg;
		}
		20% {
			translate: 0 calc(-100% - 6px);
			scale: 1.07;
			rotate: -3deg;
		}
		75% {
			translate: 0 0;
			scale: 1.07;
			rotate: -3deg;
		}
		100% {
			translate: 0 0;
			scale: 1;
			rotate: 0deg;
		}
	}
	/* The card is pointed at: the same post is picked up and dropped on Thursday, and its time
	   follows. When the pointer leaves, it slides home. Columns and rows are 6px apart. */
	.pm-cal-ev-time {
		position: relative;
	}
	.pm-cal-ev-time i {
		position: absolute;
		inset-inline-start: 0;
		font-style: normal;
		opacity: 0;
	}
	.pm-cal-ev-time :is(span, i) {
		transition: opacity 0.25s 0.35s;
	}
	.pm-cal-ev[data-moved] {
		transition:
			translate 0.75s var(--pm-ease),
			box-shadow 0.4s;
	}
	.pm-cal-ev :global(.pm-cal-hand) {
		position: absolute;
		right: -7px;
		bottom: -9px;
		width: 20px;
		height: 20px;
		fill: #fff;
		stroke: #15101f;
		stroke-width: 1.6;
		opacity: 0;
		transition: opacity 0.25s;
	}
	:global([data-on]) .pm-cal-ev[data-moved] {
		z-index: 2;
		translate: calc(100% + 6px) calc(-100% - 6px);
		box-shadow: 0 16px 30px -10px rgb(0 0 0 / 0.7);
		transition-delay: 0.12s;
		animation: pm-cal-carry 0.95s var(--pm-ease);
	}
	:global([data-on]) .pm-cal-ev :global(.pm-cal-hand) {
		opacity: 1;
	}
	:global([data-on]) .pm-cal-ev[data-moved] .pm-cal-ev-time i {
		opacity: 1;
	}
	:global([data-on]) .pm-cal-ev[data-moved] .pm-cal-ev-time span {
		opacity: 0;
	}
	@keyframes pm-cal-carry {
		25%,
		60% {
			scale: 1.08;
			rotate: 3deg;
		}
	}
	@keyframes pm-cal-pulse {
		50% {
			transform: scale(1.07);
		}
	}
	@media (max-width: 760px) {
		.pm-cal {
			grid-template-columns: 1fr;
		}
		aside {
			display: none;
		}
		/* The columns are too narrow for the time and the mark side by side. */
		:global(.pm-cal-ev-tile) {
			top: auto;
			bottom: 4px;
		}
		.pm-cal-col {
			grid-template-rows: repeat(3, 70px);
		}
	}
</style>
