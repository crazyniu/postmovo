<script lang="ts">
	// The app's comments: one gets an answer and a heart.
	import { Check, Heart, Search } from '@lucide/svelte';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import coffee from '../photos/coffee.webp';
	import bag from '../photos/bag.webp';
	import cups from '../photos/cups.webp';
</script>

{#snippet from(initials: string, tint: string, ink: string, platform: string)}
	<span class="face" style:background={tint} style:color={ink}>
		{initials}
		<PlatformTile {platform} glyph={12} class="badge" />
	</span>
{/snippet}

<div class="ga-head">
	<div>
		<p class="ga-title" dir="auto">{m.postmovo_nav_community()}</p>
	</div>
	<span class="count"><b class="five">5</b><b class="four">4</b></span>
	<span class="ga-round"><Search size={22} /></span>
	<img class="ga-me" src={cups} alt="" width="44" height="44" />
</div>
<div class="list">
	<div class="card ga-rise" style:--at="0.25s">
		{@render from('PR', '#ddf4e8', '#12794f', 'instagram')}
		<div class="said">
			<p class="who">priya.brews <span>09:12</span></p>
			<p class="text" dir="auto">{m.postmovo_get_app_example_question()}</p>
			<div class="keys">
				<span class="reply ga-press" style:--at="1.8s">
					<bdi>{m.engagement_reply()}</bdi>
					<i class="ga-tap" style:--at="1.8s"></i>
				</span>
				<span class="key"><Heart size={20} /></span>
				<span class="key"><Check size={20} /></span>
				<span class="loved"><Heart size={20} fill="currentColor" /></span>
			</div>
		</div>
		<img class="shot" src={bag} alt="" width="48" height="48" />
		<div class="thread">
			<div>
				<div class="answer">
					<span class="bubble">
						<span class="ga-show" style:--at="3.4s" dir="auto">
							{m.postmovo_get_app_example_answer()}
						</span>
						<span class="dots"><i></i><i></i><i></i></span>
					</span>
					<img src={cups} alt="" width="36" height="36" />
				</div>
			</div>
		</div>
	</div>
	<div class="card ga-rise" style:--at="0.4s">
		{@render from('OL', '#fdefd8', '#9a5200', 'threads')}
		<div class="said">
			<p class="who">olafur_l <span>08:47</span></p>
			<p class="text" dir="auto">{m.postmovo_get_app_example_praise()}</p>
			<div class="keys">
				<span class="reply"><bdi>{m.engagement_reply()}</bdi></span>
				<span class="key"><Heart size={20} /></span>
				<span class="key"><Check size={20} /></span>
			</div>
		</div>
		<img class="shot" src={coffee} alt="" width="48" height="48" />
	</div>
	<div class="card ga-rise" style:--at="0.55s">
		{@render from('DM', '#eee7fc', '#612bd3', 'tiktok')}
		<div class="said">
			<p class="who">dee.makes <span>08:05</span></p>
			<p class="text">😍☕️</p>
		</div>
		<img class="shot" src={cups} alt="" width="48" height="48" />
	</div>
</div>

<style>
	.count {
		position: relative;
		display: grid;
		place-items: center;
		min-width: 32px;
		height: 32px;
		margin-inline-end: auto;
		border-radius: 16px;
		background: var(--ga-brand);
		color: #fff;
		font: 700 16px/32px var(--ga-display);
	}
	.count b {
		grid-area: 1 / 1;
	}
	.five {
		opacity: 0;
		transform: translateY(-12px);
		animation: ga-five 0.35s 3.9s backwards;
	}
	.four {
		animation: ga-four 0.35s 3.9s backwards;
	}
	.list {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 14px 20px;
	}
	.card {
		display: grid;
		grid-template-columns: 44px 1fr 48px;
		gap: 0 14px;
		align-items: start;
		padding: 16px 14px;
		border-radius: 22px;
		background: var(--ga-card);
	}
	.face {
		position: relative;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 50%;
		font-size: 14px;
		font-weight: 600;
	}
	.face :global(.badge) {
		position: absolute;
		right: -5px;
		bottom: -4px;
		width: 22px;
		height: 22px;
		border: 2px solid var(--ga-card);
		border-radius: 7px;
	}
	.who {
		font-size: 15px;
		font-weight: 600;
	}
	.who span {
		margin-inline-start: 4px;
		color: var(--ga-ink2);
		font-weight: 400;
	}
	.text {
		margin-top: 2px;
		font-size: 17px;
		line-height: 23px;
	}
	.shot {
		border-radius: 13px;
	}
	.keys {
		position: relative;
		display: flex;
		gap: 9px;
		width: max-content;
		margin-top: 12px;
	}
	.reply,
	.key,
	.loved {
		display: grid;
		place-items: center;
		height: 38px;
		border-radius: 19px;
	}
	.reply {
		position: relative;
		padding-inline: 18px;
		background: var(--ga-soft);
		color: var(--ga-brand);
		font-size: 15px;
		font-weight: 600;
		white-space: nowrap;
	}
	.key,
	.loved {
		width: 38px;
		background: var(--ga-fill);
		color: var(--ga-ink2);
	}
	.loved {
		position: absolute;
		right: 47px;
		background: #ffe3f1;
		color: #e5378f;
		animation: ga-love 0.55s cubic-bezier(0.2, 1.7, 0.4, 1) 4.4s backwards;
	}
	.loved::after {
		position: absolute;
		inset: 0;
		border: 3px solid #e5378f;
		border-radius: 50%;
		opacity: 0;
		content: '';
		animation: ga-ring 0.6s ease-out 4.5s;
	}
	.thread {
		display: grid;
		grid-column: 1 / -1;
		grid-template-rows: 1fr;
		animation: ga-open 0.45s cubic-bezier(0.3, 0.9, 0.3, 1) 2.1s backwards;
	}
	.thread > div {
		min-height: 0;
		overflow: hidden;
	}
	.answer {
		display: flex;
		align-items: flex-end;
		justify-content: flex-end;
		gap: 8px;
		padding-top: 14px;
	}
	.answer img {
		border-radius: 50%;
	}
	.bubble {
		position: relative;
		min-width: 74px;
		padding: 10px 16px;
		border-radius: 20px 20px 5px;
		background: var(--ga-brand);
		color: #fff;
		font-size: 16px;
		line-height: 22px;
	}
	.dots {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 5px;
		opacity: 0;
		animation: ga-typing 1.1s 2.3s;
	}
	.dots i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: #fff;
		animation: ga-dot 0.55s ease-in-out infinite alternate;
	}
	.dots i:nth-child(2) {
		animation-delay: 0.16s;
	}
	.dots i:nth-child(3) {
		animation-delay: 0.32s;
	}
	@keyframes ga-five {
		from {
			opacity: 1;
			transform: none;
		}
	}
	@keyframes ga-four {
		from {
			opacity: 0;
			transform: translateY(12px);
		}
	}
	@keyframes ga-love {
		from {
			opacity: 0;
			transform: scale(0.3);
		}
	}
	@keyframes ga-ring {
		from {
			opacity: 0.8;
		}
		to {
			opacity: 0;
			transform: scale(1.9);
		}
	}
	@keyframes ga-open {
		from {
			grid-template-rows: 0fr;
		}
	}
	@keyframes ga-typing {
		0%,
		100% {
			opacity: 0;
		}
		12%,
		90% {
			opacity: 1;
		}
	}
	@keyframes ga-dot {
		to {
			transform: translateY(-5px);
		}
	}
</style>
