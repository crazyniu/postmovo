<script lang="ts">
	// The app's day: the plane marks the present, passes a post, which goes live, and a free slot
	// gets its post.
	import { Bell, Check, Heart, Plus } from '@lucide/svelte';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocaleTag } from '#lib/i18n.ts';
	import Plane from '../plane.svelte';
	import bag from '../photos/bag.webp';
	import coffee from '../photos/coffee.webp';
	import cups from '../photos/cups.webp';

	const locale = $derived(getLocaleTag());
	const today = new Date();
	const mondayFirst = (today.getDay() + 6) % 7;
	const week = $derived(
		Array.from({ length: 7 }, (_, index) => {
			const date = new Date(today);
			date.setDate(today.getDate() + index - mondayFirst);
			return {
				letter: date.toLocaleDateString(locale, { weekday: 'narrow' }),
				day: date.getDate(),
				today: index === mondayFirst
			};
		})
	);
</script>

{#snippet post(time: string, text: string, photo: string, platforms: string[])}
	<div class="words">
		<span class="time">{time}</span>
		<p dir="auto">{text}</p>
		<span class="tiles">
			{#each platforms as platform (platform)}
				<PlatformTile {platform} glyph={14} class="size-6 rounded-[7px]" />
			{/each}
		</span>
	</div>
	<img src={photo} alt="" width="84" height="84" />
{/snippet}

<div class="ga-head">
	<div>
		<p class="ga-title" dir="auto">{today.toLocaleDateString(locale, { weekday: 'long' })}</p>
		<p class="ga-sub" dir="auto">
			{today.toLocaleDateString(locale, { day: 'numeric', month: 'long' })}
		</p>
	</div>
	<span class="ga-round"><Bell size={22} /></span>
	<img class="ga-me" src={cups} alt="" width="44" height="44" />
</div>
<div class="week">
	{#each week as day, index (index)}
		<span class:today={day.today}>
			<small>{day.letter}</small>{day.day}
			<i></i>
		</span>
	{/each}
</div>
<div class="line">
	<svg class="rail" width="4" height="560" aria-hidden="true">
		<line x1="2" x2="2" y1="0" y2="560" />
	</svg>
	<span class="stop live" style:top="38px"><Check size={15} strokeWidth={3} /></span>
	<div class="card gone ga-rise" style:top="0" style:--at="0.2s">
		{@render post('08:00', m.postmovo_get_app_example_coffee(), coffee, ['instagram', 'threads'])}
		<span class="likes"><Heart size={14} fill="currentColor" /> 214</span>
	</div>

	<span class="stop wait" style:top="176px"></span>
	<span class="stop live ga-pop" style:top="176px" style:--at="3s">
		<Check size={15} strokeWidth={3} />
	</span>
	<div class="card ga-rise" style:top="138px" style:--at="0.35s">
		{@render post('12:30', m.postmovo_get_app_example_caption(), bag, [
			'instagram',
			'tiktok',
			'threads'
		])}
		<span class="likes ga-pop" style:--at="3.1s">
			<Heart size={14} fill="currentColor" /> 38
			{#each [0, 1, 2] as heart (heart)}
				<i class="heart" style:--x="{heart * 14 - 12}px" style:--at="{3.3 + heart * 0.22}s">
					<Heart size={18} fill="currentColor" />
				</i>
			{/each}
		</span>
	</div>

	<span class="stop free" style:top="338px"></span>
	<div class="slot" style:top="294px">18:30 <Plus size={20} /></div>
	<div class="card land" style:top="294px">
		{@render post('18:30', m.postmovo_get_app_example_evening(), cups, ['youtube', 'bluesky'])}
	</div>

	<div class="now">
		<svg width="34" height="34" viewBox="-17 -17 34 34" aria-hidden="true">
			<circle r="17" />
			<Plane size={27} />
		</svg>
		<span class="clock"><b class="before">11:20</b><b class="after">12:31</b></span>
	</div>
</div>

<style>
	.week {
		display: flex;
		justify-content: space-between;
		padding: 12px 16px 14px;
	}
	.week span {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		width: 46px;
		padding-block: 9px 8px;
		border-radius: 23px;
		font: 700 17px/20px var(--ga-display);
	}
	.week small {
		color: var(--ga-ink2);
		font: 500 12px/14px var(--ga-text);
	}
	.week i {
		width: 5px;
		height: 5px;
		border-radius: 50%;
		background: var(--ga-brand);
	}
	.week .today {
		background: var(--ga-ink);
		color: #fff;
	}
	.week .today small {
		color: inherit;
	}
	.week .today i {
		background: var(--ga-trail);
	}
	.line {
		position: relative;
		height: 560px;
	}
	.rail {
		position: absolute;
		left: 31px;
		stroke: var(--ga-trail);
		stroke-width: 3;
		stroke-linecap: round;
		stroke-dasharray: 6 8;
		clip-path: inset(0);
		animation: ga-draw-down 1.3s ease-out 0.2s backwards;
	}
	.stop {
		position: absolute;
		left: 20px;
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		border-radius: 50%;
	}
	.live {
		background: #ddf4e8;
		color: #12794f;
	}
	.wait {
		border: 8px solid #e6dcfb;
		background: var(--ga-brand);
	}
	.free {
		border: 2px dashed #b9b2cc;
		background: var(--ga-bg);
	}
	.card,
	.slot {
		position: absolute;
		left: 60px;
		right: 20px;
		border-radius: 22px;
	}
	.card {
		/* The present passes behind the posts. */
		z-index: 1;
		display: flex;
		gap: 12px;
		align-items: center;
		height: 112px;
		padding: 14px;
		background: var(--ga-card);
	}
	.card.gone {
		height: 104px;
	}
	.gone .words,
	.gone img {
		opacity: 0.6;
	}
	.words {
		flex: 1;
		min-width: 0;
	}
	.words p {
		display: -webkit-box;
		overflow: hidden;
		margin-block: 3px 6px;
		color: var(--ga-ink2);
		font-size: 14px;
		line-height: 18px;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
	}
	.gone .words p {
		-webkit-line-clamp: 1;
		line-clamp: 1;
	}
	.time,
	.slot {
		font: 700 18px/22px var(--ga-display);
	}
	.tiles {
		display: flex;
		gap: 5px;
	}
	.card img {
		border-radius: 14px;
		object-fit: cover;
	}
	.likes {
		position: absolute;
		top: 16px;
		left: 78px;
		display: flex;
		align-items: center;
		gap: 4px;
		color: #12794f;
		font-size: 13px;
		font-weight: 600;
	}
	.heart {
		position: absolute;
		top: -4px;
		left: 2px;
		color: #e5378f;
		opacity: 0;
		animation: ga-float 1.3s ease-out var(--at);
	}
	.slot {
		display: flex;
		align-items: center;
		justify-content: space-between;
		height: 112px;
		padding-inline: 16px;
		border: 2px dashed #b9b2cc;
		color: var(--ga-ink2);
	}
	.land {
		animation: ga-land 0.8s cubic-bezier(0.25, 1.15, 0.4, 1) 4.2s backwards;
	}
	.now {
		position: absolute;
		top: 254px;
		right: 20px;
		left: 16px;
		display: flex;
		align-items: center;
		gap: 10px;
		animation: ga-pass 1.6s cubic-bezier(0.5, 0, 0.3, 1) 1.5s backwards;
	}
	.now::after {
		flex: 1;
		height: 2px;
		background: #d9cdf5;
		content: '';
	}
	.now circle {
		fill: var(--ga-brand);
	}
	.clock {
		position: relative;
		color: var(--ga-brand);
		font-size: 14px;
	}
	.clock b {
		font-weight: 600;
	}
	.before {
		position: absolute;
		opacity: 0;
		animation: ga-before 0.01s 2.4s backwards;
	}
	.after {
		animation: ga-after 0.01s 2.4s backwards;
	}
	@keyframes ga-draw-down {
		from {
			clip-path: inset(0 0 100% 0);
		}
	}
	@keyframes ga-pass {
		from {
			transform: translateY(-150px);
		}
	}
	@keyframes ga-before {
		from {
			opacity: 1;
		}
	}
	@keyframes ga-after {
		from {
			opacity: 0;
		}
	}
	@keyframes ga-land {
		from {
			opacity: 0;
			transform: translate(120px, -90px) rotate(9deg) scale(1.08);
		}
		30% {
			opacity: 1;
		}
	}
	@keyframes ga-float {
		from {
			opacity: 1;
			transform: scale(0.5);
		}
		to {
			opacity: 0;
			transform: translate(var(--x), -58px) scale(1.15);
		}
	}
</style>
