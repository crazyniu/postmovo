<script lang="ts">
	import ChannelTile from './ChannelTile.svelte';
	import { avatars } from './art';
	import { play } from './motion';

	// The Community inbox with sample comments.
	let { platform = 'youtube' }: { platform?: string } = $props();
	const comments = $derived([
		{ avatar: 3, name: 'Leo P.', text: 'Where did you get that ring light? 🔥', platform },
		{ avatar: 1, name: 'Sam K.', text: 'Part 2 please!!', platform: 'instagram' },
		{ avatar: 4, name: 'Mina C.', text: 'Does this work on the free plan?', platform: 'facebook' }
	]);
</script>

<div class="pm-inbox pm-window" aria-hidden="true" use:play>
	<div class="pm-inbox-head"><b>Community</b><span>3 to answer</span></div>
	{#each comments as comment, index (comment.name)}
		<div class="pm-inbox-row" data-active={index === 0 ? '' : undefined} style:--i={index}>
			<span class="pm-inbox-av"
				><img
					src={avatars[comment.avatar]}
					alt=""
					width="30"
					height="30"
					loading="lazy"
				/><ChannelTile platform={comment.platform} size={13} /></span
			>
			<div>
				<b>{comment.name}</b>
				<p>{comment.text}</p>
			</div>
		</div>
	{/each}
	<div class="pm-inbox-reply">
		<span
			><span class="pm-inbox-typed"
				>It's linked in the description, Leo! Thanks for watching 🙌</span
			></span
		><em>Reply</em>
	</div>
</div>

<style>
	.pm-inbox {
		background: #111;
		padding: 16px;
		display: grid;
		gap: 8px;
		text-align: start;
	}
	.pm-inbox-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 4px;
	}
	.pm-inbox-head span {
		font-size: 11.5px;
		color: #f0abfc;
		background: rgb(214 92 251 / 0.16);
		border-radius: 999px;
		padding: 2px 9px;
		font-weight: 700;
	}
	.pm-inbox-row {
		display: flex;
		gap: 10px;
		align-items: flex-start;
		background: #1c1c1c;
		border-radius: 12px;
		padding: 9px 10px;
		border: 1px solid rgb(255 255 255 / 0.06);
	}
	.pm-inbox-row[data-active] {
		border-color: rgb(168 85 247 / 0.7);
		background: color-mix(in oklab, #612bd3 22%, #1c1c1c);
	}
	.pm-inbox-av {
		position: relative;
		flex: none;
	}
	.pm-inbox-av img {
		width: 30px;
		height: 30px;
		border-radius: 50%;
		object-fit: cover;
		display: block;
	}
	.pm-inbox-av :global(.pm-tile) {
		position: absolute;
		inset-inline-end: -4px;
		bottom: -3px;
	}
	.pm-inbox-row div {
		line-height: 1.35;
		font-size: 12px;
	}
	.pm-inbox-row p {
		color: var(--pm-muted);
	}
	.pm-inbox-reply {
		display: flex;
		gap: 8px;
		align-items: center;
		border: 1px solid rgb(255 255 255 / 0.12);
		border-radius: 12px;
		padding: 8px 8px 8px 12px;
		font-size: 12px;
		color: #e5e5e5;
	}
	.pm-inbox-reply > span {
		flex: 1;
	}
	/* As wide as its text, so the typing cover ends where the text ends. */
	.pm-inbox-typed {
		display: block;
		position: relative;
		width: fit-content;
		max-width: 100%;
		overflow: hidden;
	}
	.pm-inbox-reply em {
		font-style: normal;
		font-weight: 700;
		background: #fff;
		color: #111;
		border-radius: 999px;
		padding: 5px 12px;
	}
	/* Plays once on screen: comments come in one by one, the count ticks, the reply types itself
	   behind a caret, then "Reply" pulses. The text is whole in the page: a cover (::before) and a
	   caret (::after) slide off it in steps, and only exist once the sample is armed. */
	.pm-inbox:global([data-armed]:not([data-seen])) .pm-inbox-row {
		opacity: 0;
	}
	.pm-inbox:global([data-seen]) .pm-inbox-row {
		animation: pm-rise 0.55s var(--pm-ease) calc(var(--i) * 160ms) both;
	}
	.pm-inbox:global([data-seen]) .pm-inbox-head span {
		animation: pm-inbox-pulse 0.5s var(--pm-ease) 0.75s;
	}
	.pm-inbox:global([data-armed]) .pm-inbox-typed::before,
	.pm-inbox:global([data-armed]) .pm-inbox-typed::after {
		content: '';
		position: absolute;
		inset: 0;
	}
	.pm-inbox:global([data-armed]) .pm-inbox-typed::before {
		background: #111;
	}
	.pm-inbox:global([data-armed]) .pm-inbox-typed::after {
		border-left: 1.5px solid #fff;
	}
	.pm-inbox:global([data-seen]) .pm-inbox-typed::before {
		animation: pm-inbox-type 1.7s steps(40, end) 1s both;
	}
	.pm-inbox:global([data-seen]) .pm-inbox-typed::after {
		animation:
			pm-inbox-type 1.7s steps(40, end) 1s both,
			pm-blink 0.9s steps(1) 3;
	}
	.pm-inbox:global([data-seen]) .pm-inbox-reply em {
		animation: pm-inbox-pulse 0.6s var(--pm-ease) 2.85s;
	}
	@keyframes pm-inbox-type {
		to {
			transform: translateX(100%);
		}
	}
	@keyframes pm-inbox-pulse {
		50% {
			transform: scale(1.1);
		}
	}
</style>
