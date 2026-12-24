<script lang="ts">
	// PostMovo fork: the answer an app wrote for a YouTube comment. It goes out
	// once a person sends it, as it stands or changed.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import CommentWords from './comment-words.svelte';
	import type { EngagementItem } from './community.ts';

	let {
		item,
		busy,
		onsend,
		onedit,
		ondiscard
	}: {
		item: EngagementItem;
		busy: boolean;
		onsend: () => void;
		onedit: () => void;
		ondiscard: () => void;
	} = $props();
</script>

<div
	class="mt-3 rounded-lg border border-primary/40 bg-primary/5 p-3 text-sm"
	data-testid="prepared-reply"
>
	<p class="mb-1 text-xs text-muted-foreground">
		{item.prepared_reply_by
			? m.postmovo_prepared_reply_by({ app: item.prepared_reply_by })
			: m.postmovo_prepared_reply()}
	</p>
	<CommentWords text={item.prepared_reply ?? ''} platform={item.platform} />
	<div class="mt-3 flex flex-wrap gap-2">
		<Button variant="focal" size="sm" disabled={busy} onclick={onsend}>
			<ThemeIcon role="send" class="size-4" />{m.engagement_send_reply()}
		</Button>
		<Button variant="outline" size="sm" disabled={busy} onclick={onedit}>{m.common_edit()}</Button>
		<Button variant="ghost" size="sm" disabled={busy} onclick={ondiscard}
			>{m.settings_backup_discard()}</Button
		>
	</div>
</div>
