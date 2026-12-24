<script lang="ts">
	// PostMovo fork: Buffer's composer footer. New posts get Save draft,
	// "Create another", a timing menu (Next available, Share now, Custom time)
	// and the Add to Queue button; an edited post keeps Save changes with the
	// same menu. Takes upstream ComposerPublishActions' props plus the timing.
	import type { ComponentProps } from 'svelte';
	import { goto } from '$app/navigation';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import * as Tooltip from '@openpost/ui/components/tooltip';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import AsyncActionButton from '#lib/components/async-action-button.svelte';
	import ComposerPublishActions from '#lib/components/composer-publish-actions.svelte';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.ts';
	import { composerPrefs } from './composer-prefs.svelte.ts';

	type Props = ComponentProps<typeof ComposerPublishActions> & {
		// True when the post takes the next free queue time rather than a chosen one.
		queued?: boolean;
		// The time the post will get: the next free slot or the chosen time.
		when?: string;
		// Saves the draft and clears the composer for the next post.
		onSaveAndNew?: () => void;
		// Sends the draft to an approver; absent where nobody can approve.
		onRequestApproval?: () => void;
		// The post cannot go out before that, so it is the main button.
		approvalFirst?: boolean;
	};

	let {
		primary,
		scheduleLabel,
		busy,
		deleting,
		canOpenSchedule,
		canPublish,
		publishDisabledReason,
		class: className = '',
		onSchedule,
		onPublish,
		onDelete,
		queued = true,
		when = '',
		onSaveAndNew,
		onRequestApproval,
		approvalFirst = false
	}: Props = $props();

	const uid = $props.id();
	const blockedDescriptionId = `${uid}-blocked`;
	const createAnotherId = `${uid}-create-another`;
	const editing = $derived(primary.kind === 'edit');
	const blockedReasons = $derived.by(() => {
		if (primary.kind === 'edit' || primary.enabled || busy) return [];
		if (primary.blockedReasons.length) return primary.blockedReasons;
		return primary.disabledReason ? [primary.disabledReason] : [];
	});
	const primaryLabel = $derived(
		approvalFirst
			? m.review_send()
			: queued
				? m.postmovo_publish_add_to_queue()
				: m.workflows_schedule()
	);
	const timingLabel = $derived(
		editing ? scheduleLabel : queued ? m.postmovo_composer_next_available() : when
	);

	function saveDraft() {
		if (composerPrefs.createAnother && onSaveAndNew) {
			onSaveAndNew();
			return;
		}
		// Leaving the composer saves the draft first.
		void goto(resolveAppPath('/publications?tab=drafts'));
	}
</script>

<div
	class={cn('flex min-w-0 flex-wrap items-center gap-2 md:gap-3', className)}
	data-testid={editing ? 'composer-edit-actions' : 'composer-action-controls'}
