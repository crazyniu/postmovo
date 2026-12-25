<script lang="ts">
	// What is known about one key, and what can be done with it.
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Panel, PanelRow } from '@openpost/ui/components/panel';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import type { MoreAction } from '../kit/actions.ts';
	import IconTile from '../kit/icon-tile.svelte';
	import { keyState, type ListedKey } from './api.ts';
	import { scopeLabel } from './scopes.ts';

	let {
		open = $bindable(false),
		key,
		workspace,
		time,
		choices
	}: {
		open?: boolean;
		key: ListedKey;
		/** Where the key works, in words. */
		workspace: string;
		time: (value: string | null | undefined) => string;
		/** What can be done with the key. */
		choices: readonly MoreAction[];
	} = $props();

	const state = $derived(keyState(key.status));
	const blocked = $derived(choices.find((choice) => choice.reason && choice.destructive));
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="api-key-details">
		<Drawer.Header title={key.name} description={scopeLabel(key.scope)}>
			{#snippet picture()}<IconTile icon="key" />{/snippet}
			{#snippet badge()}<Badge variant={state.tone}>{state.label}</Badge>{/snippet}
			{#snippet actions()}
				{#each choices as action (action.id)}
					<Button
						variant={action.destructive ? 'destructive' : 'outline'}
						disabled={Boolean(action.reason)}
						title={action.reason}
						onclick={action.run}
					>
						<ThemeIcon role={action.icon} class="size-4" />{action.label}
					</Button>
				{/each}
			{/snippet}
		</Drawer.Header>
		<Drawer.Body>
			{#if blocked?.reason}<InlineNotice tone="info" message={blocked.reason} />{/if}
			<Panel>
				{#if key.owner_name}
					<PanelRow label={m.postmovo_api_member()}><bdi>{key.owner_name}</bdi></PanelRow>
				{/if}
				<PanelRow label={m.postmovo_api_key()}>
					<bdi class="font-mono">{key.token_prefix}…</bdi>
				</PanelRow>
				<PanelRow label={m.settings_workspace()}><bdi>{workspace}</bdi></PanelRow>
				<PanelRow label={m.media_created()}>{time(key.created_at)}</PanelRow>
				<PanelRow label={m.settings_last_used()}>
					{time(key.last_used_at) || m.postmovo_api_never_used()}
				</PanelRow>
				<PanelRow label={m.settings_expires()}>
					{time(key.expires_at) || m.settings_never()}
				</PanelRow>
				{#if key.revoked_at}
					<PanelRow label={m.postmovo_api_revoked_on()}>{time(key.revoked_at)}</PanelRow>
				{/if}
			</Panel>
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
