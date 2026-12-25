<script lang="ts">
	import * as Field from '@openpost/ui/components/field';
	// Makes a channel group or changes one: its name and the accounts in it.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import type { SocialAccount } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import AccountLine from '../kit/account-line.svelte';
	import { saveChannelGroup } from './api.ts';
	import { groupAccountIds, type ChannelGroup } from './groups.ts';

	let {
		open = $bindable(false),
		workspaceId,
		accounts,
		group,
		startWith = []
	}: {
		open?: boolean;
		workspaceId: string;
		accounts: readonly SocialAccount[];
		/** The group to change; a new one without it. */
		group?: ChannelGroup;
		/** Accounts a new group begins with. */
		startWith?: readonly string[];
	} = $props();

	const uid = $props.id();
	let name = $state('');
	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');

	$effect(() => {
		if (!open) return;
		untrack(() => {
			name = group?.name ?? '';
			const wanted = group ? groupAccountIds(group) : startWith;
			// Accounts removed from the workspace drop out when the group is saved.
			chosen = accounts.map(({ id }) => id).filter((id) => wanted.includes(id));
			failure = '';
		});
	});

	function choose(id: string, on: boolean) {
		chosen = accounts
			.map((account) => account.id)
			.filter((candidate) => (candidate === id ? on : chosen.includes(candidate)));
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !name.trim() || !chosen.length) return;
		busy = true;
		failure = '';
		try {
			await saveChannelGroup(workspaceId, group, name.trim(), chosen);
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_groups_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Drawer.Root bind:open {busy}>
	<Drawer.Content data-testid="group-drawer">
		<Drawer.Header
			title={group ? m.postmovo_groups_edit() : m.postmovo_ideas_new_group()}
			description={group ? '' : m.postmovo_connections_add_to_group_hint()}
		/>
		<form class="contents" onsubmit={save}>
			<Drawer.Body>
				<div class="grid gap-1.5">
					<Label for={`${uid}-name`}>{m.postmovo_ideas_group_name()}</Label>
					<Input
						id={`${uid}-name`}
						bind:value={name}
						maxlength={100}
						placeholder={m.postmovo_groups_name_placeholder()}
						required
					/>
				</div>
				<Field.Set class="grid gap-1.5">
					<Field.Legend variant="label">{m.postmovo_sidebar_channels()}</Field.Legend>
					<div data-slot="choice-list">
						{#each accounts as account (account.id)}
							<label data-slot="choice">
								<Checkbox
									checked={chosen.includes(account.id)}
									onCheckedChange={(on) => choose(account.id, on === true)}
								/>
								<AccountLine {account} />
							</label>
						{/each}
					</div>
				</Field.Set>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			</Drawer.Body>
			<Drawer.Footer>
				<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" disabled={busy || !name.trim() || !chosen.length}
					>{m.common_save()}</Button
				>
			</Drawer.Footer>
		</form>
	</Drawer.Content>
</Drawer.Root>
