<script lang="ts">
	import * as Field from '@openpost/ui/components/field';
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
	import { createWebhook, updateWebhook, type IssuedSecret, type Webhook } from './api.ts';
	import { eventDescription, eventGroups } from './events.ts';
	import {
		headerDrafts,
		headersComplete,
		headersToSend,
		type HeaderDraft
	} from './header-drafts.ts';
	import HeaderFields from './header-fields.svelte';
	import WebhookStatus from './webhook-status.svelte';

	let {
		open = $bindable(false),
		workspaceId,
		webhook,
		events,
		actions,
		issued = $bindable(),
		ontest
	}: {
		open?: boolean;
		workspaceId: string;
		/** The endpoint to change; a new one without it. */
		webhook?: Webhook;
		/** The events the server offers. */
		events: readonly string[];
		actions: readonly MoreAction[];
		/** A secret that was just made: the drawer shows it instead of the form. */
		issued?: IssuedSecret;
		ontest: (webhook: Webhook) => void;
	} = $props();

	const uid = $props.id();
	const groups = $derived(eventGroups(events));
	let name = $state('');
	let url = $state('');
	let headers = $state<HeaderDraft[]>([]);
	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');

	const id = $derived(webhook?.id ?? '');
	$effect(() => {
		void id;
		if (!open) return;
		untrack(() => {
			name = webhook?.name ?? '';
			headers = headerDrafts(webhook?.header_names);
			url = webhook?.url ?? '';
			chosen = webhook
				? [...(webhook.events ?? [])]
				: events.filter((event) => event !== 'post.scheduled');
			failure = '';
		});
	});

	// The server keeps a header's value for the address it was entered for.
	const moved = $derived(Boolean(webhook) && url.trim() !== webhook?.url);
	const unsaid = $derived(moved && headers.some(({ kept, value }) => kept && !value.trim()));
	const complete = $derived(
		Boolean(url.trim()) && chosen.length > 0 && headersComplete(headers, moved)
	);
	const isChosen = (event: string) => chosen.includes(event);
	function choose(some: readonly string[], on: boolean) {
		chosen = events.filter((event) => (some.includes(event) ? on : isChosen(event)));
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !complete) return;
		busy = true;
		failure = '';
		try {
			const draft = {
				name: name.trim(),
				url: url.trim(),
				events: chosen,
				headers: headersToSend(headers)
			};
			if (webhook) await updateWebhook(workspaceId, webhook.id, draft);
			else issued = await createWebhook(workspaceId, draft);
			if (!issued) open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_webhooks_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

{#snippet buttons()}<ActionButtons {actions} />{/snippet}
{#snippet badge()}{#if webhook}<WebhookStatus {webhook} />{/if}{/snippet}

<!-- A new endpoint's secret comes only with the answer, so the drawer waits for it. -->
<Drawer.Root bind:open {busy}>
	<Drawer.Content data-testid="webhook-drawer">
		{#if issued}
			{@const { webhook: made, secret } = issued}
			<Drawer.Header
				title={webhook ? m.postmovo_webhooks_secret_new() : m.postmovo_webhooks_added()}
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
				{#if made.enabled}
					<Button variant="outline" onclick={() => ontest(made)}
						>{m.postmovo_webhooks_test()}</Button
					>
				{/if}
				<Button onclick={() => (open = false)}>{m.common_done()}</Button>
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
						<Label for={`${uid}-name`}>
							{m.media_sort_name()}
							<span class="font-normal text-muted-foreground">({m.common_optional()})</span>
						</Label>
						<Input id={`${uid}-name`} bind:value={name} maxlength={60} autocomplete="off" />
					</div>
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
							aria-describedby={unsaid ? `${uid}-url-hint` : undefined}
						/>
						{#if unsaid}
							<p id={`${uid}-url-hint`} class="text-muted-foreground">
								{m.postmovo_webhooks_headers_again()}
							</p>
						{/if}
					</div>
					<Field.Set class="grid gap-3">
						<Field.Legend variant="label">{m.postmovo_webhooks_events()}</Field.Legend>
						<div class="flex items-center gap-2">
							<span class="min-w-0 flex-1 text-muted-foreground" aria-live="polite"
								>{m.postmovo_webhooks_events_selected({
									count: chosen.length,
									total: events.length
								})}</span
							>
							<Button
								variant="ghost"
								disabled={!chosen.length}
								onclick={() => choose(events, false)}>{m.compose_clear()}</Button
							>
							<Button
								variant="outline"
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
												<span class="text-muted-foreground">{eventDescription(event)}</span>
											</span>
										</label>
									{/each}
								</div>
							</div>
						{/each}
					</Field.Set>
					<HeaderFields bind:headers {moved} />
					{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				</Drawer.Body>
				<Drawer.Footer>
					<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
						>{m.common_cancel()}</Button
					>
					<Button type="submit" disabled={busy || !complete}
						>{webhook ? m.common_save() : m.postmovo_webhooks_add()}</Button
					>
				</Drawer.Footer>
			</form>
		{/if}
	</Drawer.Content>
</Drawer.Root>
