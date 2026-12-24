<script lang="ts">
	// The answer an app wrote for a YouTube comment. It goes out once a person
	// sends it, as it stands or changed.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import CommentWords from './comment-words.svelte';
	import { preparedReply, type EngagementItem } from './community.ts';
	import type { Replying } from './replying.svelte.ts';

	let { item, replying }: { item: EngagementItem; replying: Replying } = $props();
	const text = $derived(preparedReply(item));
</script>

<div data-slot="panel" data-testid="prepared-reply">
	<p data-slot="panel-title" class="normal-case">
		{item.prepared_reply_by
			? m.postmovo_prepared_reply_by({ app: item.prepared_reply_by })
			: m.postmovo_prepared_reply()}
	</p>
	<div data-slot="panel-body" class="grid gap-3">
		<CommentWords {text} platform={item.platform} />
		<div class="flex flex-wrap gap-2">
			<Button
				variant="focal"
				disabled={replying.busy}
				onclick={() => void replying.send(item, text)}
			>
				<ThemeIcon role="send" class="size-4" />{m.engagement_send_reply()}
			</Button>
			<Button variant="outline" disabled={replying.busy} onclick={() => void replying.start(item)}
				>{m.common_edit()}</Button
			>
			<Button variant="ghost" disabled={replying.busy} onclick={() => void replying.discard(item)}
				>{m.settings_backup_discard()}</Button
			>
		</div>
	</div>
</div>
