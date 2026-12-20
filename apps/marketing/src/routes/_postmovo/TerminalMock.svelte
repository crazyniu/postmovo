<script lang="ts">
	// A terminal session, line by line. `$` lines are commands, `>` lines are the agent's output.
	let { title = 'Terminal', lines }: { title?: string; lines: readonly string[] } = $props();
</script>

<div class="pm-term pm-window" aria-hidden="true">
	<div class="pm-window-bar"><i></i><i></i><i></i>{title}</div>
	<div class="pm-term-body">
		{#each lines as line, index (index)}<span
				data-kind={line.startsWith('$')
					? 'cmd'
					: line.startsWith('✓')
						? 'ok'
						: line.startsWith('>')
							? 'agent'
							: undefined}>{line}</span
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
</style>
