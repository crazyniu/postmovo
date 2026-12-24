<script lang="ts">
	// PostMovo fork: what each network makes of the media. The format follows the
	// file, so nobody chooses "video or picture" first; where a network offers
	// more than one, the choice is here.
	import type { SocialAccount } from '#lib/api/client.ts';
	import AppSelect from '#lib/components/app-select.svelte';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import type { ChannelFormat } from './channel-formats.ts';
	import { socialAccountName } from '#lib/utils.ts';

	interface Props {
		formats: readonly ChannelFormat[];
		disabled?: boolean;
		onChange: (account: SocialAccount, outputProfile: string) => void;
	}

	let { formats, disabled = false, onChange }: Props = $props();

	const twice = (platform: string) =>
		formats.filter(({ account }) => account.platform === platform).length > 1;
</script>

{#if formats.length > 0}
	<ul class="mb-3 flex flex-wrap items-center gap-x-4 gap-y-2" data-testid="composer-formats">
		{#each formats as { account, current, options } (account.id)}
			<li class="flex min-h-8 min-w-0 items-center gap-2 text-sm">
				<PlatformTile platform={account.platform} glyph={11} class="size-5 rounded" />
				{#if twice(account.platform)}
					<span class="max-w-32 truncate text-muted-foreground">{socialAccountName(account)}</span>
				{/if}
				{#if options.length > 1}
					<AppSelect
						class="h-8 w-auto gap-1"
						value={current}
						{options}
						{disabled}
						ariaLabel={m.compose_format_for_account({ account: destinationAccountLabel(account) })}
						onValueChange={(value) => onChange(account, value)}
					/>
				{:else}
					<span>
						<span class="sr-only">{destinationAccountLabel(account)}</span>
						{options[0]?.label}
					</span>
				{/if}
			</li>
		{/each}
	</ul>
{/if}
