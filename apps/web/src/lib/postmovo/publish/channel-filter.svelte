<script lang="ts">
	// PostMovo fork: Buffer's channel filter. Every channel is on by default;
	// "Select all" turns them all on or off, so picking a few starts from none.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import type { ChannelSelection } from './channel-filter.ts';

	let {
		accounts,
		selected,
		channelName,
		onchange
	}: {
		accounts: readonly SocialAccount[];
		selected: ChannelSelection;
		channelName: (account: SocialAccount) => string;
		onchange: (ids: string[]) => void;
	} = $props();

	const allIds = $derived(accounts.map((account) => account.id));
	const checked = $derived(selected ?? allIds);
	const everyChannel = $derived(allIds.every((id) => checked.includes(id)));
	const only = $derived(
		checked.length === 1 ? accounts.find((account) => account.id === checked[0]) : undefined
	);
	const label = $derived(
		everyChannel
			? m.postmovo_publish_all_channels()
			: only
				? channelName(only)
				: checked.length
					? m.theme_preview_channels({ count: checked.length })
					: m.postmovo_publish_no_channels()
	);

	function toggle(id: string, on: boolean) {
		onchange(on ? [...checked, id] : checked.filter((value) => value !== id));
	}
</script>

{#if accounts.length > 1}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					variant={everyChannel ? 'outline' : 'secondary'}
					size="sm"
					class="max-w-56"
					data-testid="publish-channel-filter"
				>
					{#if only}
						<SocialAccountAvatar
							name={channelName(only)}
							platform={only.platform}
							avatarUrl={only.account_avatar_url}
							size="sm"
							class="size-4 shrink-0"
						/>
					{:else}
						<ThemeIcon role="plugin" class="size-4" />
					{/if}
					<span class="truncate">{label}</span>
					<ThemeIcon role="chevron-down" class="size-4" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content align="start" class="max-h-96 w-64 overflow-y-auto">
			<DropdownMenu.CheckboxItem
				closeOnSelect={false}
				checked={everyChannel}
				onCheckedChange={(on) => onchange(on ? allIds : [])}
				>{m.common_select_all()}</DropdownMenu.CheckboxItem
			>
			<DropdownMenu.Separator />
			{#each accounts as account (account.id)}
				<DropdownMenu.CheckboxItem
					closeOnSelect={false}
					checked={checked.includes(account.id)}
					onCheckedChange={(on) => toggle(account.id, on)}
				>
					<SocialAccountAvatar
						name={channelName(account)}
						platform={account.platform}
						avatarUrl={account.account_avatar_url}
						size="sm"
						class="size-5 shrink-0"
					/>
					<span class="truncate">{channelName(account)}</span>
				</DropdownMenu.CheckboxItem>
			{/each}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/if}
