<script lang="ts">
	import { play } from './motion';

	// A terminal session, line by line. `$` lines are commands, `>` lines are the agent's output.
	let { title = 'Terminal', lines }: { title?: string; lines: readonly string[] } = $props();
</script>

<div class="pm-term pm-window" aria-hidden="true" use:play>
	<div class="pm-window-bar"><i></i><i></i><i></i>{title}</div>
	<div class="pm-term-body">
		{#each lines as line, index (index)}<span
				data-kind={line.startsWith('$')
					? 'cmd'
					: line.startsWith('✓')
						? 'ok'
						: line.startsWith('>')
							? 'agent'
							: undefined}
				style:--i={index}>{line}</span
			>
		{/each}
	</div>
</div>

<style>
	.pm-term-body {
		margin: 0;
		padding: 16px 18px 20px;
		font:
			12.5px/1.75 'Geist Mono Variable',
			ui-monospace,
			monospace;
		color: #b3b3b3;
		text-align: start;
	}
	.pm-term-body span {
		display: block;
		position: relative;
		white-space: pre-wrap;
	}
	span[data-kind='cmd'] {
		color: #fff;
	}
	span[data-kind='ok'] {
		color: var(--pm-ok);
	}
	span[data-kind='agent'] {
		color: #c6b6ff;
	}
	/* Plays once on screen: lines are printed in order. The caret after the last line blinks for
	   as long as the terminal is there; it is out of the flow, so it never wraps a line. */
	.pm-term:global([data-armed]:not([data-seen])) .pm-term-body span {
		opacity: 0;
	}
	.pm-term:global([data-seen]) .pm-term-body span {
		animation: pm-term-print 0.25s var(--pm-ease) calc(var(--i) * 280ms + 200ms) both;
	}
	.pm-term:global([data-armed]) .pm-term-body span:last-child::after {
		content: '';
		position: absolute;
		width: 0.55em;
		height: 1.15em;
		margin: 0.3em 0.4em;
		background: currentColor;
		animation: pm-blink 1.1s steps(1) infinite;
	}
	@keyframes pm-term-print {
		from {
			opacity: 0;
			translate: 0 4px;
		}
	}
</style>
