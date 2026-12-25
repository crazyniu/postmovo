<script lang="ts">
	// A post's id as a chip that copies it, for the API, AI apps and support.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { isolated } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';

	let { id }: { id: string } = $props();

	const short = $derived(isolated(`ID ${id.length > 8 ? `${id.slice(0, 7)}…` : id}`));

	async function copy() {
		try {
			await navigator.clipboard.writeText(id);
			showToast(m.postmovo_posts_id_copied(), 'success');
		} catch {
			showToast(m.postmovo_posts_id_copy_failed(), 'error');
		}
	}
</script>

<Button
	variant="outline"
	size="xs"
	class="text-muted-foreground"
	onclick={() => void copy()}
	aria-label={m.postmovo_posts_copy_id()}
	title={m.postmovo_posts_copy_id()}
	data-testid="post-id-chip"
>
	<ThemeIcon role="copy" class="size-3" />{short}
</Button>
