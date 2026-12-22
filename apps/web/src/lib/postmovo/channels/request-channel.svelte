<script lang="ts">
	// "Don't see your network?" line under the connect list. A request goes to
	// the operators through the app's feedback delivery, so the line shows only
	// when that delivery is configured.
	import { createQuery } from '@tanstack/svelte-query';
	import { feedbackConfigQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { client } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { feedbackQueryAPI } from '#lib/query/feedback.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';

	const config = createQuery(() => feedbackConfigQueryOptions(feedbackQueryAPI));

	let open = $state(false);
	let network = $state('');
	let plans = $state('');
	let busy = $state(false);
	let failure = $state('');

	function start() {
		network = '';
		plans = '';
		failure = '';
		open = true;
	}

	async function send(event: SubmitEvent) {
		event.preventDefault();
		const name = network.trim();
		if (!name || busy) return;
		busy = true;
		failure = '';
		const workspace = workspaceCtx.currentWorkspace;
		const lines = [`Channel request: ${name}`];
		if (plans.trim()) lines.push(`Would post: ${plans.trim()}`);
		if (workspace) lines.push(`Workspace: ${workspace.name} (${workspace.id})`);
		const result = await client.POST('/feedback', {
			body: { category: 'idea', message: lines.join('\n') }
		});
		busy = false;
		if (result.error) {
			failure = toUserMessage(apiProblem(result), m.postmovo_request_channel_failed());
			return;
		}
		open = false;
		showToast(m.postmovo_request_channel_sent(), 'success');
	}
</script>

{#if config.data?.enabled}
	<p
		class="flex flex-wrap items-center gap-x-2 border-t pt-3 text-sm"
		data-testid="request-channel-line"
	>
		<span class="text-muted-foreground">{m.postmovo_request_channel_missing()}</span>
		<button
			type="button"
			class="rounded-sm font-semibold text-primary hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
			onclick={start}>{m.postmovo_request_channel()}</button
		>
	</p>
{/if}

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-md" data-testid="request-channel-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_request_channel()}</Dialog.Title>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={send}>
			<div class="grid gap-1.5">
				<Label for="request-channel-network">{m.engagement_filter_platform()}</Label>
				<Input id="request-channel-network" bind:value={network} maxlength={80} required />
			</div>
			<div class="grid gap-1.5">
				<Label for="request-channel-plans">{m.postmovo_request_channel_plans()}</Label>
				<Textarea id="request-channel-plans" bind:value={plans} rows={3} maxlength={1000} />
			</div>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !network.trim()}
					>{m.postmovo_request_channel_send()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
