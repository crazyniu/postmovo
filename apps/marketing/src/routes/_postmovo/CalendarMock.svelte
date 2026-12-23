<script lang="ts">
	import Pointer from '@lucide/svelte/icons/mouse-pointer-2';
	import Plus from '@lucide/svelte/icons/plus';
	import ChannelTile from './ChannelTile.svelte';
	import { avatars, media } from './art';
	import { play } from './motion';

	// The Publish calendar with sample channels and posts. Drawn in HTML, not a screenshot.
	let { focus }: { focus?: string } = $props();

	const days = ['Mon 14', 'Tue 15', 'Wed 16', 'Thu 17', 'Fri 18'];
	const channelsDefault = [
		{ platform: 'youtube', name: 'Maya Studio', avatar: 0 },
		{ platform: 'tiktok', name: 'maya.makes', avatar: 0 },
		{ platform: 'instagram', name: 'mayamakes', avatar: 0 },
		{ platform: 'linkedin', name: 'Arjun Rao', avatar: 5 },
		{ platform: 'facebook', name: 'Corner Café', avatar: 2 }
	];
	const channels = $derived(
		focus
			? [
					{ platform: focus, name: 'Your page', avatar: 4 },
					...channelsDefault.filter((channel) => channel.platform !== focus).slice(0, 4)
				]
			: channelsDefault
	);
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
		<b>Channels</b>
		<span class="pm-cal-new"><Plus />New post</span>
		{#each channels as channel, index (channel.platform + channel.name)}
			<span class="pm-cal-ch" style:--i={index}>
				<span class="pm-cal-av"
					><img
						src={avatars[channel.avatar]}
						alt=""
						width="26"
						height="26"
						loading="lazy"
					/><ChannelTile platform={channel.platform} size={13} /></span
				>{channel.name}
			</span>
		{/each}
	</aside>
	<div class="pm-cal-main">
		<div class="pm-cal-head"><b>December 14 – 18</b><span>Week</span></div>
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
							<ChannelTile platform={event.platform} size={16} class="pm-cal-ev-tile" />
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
		grid-template-columns: 180px 1fr;
		text-align: start;
		background: #111111;
	}
	aside {
		display: grid;
		align-content: start;
		gap: 10px;
		padding: 16px 12px;
		border-inline-end: 1px solid rgb(255 255 255 / 0.07);
		background: #0c0c0c;
	}
	.pm-cal-new {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		justify-content: center;
		background: var(--pm-brand);
		color: #fff;
		border-radius: 999px;
		padding: 7px;
		font-weight: 650;
		font-size: 12px;
		margin-bottom: 4px;
	}
	.pm-cal-new :global(svg) {
		width: 14px;
		height: 14px;
	}
	.pm-cal-ch {
		display: flex;
		align-items: center;
		gap: 8px;
		color: #d4d4d4;
		font-size: 12px;
		white-space: nowrap;
		overflow: hidden;
	}
	.pm-cal-av {
		position: relative;
		flex: none;
	}
	.pm-cal-av img {
		width: 26px;
		height: 26px;
		border-radius: 50%;
		object-fit: cover;
		display: block;
	}
	.pm-cal-av :global(.pm-tile) {
		position: absolute;
		inset-inline-end: -4px;
		bottom: -3px;
	}
	.pm-cal-main {
		padding: 14px;
		min-width: 0;
	}
	.pm-cal-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 12px;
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
		font-size: 10.5px;
		font-weight: 700;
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
	/* Plays once on screen: channels fade in, posts pop into their slots one after another, the
	   16:45 post is dragged down from the slot above, then "New post" pulses. */
	.pm-cal:global([data-armed]:not([data-seen])) .pm-cal-ch,
	.pm-cal:global([data-armed]:not([data-seen])) .pm-cal-ev {
		opacity: 0;
	}
	.pm-cal:global([data-seen]) .pm-cal-ch {
		animation: pm-fade 0.5s var(--pm-ease) calc(var(--i) * 70ms) both;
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
