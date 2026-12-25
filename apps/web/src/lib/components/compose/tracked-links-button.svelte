<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import type { LinkRow } from './link-tracking.svelte';

	let {
		rows,
		disabled = false,
		onclick
	}: { rows: LinkRow[]; disabled?: boolean; onclick: () => void } = $props();

	const tracked = $derived(rows.filter((row) => row.accounts.some(({ link }) => link)).length);
	const total = $derived(
		rows.filter((row) => row.eligibility === 'ready' || row.accounts.some(({ link }) => link))
			.length
	);
</script>

{#if rows.length > 0}
	<Button
		variant="ghost"
		size="sm"
		class={tracked > 0 ? undefined : 'text-muted-foreground'}
		{disabled}
		{onclick}
		aria-haspopup="dialog"
		data-testid="composer-links"
	>
		<ThemeIcon role="link" class="size-3.5" />
		{#if !tracked}
			{m.compose_links_title()}
		{:else if tracked < total}
			{m.compose_links_tracked_partial({ count: tracked, total })}
		{:else}
			{m.compose_links_tracked_count({ count: tracked })}
		{/if}
	</Button>
{/if}
