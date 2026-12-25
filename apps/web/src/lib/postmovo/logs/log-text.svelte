<script lang="ts">
	// A body that was sent or received. JSON is laid out to be read; the button
	// copies it as it was.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from '../kit/copy.ts';

	let { label, text }: { label: string; text: string } = $props();

	const readable = $derived.by(() => {
		try {
			return JSON.stringify(JSON.parse(text), null, 2);
		} catch {
			return text;
		}
	});
</script>

<section class="grid gap-1.5" aria-label={label}>
	<div class="flex items-center justify-between gap-2">
		<h3 class="font-medium">{label}</h3>
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label={`${m.common_copy()}: ${label}`}
			title={m.common_copy()}
			onclick={() => void copyText(text)}
		>
			<ThemeIcon role="copy" class="size-3.5" />
		</Button>
	</div>
	<!-- Scrolls by itself, so the keyboard has to reach it. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre
		dir="ltr"
		tabindex="0"
		class="max-h-80 overflow-auto rounded-lg bg-muted p-3 font-mono text-xs break-all whitespace-pre-wrap">{readable}</pre>
</section>
