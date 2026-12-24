<script lang="ts">
	// Adds an endpoint or changes one: where events go and which ones. A new
	// endpoint's signing secret is shown here once.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ActionButtons from '../kit/action-buttons.svelte';
	import type { MoreAction } from '../kit/actions.ts';
	import CopyLine from '../kit/copy-line.svelte';
	import { createWebhook, updateWebhook, type Webhook } from './api.ts';
	import { eventDescription, eventGroups } from './events.ts';
	import WebhookStatus from './webhook-status.svelte';

	let {
		open = $bindable(false),
		workspaceId,
		webhook,
		events,
		actions
	}: {
		open?: boolean;
		workspaceId: string;
		/** The endpoint to change; a new one without it. */
		webhook?: Webhook;
		/** The events the server offers. */
		events: readonly string[];
		actions: readonly MoreAction[];
	} = $props();

	const uid = $props.id();
	const groups = $derived(eventGroups(events));
	let url = $state('');
	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');
	let secret = $state('');

	const id = $derived(webhook?.id ?? '');
	$effect(() => {
		void id;
		if (!open) return;
		untrack(() => {
			secret = '';
			url = webhook?.url ?? '';
			chosen = webhook
				? [...(webhook.events ?? [])]
				: events.filter((event) => event !== 'post.scheduled');
			failure = '';
		});
	});

	const isChosen = (event: string) => chosen.includes(event);
	function choose(some: readonly string[], on: boolean) {
		chosen = events.filter((event) => (some.includes(event) ? on : isChosen(event)));
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !url.trim() || !chosen.length) return;
		busy = true;
		failure = '';
		try {
			if (webhook) {
				await updateWebhook(workspaceId, webhook.id, { url: url.trim(), events: chosen });
				open = false;
			} else {
				secret = await createWebhook(workspaceId, url.trim(), chosen);
				if (!secret) open = false;
			}
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_webhooks_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

{#snippet buttons()}<ActionButtons {actions} />{/snippet}
{#snippet badge()}{#if webhook}<WebhookStatus {webhook} />{/if}{/snippet}

<Drawer.Root bind:open>
	<Drawer.Content data-testid="webhook-drawer">
		{#if secret}
			<Drawer.Header
				title={m.postmovo_webhooks_added()}
				description={m.postmovo_webhooks_secret_hint()}
			/>
			<Drawer.Body>
				<CopyLine
					value={secret}
					label={m.postmovo_webhooks_secret()}
					testId="webhook-secret-value"
				/>
			</Drawer.Body>
			<Drawer.Footer>
				<Button variant="focal" onclick={() => (open = false)}>{m.common_done()}</Button>
			</Drawer.Footer>
		{:else}
			<Drawer.Header
				title={webhook ? m.postmovo_webhooks_edit() : m.postmovo_webhooks_add()}
				description={webhook ? '' : m.postmovo_webhooks_intro()}
				badge={webhook ? badge : undefined}
				actions={webhook ? buttons : undefined}
			/>
			<form class="contents" onsubmit={save}>
				<Drawer.Body>
					<div class="grid gap-1.5">
						<Label for={`${uid}-url`}>{m.postmovo_webhooks_url()}</Label>
						<Input
							id={`${uid}-url`}
							type="url"
							inputmode="url"
							placeholder="https://example.com/webhooks"
							bind:value={url}
							maxlength={2048}
							required
						/>
					</div>
					<fieldset class="grid gap-3">
						<legend class="mb-1.5 font-medium">{m.postmovo_webhooks_events()}</legend>
						<div class="flex items-center gap-2">
							<span class="min-w-0 flex-1 text-muted-foreground" aria-live="polite"
								>{m.postmovo_webhooks_events_selected({
									count: chosen.length,
									total: events.length
								})}</span
							>
							<Button
								variant="ghost"
								size="sm"
								disabled={!chosen.length}
								onclick={() => choose(events, false)}>{m.compose_clear()}</Button
							>
							<Button
								variant="outline"
								size="sm"
								disabled={chosen.length === events.length}
								onclick={() => choose(events, true)}>{m.common_select_all()}</Button
							>
						</div>
						{#each groups as group (group.id)}
							{@const count = group.events.filter(isChosen).length}
							<div class="grid gap-2" role="group" aria-label={group.label}>
								<label class="flex items-center gap-2">
									<Checkbox
										checked={count === group.events.length}
										indeterminate={count > 0 && count < group.events.length}
										onCheckedChange={(on) => choose(group.events, on === true)}
									/>
									<span class="font-medium">{group.label}</span>
									<span class="text-muted-foreground tabular-nums"
										>{count}/{group.events.length}</span
									>
								</label>
								<div class="grid grid-cols-2 gap-x-3 gap-y-2">
									{#each group.events as event (event)}
										<label class="flex min-w-0 items-start gap-2">
											<Checkbox
												class="mt-0.5"
												checked={isChosen(event)}
												onCheckedChange={(on) => choose([event], on === true)}
											/>
											<span class="grid min-w-0">
												<span class="break-words">{event}</span>
												<span data-theme-type="metadata" class="text-muted-foreground"
													>{eventDescription(event)}</span
												>
											</span>
										</label>
									{/each}
								</div>
							</div>
						{/each}
					</fieldset>
					{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				</Drawer.Body>
				<Drawer.Footer>
					<Button type="button" variant="outline" onclick={() => (open = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" variant="focal" disabled={busy || !url.trim() || !chosen.length}
						>{webhook ? m.common_save() : m.postmovo_webhooks_add()}</Button
					>
				</Drawer.Footer>
			</form>
		{/if}
	</Drawer.Content>
</Drawer.Root>
