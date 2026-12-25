<script lang="ts">
	// PostMovo fork: set the tags one post carries, from its card menu.
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { setTags } from './api.ts';
	import TagChecklist from './tag-checklist.svelte';
	import type { Tag } from './tags.ts';

	let {
		open = $bindable(false),
		workspaceId,
		publicationId,
		tags,
		tagIds
	}: {
		open?: boolean;
		workspaceId: string;
		publicationId: string;
		tags: readonly Tag[];
		tagIds: readonly string[];
	} = $props();

	let chosen = $state<string[]>([]);
	let busy = $state(false);
	let failure = $state('');
	let filledFor = '';
	$effect(() => {
		if (!open) {
			filledFor = '';
			return;
		}
		if (filledFor === publicationId) return;
		filledFor = publicationId;
		chosen = [...tagIds];
		failure = '';
	});

	async function save() {
		busy = true;
		failure = '';
		try {
			await setTags(workspaceId, 'post', publicationId, chosen);
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_tags_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open {busy}>
	<Dialog.Content class="sm:max-w-sm">
		<Dialog.Header>
			<Dialog.Title>{m.common_tags()}</Dialog.Title>
		</Dialog.Header>
		<TagChecklist {workspaceId} {tags} selected={chosen} onchange={(ids) => (chosen = ids)} />
		{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		<Dialog.Footer class="gap-2">
			<Button variant="outline" disabled={busy} onclick={() => (open = false)}
				>{m.common_cancel()}</Button
			>
			<Button disabled={busy} onclick={save}>{m.common_save()}</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
