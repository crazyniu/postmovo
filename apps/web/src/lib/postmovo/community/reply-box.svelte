<script lang="ts">
	// Where a reply to a comment, or a new comment on the post, is written, with
	// the workspace's saved replies under it.
	import { Button } from '@openpost/ui/components/button';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { isSubmitShortcut } from '#lib/shortcuts.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { Replying } from './replying.svelte.ts';

	let {
		key,
		heading,
		placeholder = m.engagement_reply_placeholder(),
		sendLabel = m.engagement_send_reply(),
		replying,
		saved,
		onsend
	}: {
		/** What the text is kept under: a comment's ID, or a post's. */
		key: string;
		/** Whom it goes to. */
		heading: string;
		placeholder?: string;
		sendLabel?: string;
		replying: Replying;
		saved: readonly { id: string; title: string; body: string }[];
		onsend: () => void;
	} = $props();
</script>

<form
	class="grid gap-2"
	onsubmit={(event) => {
		event.preventDefault();
		onsend();
	}}
>
	<div class="flex items-center justify-between gap-2 text-muted-foreground">
		<span class="min-w-0 truncate">{heading}</span>
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label={m.common_cancel()}
			title={m.common_cancel()}
			onclick={replying.cancel}><ThemeIcon role="close" class="size-4" /></Button
		>
	</div>
	<Textarea
		bind:ref={replying.field}
		bind:value={() => replying.draftOf(key), (text) => replying.write(key, text)}
		rows={3}
		{placeholder}
		aria-label={heading}
		class="resize-none"
		onkeydown={(event) => {
			if (event.key === 'Escape') {
				event.preventDefault();
				replying.cancel();
			} else if (isSubmitShortcut(event)) {
				event.preventDefault();
				onsend();
			}
		}}
	/>
	<div class="flex items-start gap-2">
		<div class="flex min-w-0 flex-1 flex-wrap gap-2">
			{#each saved as reply (reply.id)}
				<Button
					variant="outline"
					class="max-w-48"
					aria-label={m.postmovo_replies_insert({ title: reply.title })}
					title={reply.body}
					onclick={() => replying.insert(key, reply.body)}
					><span class="truncate">{reply.title}</span></Button
				>
			{/each}
		</div>
		<Button type="submit" disabled={!replying.draftOf(key).trim() || replying.busy}>
			<ThemeIcon role="send" class="size-4" />{sendLabel}
		</Button>
	</div>
</form>
