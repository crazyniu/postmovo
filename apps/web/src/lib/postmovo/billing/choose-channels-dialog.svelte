<script lang="ts">
	// PostMovo fork: a plan for fewer channels than are connected locks the
	// others. Here somebody picks the ones that stay in use.
	import { untrack } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { errorStatus, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import AccountLine from '../kit/account-line.svelte';
	import { keepChannels, planChannelsQueryOptions } from './channel-choice.ts';

	let { open = $bindable(), workspaceId }: { open: boolean; workspaceId: string } = $props();

	const choice = createQuery(() => ({ ...planChannelsQueryOptions(workspaceId), enabled: open }));
	const channels = $derived(choice.data?.channels ?? []);
	const places = $derived(choice.data?.places ?? 0);
	const severalWorkspaces = $derived(
		channels.some((channel) => channel.workspace_id !== channels[0]?.workspace_id)
	);

	// Those in use now, until somebody ticks.
	let ticked = $state.raw<ReadonlySet<string> | undefined>();
	const chosen = $derived(
		ticked ?? new Set(channels.filter((channel) => !channel.locked).map(({ id }) => id))
	);
	let saving = $state(false);
	let failure = $state('');
	$effect(() => {
		if (!open) return;
		untrack(() => {
			ticked = undefined;
			failure = '';
		});
	});

	function toggle(id: string) {
		const next = new Set(chosen);
		if (!next.delete(id)) next.add(id);
		ticked = next;
	}

	async function save() {
		if (saving) return;
		saving = true;
		failure = '';
		try {
			await keepChannels(workspaceId, chosen);
			showToast(m.postmovo_plan_channels_saved(), 'success');
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_plan_channels_failed());
			// The channels or the plan changed meanwhile: choose from what there is now.
			if (errorStatus(cause) === 422) {
				ticked = undefined;
				void choice.refetch();
			}
		} finally {
			saving = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		aria-busy={saving}
		showCloseButton={false}
		class="text-sm sm:max-w-md"
		data-testid="choose-channels-dialog"
	>
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_composer_channels_choose()}</Dialog.Title>
			{#if choice.data}
				<Dialog.Description>{m.postmovo_plan_channels_body({ count: places })}</Dialog.Description>
			{/if}
		</Dialog.Header>
		{#if choice.data}
			<ul class="-mx-2 max-h-80 overflow-y-auto" aria-label={m.postmovo_sidebar_channels()}>
				{#each channels as channel (channel.id)}
					<li>
						<label
							class="flex min-h-12 cursor-pointer items-center gap-3 rounded-lg px-2 py-1.5 hover:bg-navigation-hover has-focus-visible:ring-2 has-focus-visible:ring-ring has-disabled:cursor-default has-disabled:hover:bg-transparent"
						>
							<span class="min-w-0 flex-1">
								<AccountLine
									account={channel}
									detail={channel.closed
										? m.postmovo_plan_x_paid()
										: severalWorkspaces
											? channel.workspace_name
											: undefined}
								/>
							</span>
							<Checkbox
								checked={chosen.has(channel.id)}
								disabled={saving || channel.closed}
								onCheckedChange={() => toggle(channel.id)}
								data-testid="choose-channels-option"
							/>
						</label>
					</li>
				{/each}
			</ul>
		{:else if choice.error}
			<InlineNotice
				tone="error"
				message={toUserMessage(choice.error, m.postmovo_channels_load_failed())}
			>
				{#snippet actions()}
					<Button variant="outline" size="sm" onclick={() => choice.refetch()}
						>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
		{:else}
			<Skeleton class="h-48 rounded-lg" />
		{/if}
		{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		<Dialog.Footer class="sm:items-center">
			{#if choice.data}
				<span
					class={[
						'me-auto max-sm:order-last',
						chosen.size > places ? 'text-destructive' : 'text-muted-foreground'
					]}
					aria-live="polite"
					data-testid="choose-channels-count"
					>{m.postmovo_webhooks_events_selected({ count: chosen.size, total: places })}</span
				>
			{/if}
			<Button
				variant="outline"
				class="w-full sm:w-auto"
				disabled={saving}
				onclick={() => (open = false)}>{m.common_cancel()}</Button
			>
			<Button
				variant="focal"
				class="w-full sm:w-auto"
				disabled={saving || chosen.size === 0 || chosen.size !== places}
				onclick={save}
				data-testid="choose-channels-save">{m.common_save()}</Button
			>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