>
	{#if primary.kind === 'schedule'}
		<label
			for={createAnotherId}
			class="flex min-h-11 items-center gap-2 text-sm text-muted-foreground md:min-h-0"
		>
			<Checkbox
				id={createAnotherId}
				checked={composerPrefs.createAnother}
				onCheckedChange={(value) => (composerPrefs.createAnother = value === true)}
				data-testid="composer-create-another"
			/>
			{m.workspace_activation_create_another()}
		</label>
		<span class="h-5 w-px bg-border max-sm:hidden" aria-hidden="true"></span>
		<Button
			type="button"
			variant="ghost"
			size="sm"
			class="h-11 px-3 md:h-8"
			disabled={busy || deleting}
			onclick={saveDraft}
			data-testid="composer-save-draft"
		>
			{m.common_save_draft()}
		</Button>
	{/if}
	<span class="flex-1"></span>
	<div class="flex min-w-0 items-center max-sm:w-full">
		{@render timingMenu()}
		{#if primary.kind === 'edit'}
			<Button
				variant="focal"
				size="sm"
				class="h-11 shrink-0 gap-1.5 rounded-s-none px-4 md:h-8"
				onclick={primary.onSave}
				disabled={busy || !primary.enabled}
				data-testid="composer-save-changes"
			>
				{#if primary.saving}<ProtectedIcon
						icon="loading"
						class="size-3.5 animate-spin motion-reduce:animate-none"
					/>{/if}
				<span>{primary.saving ? m.common_saving() : m.common_save_changes()}</span>
			</Button>
		{:else if blockedReasons.length}
			{@const onBlocked = primary.onBlocked}
			<Tooltip.Root>
				<Tooltip.Trigger>
					{#snippet child({ props })}
						<Button
							{...props}
							type="button"
							size="sm"
							class="h-11 shrink-0 cursor-not-allowed rounded-s-none border-transparent bg-disabled px-4 text-disabled-foreground shadow-none hover:bg-disabled active:transform-none max-sm:flex-1 md:h-8"
							aria-disabled="true"
							aria-describedby={blockedDescriptionId}
							onclick={onBlocked}
							data-testid="composer-primary-delivery-action"
						>
							{primaryLabel}
						</Button>
					{/snippet}
				</Tooltip.Trigger>
				<Tooltip.Content class="max-w-xs">
					<ul class="space-y-1 text-sm">
						{#each blockedReasons as reason (reason)}<li>{reason}</li>{/each}
					</ul>
				</Tooltip.Content>
			</Tooltip.Root>
			<span id={blockedDescriptionId} class="sr-only">{blockedReasons.join(' ')}</span>
		{:else}
			{@const schedule = primary}
			<Tooltip.Tip label={schedule.enabled ? '' : schedule.disabledReason}>
				{#snippet trigger(tipProps)}
					<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
					<span
						{...tipProps}
						tabindex={!schedule.enabled ? 0 : undefined}
						class="inline-flex shrink-0 max-sm:flex-1"
					>
						<AsyncActionButton
							type="button"
							variant="focal"
							size="sm"
							class="h-11 shrink-0 rounded-s-none px-4 max-sm:flex-1 md:h-8"
							disabled={!schedule.enabled}
							state={busy || schedule.busy ? 'pending' : 'idle'}
							onclick={approvalFirst ? onRequestApproval : schedule.onQuickSchedule}
							label={primaryLabel}
							announce={false}
							data-testid="composer-primary-delivery-action"
						/>
					</span>
				{/snippet}
			</Tooltip.Tip>
		{/if}
	</div>
</div>

{#snippet timingMenu()}
	<DropdownMenu.Root>
		<DropdownMenu.Trigger>
			{#snippet child({ props })}
				<Button
					{...props}
					type="button"
					variant="outline"
					size="sm"
					class="h-11 min-w-0 gap-1.5 rounded-e-none border-e-0 px-3 max-sm:flex-1 md:h-8"
					disabled={busy || deleting}
					aria-label={timingLabel
						? `${m.compose_other_ways_to_publish()}: ${timingLabel}`
						: m.compose_other_ways_to_publish()}
					data-testid={editing ? 'composer-edit-menu' : 'composer-delivery-menu'}
				>
					<ThemeIcon role="time" class="size-3.5 shrink-0" />
					<span class="truncate">{timingLabel || m.compose_other_ways_to_publish()}</span>
					<ThemeIcon role="chevron-down" class="size-3.5 shrink-0" />
				</Button>
			{/snippet}
		</DropdownMenu.Trigger>
		<DropdownMenu.Content class="w-72" align="end">
			{#if primary.kind === 'schedule' && !approvalFirst}
				<DropdownMenu.Item
					disabled={!primary.enabled}
					reason={primary.disabledReason}
					onSelect={primary.onQuickSchedule}
					data-testid="composer-menu-queue"
				>
					<ThemeIcon role="time" class="size-4" />
					<span class="flex min-w-0 flex-col">
						<span>{m.postmovo_publish_add_to_queue()}</span>
						{#if queued && when}<span class="text-xs text-muted-foreground"
								>{m.postmovo_composer_queue_hint({ schedule: when })}</span
							>{/if}
					</span>
				</DropdownMenu.Item>
			{/if}
			{#if !approvalFirst}
				<DropdownMenu.Item
					disabled={!canPublish}
					reason={publishDisabledReason}
					onSelect={onPublish}
					data-testid="composer-menu-share-now"
				>
					<ThemeIcon role="send" class="size-4" />
					<span class="flex min-w-0 flex-col">
						<span>{m.postmovo_publish_share_now()}</span>
						<span class="text-xs text-muted-foreground">{m.postmovo_composer_share_hint()}</span>
					</span>
				</DropdownMenu.Item>
			{/if}
			<DropdownMenu.Item
				disabled={!canOpenSchedule}
				onSelect={onSchedule}
				data-testid="composer-menu-custom-time"
			>
				<ThemeIcon role="calendar" class="size-4" />
				<span class="flex min-w-0 flex-col">
					<span>{m.postmovo_composer_custom_time()}</span>
					<span class="text-xs text-muted-foreground">{m.postmovo_composer_custom_hint()}</span>
				</span>
			</DropdownMenu.Item>
			{#if primary.kind === 'schedule' && onRequestApproval}
				<DropdownMenu.Item onSelect={onRequestApproval} data-testid="composer-menu-approval">
					<ThemeIcon role="check" class="size-4" />
					<span class="flex min-w-0 flex-col">
						<span>{m.review_send()}</span>
						<span class="text-xs text-muted-foreground">{m.postmovo_composer_approval_hint()}</span>
					</span>
				</DropdownMenu.Item>
			{/if}
			{#if primary.kind === 'edit' && primary.onMoveToDrafts}
				<DropdownMenu.Item onclick={primary.onMoveToDrafts} data-testid="composer-move-to-drafts">
					<ThemeIcon role="file" class="size-4" />
					{m.compose_move_to_drafts()}
				</DropdownMenu.Item>
			{/if}
			{#if onDelete}
				<DropdownMenu.Separator />
				<DropdownMenu.Item
					class="text-destructive focus:text-destructive"
					disabled={deleting}
					onclick={(event) => onDelete?.(event as MouseEvent)}
					data-testid="composer-delete"
				>
					{#if deleting}
						<ProtectedIcon icon="loading" class="size-4 animate-spin motion-reduce:animate-none" />
					{:else}
						<ThemeIcon role="delete" class="size-4" />
					{/if}
					{m.common_delete()}
				</DropdownMenu.Item>
			{/if}
		</DropdownMenu.Content>
	</DropdownMenu.Root>
{/snippet}
