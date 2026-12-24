<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import * as Tooltip from '@openpost/ui/components/tooltip';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		mostConstrainedCharacterUsage,
		platformTextLength,
		type PlatformLimit
	} from '#lib/platform-limits.ts';

	interface Props {
		content: string;
		limits: PlatformLimit[];
		shortening?: boolean;
		onShorten?: (limit: PlatformLimit) => void;
	}

	let { content, limits, shortening = false, onShorten }: Props = $props();

	const exceededLimit = $derived(
		limits
			.filter((limit) => platformTextLength(limit.key, content) > limit.limit)
			.sort((a, b) => a.limit - b.limit)[0]
	);
	const usage = $derived(mostConstrainedCharacterUsage(content, limits));
	const number = $derived(new Intl.NumberFormat(getLocaleTag()));
	const label = $derived(
		usage.count === 1
			? m.postmovo_composer_chars_one()
			: m.postmovo_composer_chars_many({ count: number.format(usage.count) })
	);
</script>

{#if limits.length === 0}
	{#if usage.count > 0}<span data-slot="char-count">{label}</span>{/if}
{:else}
	<Tooltip.Root>
		<Tooltip.Trigger>
			{#snippet child({ props })}
				<button
					{...props}
					type="button"
					data-slot="char-count"
					data-limits
					data-over={exceededLimit ? '' : undefined}
					aria-label={`${m.compose_character_limits()}: ${label}`}
				>
					{label}
				</button>
			{/snippet}
		</Tooltip.Trigger>
		<Tooltip.Content>
			<div class="space-y-1">
				<p class="text-xs font-medium text-background/70">
					{m.compose_character_limits()}
				</p>
				{#each limits as pl (pl.key)}
					{@const platformCount = platformTextLength(pl.key, content)}
					<div class="flex items-center justify-between gap-4 text-xs">
						<div class="flex items-center gap-1.5">
							<PlatformIcon platform={pl.key} class="h-3 w-3" /><span>{pl.platform}</span>
						</div>
						<span
							class="tabular-nums {platformCount > pl.limit
								? 'text-destructive'
								: 'text-background/70'}"
							>{number.format(platformCount)}/{number.format(pl.limit)}</span
						>
					</div>
				{/each}
				{#if exceededLimit && onShorten}
					<Button
						type="button"
						variant="secondary"
						size="sm"
						class="mt-1 w-full"
						disabled={shortening}
						aria-busy={shortening}
						onclick={() => onShorten(exceededLimit)}
					>
						<ThemeIcon role="sparkles" class="size-3.5" />
						{shortening ? m.compose_shortening() : m.compose_shorten_with_ai()}
					</Button>
				{/if}
			</div>
		</Tooltip.Content>
	</Tooltip.Root>
{/if}
