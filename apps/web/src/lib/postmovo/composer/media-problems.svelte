<script lang="ts">
	// PostMovo fork: what is wrong with the attached files, right under them, one
	// line for all networks that say the same.
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import type { MediaProblem } from './media-problems.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';

	let { problems }: { problems: readonly MediaProblem[] } = $props();
</script>

{#if problems.length > 0}
	<ul class="mb-3 space-y-1.5 text-sm" data-testid="composer-media-problems">
		{#each problems as problem (problem.message)}
			<li class="flex items-start gap-2">
				<span class="flex h-5 shrink-0 items-center gap-1">
					{#each problem.accounts as account (account.id)}
						<PlatformTile platform={account.platform} glyph={11} class="size-5 rounded" />
						<span class="sr-only">{destinationAccountLabel(account)}</span>
					{/each}
				</span>
				<span class={['min-w-0', problem.blocking ? 'text-destructive' : 'text-muted-foreground']}
					>{problem.message}</span
				>
			</li>
		{/each}
	</ul>
{/if}
