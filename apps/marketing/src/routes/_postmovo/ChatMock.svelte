<script lang="ts">
	import ArrowUp from '@lucide/svelte/icons/arrow-up';
	import Check from '@lucide/svelte/icons/check';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { media } from './art';
	import { messages } from './i18n';
	import { play } from './motion';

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
		compact = false,
		animate = false
	}: {
		agent?: string;
		icon?: string;
		prompt: string;
		reply: string;
		cards?: readonly Card[];
		done?: string;
		compact?: boolean;
		// Type the request and let the answer arrive once the chat scrolls into view.
		animate?: boolean;
	} = $props();

	const app = $derived(messages().home.assistant.chatApp);

	// The request, letter by letter. `shown` is how many letters are typed; `step` is how far
	// the answer has come: 0 typing, 1 tool call, 2 reply, 3 cards, 4 done. Without motion
	// everything is there from the start.
	const letters = $derived(Array.from(prompt));
	let shown = $state(Number.POSITIVE_INFINITY);
	let step = $state(4);
	let typing = $state(false);

	function sequence(node: HTMLElement) {
		if (!animate) return;
		const timers: ReturnType<typeof setTimeout>[] = [];
		let ticker: ReturnType<typeof setInterval> | undefined;
		const later = (wait: number, run: () => void) => timers.push(setTimeout(run, wait));
		const handle = play(node, () => {
			typing = true;
			ticker = setInterval(() => {
				shown += 1;
				if (shown < letters.length) return;
				clearInterval(ticker);
				typing = false;
				later(350, () => (step = 1));
				later(1150, () => (step = 2));
				later(1650, () => (step = 3));
				later(2150, () => (step = 4));
			}, 22);
		});
		// `play` does nothing for people who ask for reduced motion: then nothing is held back.
		if (!handle) return;
		shown = 0;
		step = 0;
		return {
			destroy() {
				handle.destroy();
				clearInterval(ticker);
				for (const timer of timers) clearTimeout(timer);
			}
		};
	}
</script>

<div
	class="pm-chat pm-window"
	data-compact={compact ? '' : undefined}
	aria-hidden="true"
	use:sequence
>
	{#if !compact}
		<aside>
			<div class="pm-chat-brand"><AgentIcon {icon} size={24} />{agent}</div>
			<span>{app.newChat}</span><span>{app.search}</span><span>{app.library}</span>
			<i></i><i></i><i></i>
		</aside>
	{/if}
	<div class="pm-chat-main">
		<!-- The untyped rest keeps its room, so the bubble never changes size. -->
		<div class="pm-chat-user" class:pm-chat-wait={shown === 0 && !typing}>
			{letters.slice(0, shown).join('')}{#if typing}<i class="pm-chat-caret"></i>{/if}<span
				class="pm-chat-rest">{letters.slice(shown).join('')}</span
			>
		</div>
		<div class="pm-chat-reply">
			<p
				class="pm-chat-tool pm-chat-step"
				class:pm-chat-off={step < 1}
				data-busy={step === 1 ? '' : undefined}
			>
				{app.using} · schedule_post
			</p>
			<p class="pm-chat-step" class:pm-chat-off={step < 2}>{reply}</p>
			{#if cards.length}
				<div class="pm-chat-cards pm-chat-step" class:pm-chat-off={step < 3}>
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
			<span
				class="pm-chat-done pm-chat-step"
				class:pm-chat-off={step < 4}
				data-pop={animate ? '' : undefined}><Check />{done}</span
			>
		</div>
		<div class="pm-chat-input">{app.ask}<span><ArrowUp /></span></div>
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
		transition: opacity 0.3s;
	}
	.pm-chat-wait {
		opacity: 0;
	}
	.pm-chat-rest {
		visibility: hidden;
	}
	.pm-chat-caret {
		display: inline-block;
		width: 2px;
		height: 1.05em;
		margin-inline-start: 1px;
		vertical-align: text-bottom;
		background: currentColor;
		animation: pm-blink 0.9s steps(1) infinite;
	}
	.pm-chat-step {
		transition:
			opacity 0.45s var(--pm-ease),
			transform 0.45s var(--pm-ease);
	}
	.pm-chat-off {
		opacity: 0;
		transform: translate3d(0, 8px, 0);
	}
	.pm-chat-tool[data-busy]::after {
		content: '';
		display: inline-block;
		width: 5px;
		height: 5px;
		margin-inline-start: 8px;
		border-radius: 50%;
		background: currentColor;
		animation: pm-blink 0.7s infinite;
	}
	.pm-chat-done[data-pop]:not(.pm-chat-off) {
		animation: pm-pop 0.45s var(--pm-spring);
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
