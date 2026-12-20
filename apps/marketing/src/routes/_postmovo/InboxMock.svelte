<script lang="ts">
	import ChannelTile from './ChannelTile.svelte';
	import { avatars } from './art';

	// The Community inbox with sample comments.
	let { platform = 'youtube' }: { platform?: string } = $props();
	const comments = $derived([
		{ avatar: 3, name: 'Leo P.', text: 'Where did you get that ring light? 🔥', platform },
		{ avatar: 1, name: 'Sam K.', text: 'Part 2 please!!', platform: 'instagram' },
		{ avatar: 4, name: 'Mina C.', text: 'Does this work on the free plan?', platform: 'facebook' }
	]);
</script>

<div class="pm-inbox pm-window" aria-hidden="true">
	<div class="pm-inbox-head"><b>Community</b><span>3 to answer</span></div>
	{#each comments as comment, index (comment.name)}
		<div class="pm-inbox-row" data-active={index === 0 ? '' : undefined}>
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
		<span>It's linked in the description, Leo! Thanks for watching 🙌</span><em>Reply</em>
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
	.pm-inbox-reply span {
		flex: 1;
	}
	.pm-inbox-reply em {
		font-style: normal;
		font-weight: 700;
		background: #fff;
		color: #111;
		border-radius: 999px;
		padding: 5px 12px;
	}
</style>
