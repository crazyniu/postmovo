<script lang="ts">
	// An id for the API and for support: short on the page, whole when copied.
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';

	let { id, label = m.postmovo_posts_copy_id() }: { id: string; label?: string } = $props();

	const short = $derived(id.length > 12 ? `${id.slice(0, 3)}…${id.slice(-5)}` : id);

	async function copy(event: MouseEvent) {
		event.stopPropagation();
		try {
			await writeClipboardText(id);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}
</script>

<button
	type="button"
	class="rounded-sm font-mono text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
	aria-label={`${label}: ${id}`}
	title={label}
	onclick={(event) => void copy(event)}>{short}</button
>
