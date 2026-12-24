<script lang="ts">
	// Where a reply is written, with the workspace's saved replies under it.
	import { Button } from '@openpost/ui/components/button';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { isSubmitShortcut } from '#lib/shortcuts.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { EngagementItem } from './community.ts';
	import type { Replying } from './replying.svelte.ts';

	let {
		item,
		replying,
		saved
	}: {
		item: EngagementItem;
		replying: Replying;
		saved: readonly { id: string; title: string; body: string }[];
	} = $props();
</script>

<form
	class="grid gap-2"
	onsubmit={(event) => {
		event.preventDefault();
		void replying.send(item);
	}}
>
	<Textarea
		bind:ref={replying.field}
		bind:value={replying.draft}
		rows={3}
		placeholder={m.engagement_reply_placeholder()}
		aria-label={m.engagement_reply()}
		class="resize-none"
		oninput={() => replying.keep(item)}
		onkeydown={(event) => {
			if (!isSubmitShortcut(event)) return;
			event.preventDefault();
			void replying.send(item);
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
					onclick={() => replying.insert(item, reply.body)}
					><span class="truncate">{reply.title}</span></Button
				>
			{/each}
		</div>
		<Button type="submit" variant="focal" disabled={!replying.draft.trim() || replying.busy}>
			<ThemeIcon role="send" class="size-4" />{m.engagement_send_reply()}
		</Button>
	</div>
</form>
