<script lang="ts">
	import type { Snippet } from 'svelte';
	import { reveal } from './motion';

	// One wide coloured row: a drawing of the app on one side (`stage`), the words on the other.
	// `flip` puts the drawing on the end side.
	let {
		tone,
		flip = false,
		stage,
		children
	}: {
		tone: 'magenta' | 'violet' | 'blue' | 'indigo' | 'purple';
		flip?: boolean;
		stage: Snippet;
		children: Snippet;
	} = $props();
</script>

<div class="pm-row" class:pm-row--flip={flip} data-tone={tone} use:reveal>
	<div class="pm-row-stage">{@render stage()}</div>
	<div class="pm-row-copy">{@render children()}</div>
</div>

<style>
	.pm-row {
		display: grid;
		grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
		align-items: center;
		gap: 48px;
		padding: 28px;
		border-radius: 28px;
		border: 1px solid rgb(255 255 255 / 0.12);
	}
	.pm-row[data-tone='magenta'] {
		background: linear-gradient(135deg, #3b0a5c 0%, #7e0f9a 55%, #b316bf 100%);
	}
	.pm-row[data-tone='violet'] {
		background: linear-gradient(135deg, #8b2ef0 0%, #6a1fd6 50%, #3e0f99 100%);
	}
	.pm-row[data-tone='blue'] {
		background: linear-gradient(135deg, #0c2a9e 0%, #1739c9 55%, #2552ea 100%);
	}
	.pm-row[data-tone='indigo'] {
		background: linear-gradient(135deg, #3b1fd8 0%, #2c17b0 55%, #22118a 100%);
	}
	.pm-row[data-tone='purple'] {
		background: linear-gradient(135deg, #3c0d84 0%, #6514b6 55%, #8f1fe0 100%);
	}
	.pm-row--flip > .pm-row-stage {
		order: 2;
	}
	.pm-row-stage {
		background: #0e0e0e;
		border-radius: 18px;
		padding: 28px;
		min-width: 0;
	}
	.pm-row-stage :global(.pm-window) {
		box-shadow: none;
	}
	.pm-row-copy {
		display: grid;
		gap: 12px;
		padding-inline-end: 24px;
	}
	.pm-row--flip > .pm-row-copy {
		padding-inline: 24px 0;
	}
	.pm-row-copy :global(:is(h2, h3)) {
		font-size: clamp(24px, 2.4vw, 31px);
		line-height: 1.12;
		letter-spacing: -0.01em;
		text-wrap: balance;
	}
	.pm-row-copy :global(p) {
		font-size: 16.5px;
		line-height: 1.45;
		color: rgb(255 255 255 / 0.92);
	}
	@media (max-width: 960px) {
		.pm-row {
			grid-template-columns: minmax(0, 1fr);
			gap: 28px;
		}
		.pm-row--flip > .pm-row-stage {
			order: 0;
		}
		.pm-row-copy,
		.pm-row--flip > .pm-row-copy {
			padding-inline: 0;
		}
	}
	@media (max-width: 760px) {
		.pm-row {
			padding: 16px;
			border-radius: 22px;
		}
		.pm-row-stage {
			padding: 14px;
		}
		.pm-row-copy,
		.pm-row--flip > .pm-row-copy {
			padding: 0 8px 12px;
		}
	}
</style>
