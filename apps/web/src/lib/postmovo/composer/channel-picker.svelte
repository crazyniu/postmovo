<script lang="ts">
	// PostMovo fork: Buffer's channel row at the top of the composer. Each
	// connected channel is an avatar to switch on or off; a dot marks a chosen
	// channel with something to fix. Upstream's Social Sets appear as Buffer's
	// channel groups, a menu at the end of the row, for people who can see them.
	import type { ComponentProps } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import type SocialSetControl from '#lib/components/social-set-control.svelte';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ChannelGroupsMenu from '../channel-groups/channel-groups-menu.svelte';
	import { featureVisibilityQueryOptions } from '../shell.ts';

	let { selectedSetId = $bindable(''), ...props }: ComponentProps<typeof SocialSetControl> =
		$props();

	const visibility = createQuery(() => featureVisibilityQueryOptions());
	const setsShown = $derived(
		visibility.isSuccess && !(visibility.data.hidden ?? []).includes('social_sets')
	);
	const accounts = $derived(props.accounts.filter((account) => account.platform !== 'whatsapp'));
	const selected = $derived(new Set(props.selectedAccountIds ?? []));
</script>

<div
	role="group"
	aria-label={m.postmovo_sidebar_channels()}
	class="flex flex-wrap items-center gap-2"
	data-testid="composer-channel-picker"
>
	{#each accounts as account (account.id)}
		{@const on = selected.has(account.id)}
		{@const name = destinationAccountLabel(account)}
		{@const issues = on ? (props.accountIssues?.[account.id] ?? []) : []}
		{@const note = props.accountConstraints?.[account.id] ?? ''}
		<button
			type="button"
			aria-pressed={on}
			disabled={props.disabled}
			title={[name, ...issues, note].filter(Boolean).join(' · ')}
			class={[
				'relative rounded-full transition focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:outline-none disabled:cursor-not-allowed [@media(pointer:coarse)]:p-1',
				on ? '' : 'opacity-40 grayscale hover:opacity-75 hover:grayscale-0'
			]}
			onclick={() => props.onToggle?.(account)}
			data-testid="composer-channel"
		>
			<SocialAccountAvatar
				name={account.account_username || account.slug}
				platform={account.platform}
				avatarUrl={account.account_avatar_url}
			/>
			{#if on}
				<span
					class="absolute -end-0.5 -top-0.5 flex size-4 items-center justify-center rounded-full bg-primary text-primary-foreground ring-2 ring-background"
					aria-hidden="true"><ThemeIcon role="check" class="size-2.5" /></span
				>
			{/if}
			{#if issues.length > 0}
				<span
					class="absolute -end-0.5 -bottom-0.5 size-2.5 rounded-full bg-destructive ring-2 ring-background"
					aria-hidden="true"
				></span>
			{/if}
			<span class="sr-only">{name}{issues.length ? `: ${issues.join(', ')}` : ''}</span>
		</button>
	{/each}
	{#if setsShown}
		<ChannelGroupsMenu
			workspaceId={props.workspaceId}
			selectedAccountIds={props.selectedAccountIds ?? []}
			bind:selectedSetId
			disabled={props.disabled}
			autoApplyDefault={props.autoApplyDefault}
			onApply={props.onApply}
			onSelectAll={props.onSelectAll}
		/>
	{/if}
</div>
