<script lang="ts">
	// The buttons at the foot of a post's details; everything else is in the "…".
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import ObjectActionsMenu from '#lib/components/object-actions-menu.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import type { PostCommands } from './post-commands.svelte.ts';
	import { postName, shortName } from './post-title.ts';
	import type { Publication } from './queue.ts';

	let {
		publication,
		commands,
		canEdit
	}: { publication: Publication; commands: PostCommands; canEdit: boolean } = $props();

	const planned = $derived(canEdit && publication.status === 'scheduled');
	const draft = $derived(canEdit && publication.status === 'draft');
	const settled = $derived(canEdit && !planned && !draft);
	const accounts = $derived((publication.renditions ?? []).length);
	// Shown as buttons here or beside their network, so the menu leaves them out.
	const shown = $derived([
		'open',
		'details',
		'reconnect',
		'retry',
		'edit-retry',
		'approve-video',
		...(planned ? ['share-now'] : []),
		...(draft ? ['queue', 'plan'] : []),
		...(settled ? ['duplicate'] : [])
	]);
	const entries = $derived(commands.menu(publication).filter((entry) => !shown.includes(entry.id)));
</script>

<ObjectActionsMenu
	label={m.publication_menu_actions_for({
		title: shortName(postName(publication) || m.common_untitled_post())
	})}
	{entries}
	class="me-auto"
/>
{#if settled}
	{#if publication.status === 'failed' && !publication.failure_dismissed_at}
		<Button variant="ghost" onclick={() => void commands.dismissFailure(publication)}
			>{m.common_dismiss()}</Button
		>
	{/if}
	<Button
		variant="outline"
		disabled={commands.busy !== ''}
		onclick={() => void commands.duplicate(publication)}
		><ThemeIcon role="copy" class="size-4" />{m.common_duplicate()}</Button
	>
{:else if planned}
	<Button
		variant="outline"
		disabled={commands.busy !== ''}
		onclick={() => void commands.shareNow(publication)}
		><ThemeIcon role="send" class="size-4" />{accounts > 1
			? m.postmovo_publish_share_all_now({ count: accounts })
			: m.postmovo_publish_share_now()}</Button
	>
{:else if draft}
	<Button variant="outline" onclick={() => commands.plan(publication)}
		>{m.calendar_plan_draft_action()}</Button
	>
	{#if accounts > 0}
		<Button
			variant="outline"
			disabled={commands.busy !== ''}
			onclick={() => void commands.queue(publication)}>{m.postmovo_publish_add_to_queue()}</Button
		>
	{/if}
{/if}
{#if commands.editable(publication)}
	<Button onclick={() => void commands.edit(publication)}
		><ThemeIcon role="edit" class="size-4" />{m.common_edit()}</Button
	>
{/if}
