<script lang="ts">
	// PostMovo fork: adds or changes one of the workspace's own templates.
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import { Textarea } from '@openpost/ui/components/textarea';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { saveTemplate, type PostTemplate } from './api.ts';

	let {
		open = $bindable(false),
		workspaceId,
		template
	}: { open?: boolean; workspaceId: string; template?: PostTemplate } = $props();

	let title = $state('');
	let body = $state('');
	let busy = $state(false);
	let failure = $state('');

	// Each opening starts from the template it edits, or blank.
	$effect(() => {
		if (!open) return;
		title = template?.title ?? '';
		body = template?.body ?? '';
		failure = '';
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !title.trim() || !body.trim()) return;
		busy = true;
		failure = '';
		try {
			await saveTemplate(workspaceId, template?.id ?? '', title.trim(), body.trim());
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_tpl_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{template ? m.templates_edit() : m.postmovo_tpl_new()}</Dialog.Title>
		</Dialog.Header>
		<form class="grid gap-4" onsubmit={save}>
			<div class="grid gap-1.5">
				<Label for="template-title">{m.workflows_sample_title()}</Label>
				<Input id="template-title" bind:value={title} maxlength={100} required />
			</div>
			<div class="grid gap-1.5">
				<Label for="template-body">{m.common_post_text()}</Label>
				<Textarea
					id="template-body"
					bind:value={body}
					rows={6}
					maxlength={5000}
					placeholder={m.postmovo_tpl_announce_text()}
					required
				/>
			</div>
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			<Dialog.Footer class="gap-2">
				<Button type="button" variant="outline" onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={busy || !title.trim() || !body.trim()}
					>{m.common_save()}</Button
				>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
