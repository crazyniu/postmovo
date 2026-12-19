<script lang="ts">
	// PostMovo fork: Settings › Webhooks. Endpoints belong to the workspace and
	// API keys manage the same ones; each gets signed post events.
	import { createQuery } from '@tanstack/svelte-query';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import CopyButton from '#lib/components/copy-button.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { formatRelativeTime } from '#lib/format-relative-time.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import {
		createWebhook,
		deleteWebhook,
		resendDelivery,
		updateWebhook,
		webhookDeliveriesQueryOptions,
		webhooksQueryOptions,
		type Webhook,
		type WebhookDelivery
	} from './api.ts';
	import { eventDescription } from './events.ts';

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const canEdit = $derived(workspaceCtx.currentWorkspace?.can_edit === true);
	const webhooks = createQuery(() => webhooksQueryOptions(workspaceId));
	const deliveries = createQuery(() => webhookDeliveriesQueryOptions(workspaceId));
	const list = $derived(webhooks.data?.webhooks ?? []);
	const events = $derived(webhooks.data?.events ?? []);
	const endpointURL = $derived(new Map(list.map((webhook) => [webhook.id, webhook.url])));

	let editorOpen = $state(false);
	let editing = $state.raw<Webhook>();
	let url = $state('');
	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');
	let secret = $state('');
	let secretOpen = $state(false);
	let deleting = $state.raw<Webhook>();
	let deleteOpen = $state(false);
	let resending = $state('');

	function openEditor(webhook?: Webhook) {
		editing = webhook;
		url = webhook?.url ?? '';
		chosen = webhook
			? [...(webhook.events ?? [])]
			: events.filter((event) => event !== 'post.scheduled');
		failure = '';
		editorOpen = true;
	}

	function toggle(event: string, on: boolean) {
		chosen = on ? [...chosen, event] : chosen.filter((item) => item !== event);
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !url.trim() || !chosen.length) return;
		busy = true;
		failure = '';
		try {
			if (editing) {
				await updateWebhook(workspaceId, editing.id, { url: url.trim(), events: chosen });
			} else {
				secret = await createWebhook(workspaceId, url.trim(), chosen);
				secretOpen = Boolean(secret);
			}
			editorOpen = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_webhooks_save_failed());
		} finally {
			busy = false;
		}
	}

	async function setEnabled(webhook: Webhook, enabled: boolean) {
		try {
			await updateWebhook(workspaceId, webhook.id, { enabled });
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_webhooks_save_failed()), 'error');
		}
	}

	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const webhook = deleting;
		if (!webhook) return { ok: false };
		try {
			await deleteWebhook(workspaceId, webhook.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_webhooks_save_failed()) };
		}
	}

	async function resend(delivery: WebhookDelivery) {
		resending = delivery.id;
		try {
			await resendDelivery(workspaceId, delivery.id);
			showToast(m.postmovo_webhooks_resent(), 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_webhooks_resend_failed()), 'error');
		} finally {
			resending = '';
		}
	}

	function eventSummary(webhook: Webhook) {
		if (events.length && events.every((event) => webhook.events?.includes(event))) {
			return m.postmovo_webhooks_all_events();
		}
		return (webhook.events ?? []).join(', ');
	}

	function deliverySummary(webhook: Webhook) {
		if (webhook.failing) {
			return m.postmovo_webhooks_failures({ count: webhook.consecutive_failures });
		}
		if (webhook.last_delivery_at) {
			return m.postmovo_webhooks_last_delivery({
				time: formatRelativeTime(webhook.last_delivery_at)
			});
		}
		return m.postmovo_webhooks_no_deliveries();
	}

	function deliveryLabel(delivery: WebhookDelivery) {
		if (delivery.response_status) return String(delivery.response_status);
		if (delivery.status === 'pending') return m.common_pending();
		if (delivery.status === 'delivered') return m.settings_invitation_status_delivered();
		if (delivery.status === 'cancelled') return m.common_cancelled();
		return m.activity_status_failed();
	}

	function deliveryTone(delivery: WebhookDelivery) {
		if (delivery.status === 'delivered') return 'success' as const;
		if (delivery.status === 'pending') return 'neutral' as const;
		return 'destructive' as const;
	}

	function host(value: string | undefined) {
		if (!value) return '';
		try {
			return new URL(value).host;
		} catch {
			return value;
		}
	}
