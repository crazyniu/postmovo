<script lang="ts">
	// Puts one account or several into channel groups.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { socialAccountName } from '#lib/utils.ts';
	import { saveChannelGroup } from './api.ts';
	import { groupAccountIds, type ChannelGroup } from './groups.ts';

	let {
		open = $bindable(false),
		workspaceId,
		accounts,
		groups,
		onnew,
		onadded
	}: {
		open?: boolean;
		workspaceId: string;
		/** The accounts to add. */
		accounts: readonly SocialAccount[];
		groups: readonly ChannelGroup[];
		/** Makes a new group with these accounts instead. */
		onnew: () => void;
		onadded?: () => void;
	} = $props();

	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');

	const holdsAll = (group: ChannelGroup) => {
		const members = groupAccountIds(group);
		return accounts.every((account) => members.includes(account.id));
	};
	const names = $derived(accounts.map((account) => socialAccountName(account)).join(', '));

	$effect(() => {
		if (!open) return;
		untrack(() => {
			chosen = [];
			failure = '';
		});
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !chosen.length) return;
		busy = true;
		failure = '';
		try {
			for (const group of groups.filter(({ id }) => chosen.includes(id))) {
				const members = groupAccountIds(group);
				const added = accounts.map(({ id }) => id).filter((id) => !members.includes(id));
				await saveChannelGroup(workspaceId, group, group.name, [...members, ...added]);
				chosen = chosen.filter((id) => id !== group.id);
			}
			open = false;
			onadded?.();
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_groups_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="add-to-group-drawer">
		<Drawer.Header title={m.postmovo_connections_add_to_group()} description={names} />
		<form class="contents" onsubmit={save}>
			<Drawer.Body>
				{#if groups.length}
					<div data-slot="choice-list">
						{#each groups as group (group.id)}
							{@const inside = holdsAll(group)}
							<label data-slot="choice">
								<Checkbox
									checked={inside || chosen.includes(group.id)}
									disabled={inside}
									onCheckedChange={(on) =>
										(chosen =
											on === true ? [...chosen, group.id] : chosen.filter((id) => id !== group.id))}
								/>
								<span class="min-w-0 flex-1 truncate">{group.name}</span>
								<span class="text-muted-foreground tabular-nums"
									>{groupAccountIds(group).length}</span
								>
							</label>
						{/each}
					</div>
				{:else}
					<p class="text-muted-foreground">{m.postmovo_connections_add_to_group_hint()}</p>
				{/if}
				<Button type="button" variant="outline" class="justify-self-start" onclick={onnew}>
					<ThemeIcon role="add" class="size-4" />{m.postmovo_ideas_new_group()}
				</Button>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			</Drawer.Body>
			<Drawer.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !chosen.length}
					>{m.common_save()}</Button
				>
			</Drawer.Footer>
		</form>
	</Drawer.Content>
</Drawer.Root>
