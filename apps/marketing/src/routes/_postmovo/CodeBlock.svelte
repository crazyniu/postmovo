<script lang="ts">
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';
	import { fill } from './i18n';
	import type { McpMessages } from './i18n/messages/en/mcp';

	let {
		label,
		code,
		texts,
		wrap = false
	}: {
		label: string;
		code: string;
		/** The words on the copy button. */
		texts: McpMessages['copy'];
		/** Plain words that wrap, not lines of code. */
		wrap?: boolean;
	} = $props();
	let copied = $state(false);

	async function copy() {
		try {
			await navigator.clipboard.writeText(code);
			copied = true;
			setTimeout(() => (copied = false), 1600);
		} catch {
			copied = false;
		}
	}
</script>

<div class="pm-code">
	<div class="pm-code-bar">
		<span class="pm-code-dots" aria-hidden="true"><i></i><i></i><i></i></span>
		<span class="pm-code-label">{label}</span>
		<button
			type="button"
			onclick={copy}
			aria-label={fill(texts.aria, { label })}
			data-copied={copied ? '' : undefined}
		>
			{#if copied}<Check aria-hidden="true" />{texts.copied}{:else}<Copy
					aria-hidden="true"
				/>{texts.copy}{/if}
		</button>
	</div>
	<!-- Long lines scroll sideways, so the keyboard has to reach the box. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre tabindex="0" data-wrap={wrap ? '' : undefined}><code>{code}</code></pre>
</div>

<style>
	.pm-code {
		background: #0e0e0e;
		border: 1px solid rgb(255 255 255 / 0.09);
		border-radius: 14px;
		overflow: hidden;
		text-align: start;
	}
	.pm-code-bar {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px 8px 14px;
		border-bottom: 1px solid rgb(255 255 255 / 0.07);
		font-size: 12px;
		color: var(--pm-faint);
		font-family: 'Geist Mono Variable', ui-monospace, monospace;
	}
	.pm-code-dots {
		display: flex;
		gap: 5px;
	}
	.pm-code-dots i {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #ff5f57;
	}
	.pm-code-dots i:nth-child(2) {
		background: #febc2e;
	}
	.pm-code-dots i:nth-child(3) {
		background: #28c840;
	}
	.pm-code-label {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	button {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		min-height: 30px;
		padding: 0 12px;
		border-radius: 999px;
		border: 0;
		background: #fff;
		color: #0a0f24;
		font: 600 12.5px/1 var(--pm-font);
		cursor: pointer;
		transition:
			background-color 0.15s,
			transform 0.15s;
	}
	button:hover {
		background: #e9e2ff;
	}
	button:active {
		transform: scale(0.95);
	}
	button :global(svg) {
		width: 13px;
		height: 13px;
	}
	/* The tick pops in when the code has been copied. */
	button[data-copied] :global(svg) {
		animation: pm-pop 0.35s cubic-bezier(0.34, 1.4, 0.64, 1) both;
	}
	pre {
		margin: 0;
		padding: 16px 18px;
		overflow-x: auto;
		font:
			13.5px/1.65 'Geist Mono Variable',
			ui-monospace,
			monospace;
		color: #dddddd;
		white-space: pre;
	}
	pre[data-wrap] {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
</style>