</script>

<div class="mb-6 flex flex-wrap items-start gap-3">
	<p class="min-w-0 flex-1 text-sm text-muted-foreground">{m.postmovo_webhooks_intro()}</p>
	{#if canEdit && list.length}
		<Button variant="focal" onclick={() => openEditor()} data-testid="webhooks-add">
			<ThemeIcon role="add" class="size-4" />{m.postmovo_webhooks_add()}
		</Button>
	{/if}
</div>

{#if webhooks.isPending}
	<div class="grid gap-2">
		{#each [0, 1] as row (row)}<Skeleton class="h-14 w-full" />{/each}
	</div>
{:else if webhooks.error}
	<InlineNotice
		tone="error"
		message={toUserMessage(webhooks.error, m.postmovo_webhooks_load_failed())}
	/>
{:else if !list.length}
	<div
		class="grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
		data-testid="webhooks-empty"
	>
		<ThemeIcon role="link" class="size-8 text-muted-foreground" />
		<p class="font-medium">{m.postmovo_webhooks_empty_title()}</p>
		<p class="max-w-sm text-sm text-muted-foreground">{m.postmovo_webhooks_empty()}</p>
		{#if canEdit}
			<Button variant="focal" onclick={() => openEditor()} data-testid="webhooks-add">
				<ThemeIcon role="add" class="size-4" />{m.postmovo_webhooks_add()}
			</Button>
		{/if}
	</div>
{:else}
	<ul class="divide-y rounded-xl border" data-testid="webhooks-list">
		{#each list as webhook (webhook.id)}
			<li class="flex min-h-14 items-center gap-3 px-4 py-2.5">
				<div class="min-w-0 flex-1">
					<p class="truncate font-mono text-sm font-medium" title={webhook.url}>{webhook.url}</p>
					<p class="truncate text-xs text-muted-foreground">
						{eventSummary(webhook)} · {deliverySummary(webhook)}
					</p>
				</div>
				{#if !webhook.enabled}
					<Badge>{m.workflows_paused()}</Badge>
				{:else if webhook.failing}
					<Badge tone="destructive">{m.postmovo_webhooks_failing()}</Badge>
				{:else}
					<Badge tone="success">{m.workflows_active()}</Badge>
				{/if}
				{#if canEdit}
					<DropdownMenu.Root>
						<DropdownMenu.Trigger>
							{#snippet child({ props })}
								<Button
									{...props}
									size="icon-sm"
									variant="ghost"
									aria-label={m.common_more_actions()}
									><ThemeIcon role="more-horizontal" class="size-4" /></Button
								>
							{/snippet}
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end" class="w-44">
							<DropdownMenu.Item onSelect={() => openEditor(webhook)}>
								<ThemeIcon role="edit" class="size-4" />{m.common_edit()}
							</DropdownMenu.Item>
							<DropdownMenu.Item onSelect={() => setEnabled(webhook, !webhook.enabled)}>
								<ProtectedIcon icon={webhook.enabled ? 'pause' : 'play'} class="size-4" />
								{webhook.enabled ? m.video_editor_pause() : m.ideate_resume()}
							</DropdownMenu.Item>
							<DropdownMenu.Item
								variant="destructive"
								onSelect={() => {
									deleting = webhook;
									deleteOpen = true;
								}}
							>
								<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
							</DropdownMenu.Item>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				{/if}
			</li>
		{/each}
	</ul>

	<section class="mt-8" data-testid="webhooks-deliveries">
		<h2 class="mb-3 text-sm font-semibold">{m.postmovo_webhooks_recent()}</h2>
		{#if deliveries.isPending}
			<Skeleton class="h-12 w-full" />
		{:else if deliveries.error}
			<InlineNotice
				tone="error"
				message={toUserMessage(deliveries.error, m.postmovo_webhooks_load_failed())}
			/>
		{:else if !deliveries.data?.length}
			<p class="text-sm text-muted-foreground">{m.postmovo_webhooks_no_deliveries()}</p>
		{:else}
			<ul class="divide-y rounded-xl border">
				{#each deliveries.data as delivery (delivery.id)}
					<li class="flex min-h-12 flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2 text-sm">
						<Badge tone={deliveryTone(delivery)}>{deliveryLabel(delivery)}</Badge>
						<span class="font-mono">{delivery.event_type}</span>
						<span class="min-w-0 flex-1 truncate text-muted-foreground"
							>{host(endpointURL.get(delivery.webhook_id))}</span
						>
						<span class="text-muted-foreground">{formatRelativeTime(delivery.created_at)}</span>
						{#if canEdit && (delivery.status === 'failed' || delivery.status === 'cancelled')}
							<Button
								variant="ghost"
								size="sm"
								disabled={resending === delivery.id}
								onclick={() => resend(delivery)}
							>
								<ThemeIcon role="refresh" class="size-4" />{m.settings_invitation_resend()}
							</Button>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>
{/if}

<Dialog.Root bind:open={editorOpen}>
	<Dialog.Content class="sm:max-w-lg" data-testid="webhook-editor">
		<Dialog.Header>
			<Dialog.Title>{editing ? m.postmovo_webhooks_edit() : m.postmovo_webhooks_add()}</Dialog.Title
			>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={save}>
			<div class="grid gap-1.5">
				<Label for="webhook-url">{m.postmovo_webhooks_url()}</Label>
				<Input
					id="webhook-url"
					type="url"
					inputmode="url"
					placeholder="https://"
					bind:value={url}
					maxlength={2048}
					required
				/>
			</div>
			<fieldset class="grid gap-2">
				<legend class="mb-1.5 text-sm font-medium">{m.postmovo_webhooks_events()}</legend>
				{#each events as event (event)}
					<label class="flex items-start gap-2.5 py-1 text-sm">
						<Checkbox
							class="mt-0.5"
							checked={chosen.includes(event)}
							onCheckedChange={(on) => toggle(event, on === true)}
						/>
						<span class="grid gap-0.5">
							<span class="font-mono">{event}</span>
							<span class="text-xs text-muted-foreground">{eventDescription(event)}</span>
						</span>
					</label>
				{/each}
			</fieldset>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="ghost" onclick={() => (editorOpen = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !url.trim() || !chosen.length}
					>{editing ? m.common_save() : m.postmovo_webhooks_add()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	bind:open={secretOpen}
	onOpenChange={(open) => {
		if (!open) secret = '';
	}}
>
	<Dialog.Content class="sm:max-w-lg" data-testid="webhook-secret">
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_webhooks_added()}</Dialog.Title>
			<Dialog.Description>{m.postmovo_webhooks_secret_hint()}</Dialog.Description>
		</Dialog.Header>
		<div class="flex items-center gap-2 rounded-lg border bg-muted/40 p-2 ps-3">
			<code class="min-w-0 flex-1 font-mono text-sm break-all" data-testid="webhook-secret-value"
				>{secret}</code
			>
			<CopyButton
				variant="outline"
				size="sm"
				value={secret}
				scopeKey={`webhook-secret:${workspaceId}`}
				errorMessage={m.interaction_copy_failed()}
			/>
		</div>
		<Dialog.Footer>
			<Button
				variant="focal"
				onclick={() => {
					secretOpen = false;
					secret = '';
				}}>{m.common_done()}</Button
			>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_webhooks_delete_title()}
	description={m.postmovo_webhooks_delete_description({ url: deleting?.url ?? '' })}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
