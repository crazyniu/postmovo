<script lang="ts">
	// PostMovo fork: a post's id as a chip that copies it, for the API, MCP
	// and support.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { shortId } from './post-views.ts';

	let { id }: { id: string } = $props();

	async function copy() {
		try {
			await navigator.clipboard.writeText(id);
			showToast(m.postmovo_posts_id_copied(), 'success');
		} catch {
			showToast(m.postmovo_posts_id_copy_failed(), 'error');
		}
	}
</script>

<button
	type="button"
	class="relative inline-flex min-h-0! items-center gap-1 rounded-md border bg-background px-1.5 py-0.5 font-mono text-xs text-muted-foreground transition-colors after:absolute after:-inset-x-1 after:-inset-y-2.5 hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
	onclick={() => void copy()}
	aria-label={m.postmovo_posts_copy_id()}
	title={m.postmovo_posts_copy_id()}
	data-testid="post-id-chip"
>
	<ThemeIcon role="copy" class="size-3" />ID {shortId(id)}
</button>
