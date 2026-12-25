<script lang="ts">
	// The app's composer: accounts, words, a picture and a time come in, then the post is scheduled.
	import { CalendarClock, Check, Eye, Plus, X } from '@lucide/svelte';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { commaList, getLocaleTag } from '#lib/i18n.ts';
	import { words } from '../words.ts';
	import bag from '../photos/bag.webp';
	import cups from '../photos/cups.webp';

	const caption = $derived(words(m.postmovo_get_app_example_caption(), getLocaleTag()));
	/** How long a word takes to write, in seconds. */
	const slot = $derived(1.3 / caption.length);
	const keyRows = [10, 9, 7];
	const pressedKeys = [3, 14, 7, 21, 12, 18, 5, 24, 10, 16];
</script>

<div class="bar">
	<span class="round"><X size={22} /></span>
	<span class="round"><Eye size={22} /></span>
</div>
<div class="accounts">
	{#each ['instagram', 'tiktok', 'threads'] as platform, index (platform)}
		<span class="account ga-pop" style:--at="{0.5 + index * 0.14}s">
			<img src={cups} alt="" width="48" height="48" />
			<PlatformTile {platform} glyph={14} class="badge" />
		</span>
	{/each}
	<span class="more"><Plus size={22} /></span>
</div>
<p class="caption" dir="auto">
	{#each caption as word, index (index)}<span
			class="ga-show"
			style:--at="{1.2 + index * slot}s"
			style:--slot="{slot}s">{word}</span
		>{/each}<i class="cursor"></i>
</p>
<div class="photos">
	<img class="ga-drop" style:--at="2.7s" src={bag} alt="" width="116" height="116" />
	<span class="more"><Plus size={24} /></span>
</div>
<div class="send">
	<span class="when ga-pop" style:--at="3.3s">
		<CalendarClock size={22} /><bdi>{commaList([m.common_today(), '12:30'])}</bdi>
	</span>
	<span class="go ga-press" style:--at="4.1s">
		<bdi class="go-word">{m.compose_schedule()}</bdi>
		<span class="done"><Check size={26} strokeWidth={3} /></span>
		<i class="ga-tap" style:--at="4.1s"></i>
	</span>
</div>
<div class="keyboard">
	{#each keyRows as keys, row (row)}
		<div>
			{#each Array.from({ length: keys }, (_, key) => key + row * 10) as key (key)}
				{@const turn = pressedKeys.indexOf(key)}
				<i class:pressed={turn >= 0} style:--at="{1.2 + turn * 0.13}s"></i>
			{/each}
		</div>
	{/each}
	<div><i class="wide"></i></div>
</div>

<style>
	.bar {
		display: flex;
		justify-content: space-between;
		padding: 4px 16px 12px;
	}
	.round,
	.more {
		display: grid;
		place-items: center;
	}
	.round {
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: var(--ga-card);
	}
	.more {
		border: 2px dashed #b9b2cc;
		color: var(--ga-ink2);
	}
	.accounts {
		display: flex;
		gap: 10px;
		padding-inline: 20px;
	}
	.account {
		position: relative;
		padding: 3px;
		border: 3px solid var(--ga-brand);
		border-radius: 50%;
	}
	.account img {
		border-radius: 50%;
	}
	.account :global(.badge) {
		position: absolute;
		right: -5px;
		bottom: -3px;
		width: 25px;
		height: 25px;
		border: 2px solid var(--ga-bg);
		border-radius: 8px;
	}
	.accounts .more {
		width: 48px;
		height: 48px;
		margin: 6px;
		border-radius: 50%;
	}
	.caption {
		min-height: 58px;
		margin: 16px 20px 14px;
		font-size: 20px;
		line-height: 29px;
	}
	.cursor {
		display: inline-block;
		width: 2.5px;
		height: 23px;
		margin-inline-start: 2px;
		vertical-align: -4px;
		background: var(--ga-brand);
		animation:
			ga-not-yet 2.5s,
			ga-blink 1s steps(1) 2.5s infinite;
	}
	/* The caret goes along with the words. */
	.caption span {
		position: relative;
	}
	.caption span::after {
		position: absolute;
		bottom: -1px;
		width: 2.5px;
		height: 23px;
		background: var(--ga-brand);
		opacity: 0;
		content: '';
		animation: ga-caret var(--slot) var(--at);
	}
	.photos {
		display: flex;
		gap: 10px;
		padding-inline: 20px;
	}
	.photos img,
	.photos .more {
		width: 116px;
		height: 116px;
		border-radius: 22px;
	}
	.send {
		display: flex;
		gap: 10px;
		padding: 18px 16px;
	}
	.when,
	.go {
		display: flex;
		align-items: center;
		height: 54px;
		border-radius: 27px;
		font-size: 17px;
		font-weight: 600;
		white-space: nowrap;
	}
	.when {
		flex: 1;
		gap: 10px;
		padding-inline: 18px;
		background: var(--ga-card);
	}
	.when :global(svg) {
		color: var(--ga-brand);
	}
	.go {
		position: relative;
		justify-content: center;
		min-width: 128px;
		padding-inline: 20px;
		background: var(--ga-brand);
		color: #fff;
	}
	.go-word {
		opacity: 0;
		animation: ga-word-out 0.2s 4.4s backwards;
	}
	.done {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		border-radius: inherit;
		background: #12794f;
		clip-path: circle(110% at 50% 50%);
		animation: ga-fill 0.45s ease-out 4.35s backwards;
	}
	.keyboard {
		display: grid;
		gap: 11px;
		height: 440px;
		padding: 12px 5px;
		align-content: start;
		background: #eae6f3;
	}
	.keyboard div {
		display: flex;
		justify-content: center;
		gap: 6px;
	}
	.keyboard i {
		width: 33px;
		height: 43px;
		border-radius: 8px;
		background: var(--ga-card);
	}
	.keyboard .wide {
		width: 196px;
	}
	.pressed {
		animation: ga-key 0.2s var(--at);
	}
	@keyframes ga-key {
		40% {
			background: #cbb8f5;
			transform: translateY(2px);
		}
	}
	@keyframes ga-not-yet {
		from,
		to {
			opacity: 0;
		}
	}
	@keyframes ga-caret {
		from,
		to {
			opacity: 1;
		}
	}
	@keyframes ga-blink {
		50% {
			opacity: 0;
		}
	}
	@keyframes ga-word-out {
		from {
			opacity: 1;
		}
	}
	@keyframes ga-fill {
		from {
			clip-path: circle(0 at 50% 50%);
		}
	}
</style>
