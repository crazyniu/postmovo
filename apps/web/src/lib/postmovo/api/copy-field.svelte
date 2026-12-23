<script lang="ts">
	// PostMovo fork: a value to copy — a key, a client ID, a command — in
	// monospace beside its Copy button.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';

	interface Props {
		value: string;
		label: string;
		testid?: string;
	}
	let { value, label, testid }: Props = $props();

	async function copy() {
		try {
			await writeClipboardText(value);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}
</script>

<div class="flex items-stretch gap-2">
	<code
		class="min-w-0 flex-1 rounded-md border bg-muted/40 px-3 py-2 font-mono text-xs leading-5 break-all select-all"
		aria-label={label}
		data-testid={testid}>{value}</code
	>
	<Button
		type="button"
		variant="outline"
		size="sm"
		class="h-auto min-h-9 shrink-0 [@media(pointer:coarse)]:min-h-11"
		onclick={copy}
	>
		<ThemeIcon role="copy" class="size-4" aria-hidden="true" />
		{m.common_copy()}
	</Button>
</div>
