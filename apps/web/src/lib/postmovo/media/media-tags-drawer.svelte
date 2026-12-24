<script lang="ts">
	// The tags of the media library: add one, rename it or delete it. Deleting a
	// tag never deletes its files.
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import FormField from '#lib/components/form-field.svelte';
	import RenameDialog from '#lib/components/rename-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { UserFacingError, toUserMessage } from '#lib/errors.ts';
	import {
		createMediaTag,
		deleteMediaTag,
		updateMediaTag,
		type MediaTag
	} from '#lib/media-tags.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		captureQueryMutationSession,
		queryMutationSessionIsCurrent
	} from '#lib/query/authorization-boundary.ts';
	import { showToast } from '#lib/toast.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import MoreMenu from '../kit/more-menu.svelte';

	let {
		open = $bindable(false),
		workspaceId,
		tags,
		onchanged
	}: {
		open?: boolean;
		workspaceId: string;
		tags: readonly MediaTag[];
		onchanged: () => void | Promise<void>;
	} = $props();

	const uid = $props.id();
	let name = $state('');
	let saving = $state(false);
	let error = $state('');
	let target = $state.raw<MediaTag | null>(null);
	let renameOpen = $state(false);
	let deleteOpen = $state(false);

	/** Writes, then reads the tags again; a changed account or workspace ends it quietly. */
	async function change(write: (workspace: string) => Promise<MediaTag | void>, done: string) {
		const session = captureQueryMutationSession();
		const workspace = workspaceId;
		const current = () => workspace === workspaceId && queryMutationSessionIsCurrent(session);
		try {
			await write(workspace);
		} catch (cause) {
			if (!current()) return false;
			throw new UserFacingError(toUserMessage(cause, m.media_tag_update_failed()));
		}
		if (!current()) return false;
		await onchanged();
		if (!current()) return false;
		showToast(done, 'success');
		return true;
	}

	async function add(event: SubmitEvent) {
		event.preventDefault();
		const next = name.trim();
		if (!next || saving) return;
		saving = true;
		error = '';
		try {
			if (await change((workspace) => createMediaTag(workspace, next), m.media_tag_created()))
				name = '';
		} catch (cause) {
			error = toUserMessage(cause, m.media_tag_create_failed());
		} finally {
			saving = false;
		}
	}

	async function rename(next: string) {
		const tag = target;
		if (tag) await change((id) => updateMediaTag(id, tag.id, next), m.media_tag_updated());
	}

	async function remove(): Promise<DestructiveActionOutcome> {
		const tag = target;
		if (!tag) return { ok: false };
		return { ok: await change((id) => deleteMediaTag(id, tag.id), m.media_tag_deleted()) };
	}

	const actionsFor = (tag: MediaTag): MoreAction[] => [
		{
			id: 'rename',
			label: m.common_rename(),
			icon: 'edit',
			run: () => {
				target = tag;
				renameOpen = true;
			}
		},
		{
			id: 'delete',
			label: m.common_delete(),
			icon: 'delete',
			destructive: true,
			run: () => {
				target = tag;
				deleteOpen = true;
			}
		}
	];
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="media-tags-drawer">
		<Drawer.Header title={m.media_manage_tags()} />
		<Drawer.Body>
			<form onsubmit={add} novalidate>
				<FormField id="{uid}-name" label={m.media_new_tag()} {error} touched={Boolean(error)}>
					{#snippet children({ id, describedBy, invalid })}
						<div class="flex gap-2">
							<Input
								{id}
								aria-describedby={describedBy}
								aria-invalid={invalid}
								bind:value={name}
								maxlength={64}
								placeholder={m.media_tag_name()}
								autocomplete="off"
							/>
							<Button type="submit" variant="outline" disabled={saving || !name.trim()}>
								<ThemeIcon role="add" class="size-4" />{m.common_add()}
							</Button>
						</div>
					{/snippet}
				</FormField>
			</form>
			{#if tags.length}
				<ul data-slot="choice-list">
					{#each tags as tag (tag.id)}
						<li>
							<div data-slot="choice">
								<ThemeIcon role="tag" class="size-4 text-muted-foreground" />
								<span class="min-w-0 flex-1 truncate font-medium"><bdi>{tag.name}</bdi></span>
								<span
									class="text-muted-foreground tabular-nums"
									title={m.media_tag_assets({ count: tag.item_count })}>{tag.item_count}</span
								>
								<MoreMenu
									actions={actionsFor(tag)}
									label={m.common_actions_for({ name: tag.name })}
								/>
							</div>
						</li>
					{/each}
				</ul>
			{:else}
				<p class="text-muted-foreground">{m.media_no_tags()}</p>
			{/if}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>

<RenameDialog
	bind:open={renameOpen}
	title={m.media_rename_tag()}
	description=""
	label={m.media_tag_name()}
	initialValue={target?.name ?? ''}
	onConfirm={rename}
/>
<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.media_delete_tag_title()}
	description={m.media_delete_tag_body({ name: target?.name ?? '' })}
	onConfirm={remove}
/>
