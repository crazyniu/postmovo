<script lang="ts">
	// A value people paste elsewhere: an address, a key, a command.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from './copy.ts';

	let { value, label, testId }: { value: string; label: string; testId?: string } = $props();
</script>

<div data-slot="copy-line">
	<code class="font-mono" aria-label={label} data-testid={testId}>{value}</code>
	<Button
		type="button"
		variant="ghost"
		size="icon-sm"
		aria-label={`${m.common_copy()}: ${label}`}
		title={m.common_copy()}
		onclick={() => void copyText(value)}
	>
		<ThemeIcon role="copy" class="size-4" />
	</Button>
</div>
