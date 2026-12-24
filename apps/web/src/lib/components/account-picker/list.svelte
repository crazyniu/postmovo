<script lang="ts" generics="T extends { id: string }">
	import type { Snippet } from 'svelte';
	import { Input } from '@openpost/ui/components/input';
	import { m } from '#lib/paraglide/messages.js';
	import { matchesAccountSearch } from './search';

	let {
		accounts,
		searchText,
		children
	}: {
		accounts: T[];
		searchText: (account: T) => string;
		children: Snippet<[T]>;
	} = $props();

	let query = $state('');
	const visibleAccounts = $derived(
		accounts.filter((account) => matchesAccountSearch(searchText(account), query))
	);
</script>

<div class="account-picker-list min-w-0 space-y-2">
	{#if accounts.length >= 8 || query}
		<Input
			type="search"
			bind:value={query}
			aria-label={m.postmovo_composer_channels_search()}
			placeholder={m.postmovo_composer_channels_search()}
		/>
	{/if}
	<div class="account-picker-results">
		<div class="account-picker-grid">
			{#each visibleAccounts as account (account.id)}
				{@render children(account)}
			{:else}
				<p class="col-span-full px-2 py-3 text-sm text-muted-foreground" role="status">
					{query.trim() ? m.account_picker_no_matches() : m.postmovo_publish_no_channels()}
				</p>
			{/each}
		</div>
	</div>
</div>

<style>
	.account-picker-list {
		container-type: inline-size;
	}
	.account-picker-results {
		min-width: 0;
		max-height: min(24rem, 55dvh);
		overflow-y: auto;
		overscroll-behavior: contain;
		scrollbar-gutter: stable;
	}
	.account-picker-grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: 0.25rem 0.75rem;
	}
	@container (min-width: 28rem) {
		.account-picker-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
