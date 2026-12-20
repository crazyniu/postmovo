<script lang="ts">
	import ArrowUp from '@lucide/svelte/icons/arrow-up';
	import Check from '@lucide/svelte/icons/check';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { media } from './art';

	interface Card {
		platform: string;
		name: string;
		text: string;
		time: string;
		image?: number;
	}

	// An AI chat that schedules posts through PostMovo. Sample content, drawn in HTML.
	let {
		agent = 'ChatGPT',
		icon = 'chatgpt',
		prompt,
		reply,
		cards = [],
		done = 'Scheduled in PostMovo',
		compact = false
	}: {
		agent?: string;
		icon?: string;
		prompt: string;
		reply: string;
		cards?: readonly Card[];
		done?: string;
		compact?: boolean;
	} = $props();
</script>

<div class="pm-chat pm-window" data-compact={compact ? '' : undefined} aria-hidden="true">
	{#if !compact}
		<aside>
			<div class="pm-chat-brand"><AgentIcon {icon} size={24} />{agent}</div>
			<span>New chat</span><span>Search chats</span><span>Library</span>
			<i></i><i></i><i></i>
		</aside>
	{/if}
	<div class="pm-chat-main">
		<div class="pm-chat-user">{prompt}</div>
		<div class="pm-chat-reply">
			<p class="pm-chat-tool">Using PostMovo · schedule_post</p>
			<p>{reply}</p>
			{#if cards.length}
				<div class="pm-chat-cards">
					{#each cards as card, index (index)}
						<div class="pm-chat-card">
							<div class="pm-chat-card-head">
								<ChannelTile platform={card.platform} size={18} />{card.name}
							</div>
							{#if card.image !== undefined}
								<img src={media[card.image]} alt="" width="160" height="90" loading="lazy" />
							{/if}
							<p>{card.text}</p>
							<b>{card.time}</b>
						</div>
					{/each}
				</div>
			{/if}
			<span class="pm-chat-done"><Check />{done}</span>
		</div>
		<div class="pm-chat-input">Ask anything<span><ArrowUp /></span></div>
	</div>
</div>

<style>
	.pm-chat {
		display: grid;
		grid-template-columns: 170px 1fr;
		min-height: 360px;
		text-align: start;
	}
	.pm-chat[data-compact] {
		grid-template-columns: 1fr;
		min-height: 0;
	}
	aside {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 16px 14px;
		border-inline-end: 1px solid rgb(255 255 255 / 0.07);
		background: #111111;
		color: var(--pm-muted);
		font-size: 12px;
	}
	aside i {
		display: block;
		height: 7px;
		border-radius: 4px;
		background: rgb(255 255 255 / 0.07);
	}
	aside i:first-of-type {
		margin-top: 14px;
	}
	.pm-chat-brand {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 15px;
		font-weight: 700;
		color: var(--pm-fg);
		margin-bottom: 8px;
	}
	.pm-chat-main {
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: 18px;
	}
	.pm-chat-user {
		align-self: flex-end;
		max-width: 78%;
		background: #2b2b2b;
		border-radius: 14px 14px 4px 14px;
		padding: 10px 14px;
	}
	.pm-chat-reply {
		display: grid;
		gap: 10px;
		color: #e5e5e5;
	}
	.pm-chat-tool {
		font-size: 11.5px;
		color: var(--pm-faint);
	}
	.pm-chat-cards {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
		gap: 8px;
	}
	.pm-chat-card {
		background: #222222;
		border: 1px solid rgb(255 255 255 / 0.07);
		border-radius: 10px;
		padding: 9px;
		display: grid;
		gap: 6px;
		font-size: 11.5px;
		align-content: start;
	}
	.pm-chat-card-head {
		display: flex;
		align-items: center;
		gap: 6px;
		font-weight: 700;
		font-size: 12px;
	}
	.pm-chat-card img {
		width: 100%;
		height: 64px;
		object-fit: cover;
		border-radius: 6px;
	}
	.pm-chat-card p {
		color: var(--pm-muted);
		display: -webkit-box;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.pm-chat-card b {
		font-size: 11px;
		color: #d1b8ff;
	}
	.pm-chat-done {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		justify-self: start;
		font-size: 12px;
		font-weight: 650;
		color: var(--pm-ok);
		background: rgb(52 211 153 / 0.12);
		border-radius: 999px;
		padding: 4px 10px;
	}
	.pm-chat-done :global(svg) {
		width: 13px;
		height: 13px;
	}
	.pm-chat-input {
		margin-top: auto;
		display: flex;
		align-items: center;
		justify-content: space-between;
		background: #222222;
		border: 1px solid rgb(255 255 255 / 0.08);
		border-radius: 999px;
		padding: 8px 8px 8px 16px;
		color: var(--pm-faint);
	}
	.pm-chat-input span {
		display: grid;
		place-items: center;
		width: 28px;
		height: 28px;
		border-radius: 50%;
		background: #fff;
		color: #0a0f24;
	}
	.pm-chat-input :global(svg) {
		width: 15px;
		height: 15px;
	}
	@media (max-width: 760px) {
		.pm-chat {
			grid-template-columns: 1fr;
		}
		aside {
			display: none;
		}
	}
</style>
