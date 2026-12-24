<script lang="ts" generics="T extends string">
	// Lines to copy, under the choice of what they are for.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import Segmented, { type SegmentedOption } from '../segmented.svelte';
	import { copyText } from './copy.ts';

	let {
		value = $bindable(),
		options,
		label,
		lines,
		testId
	}: {
		value: T;
		options: readonly SegmentedOption<T>[];
		/** What the choice is about, read out. */
		label: string;
		/** What stands in the box for the choice made. */
		lines: string;
		testId?: string;
	} = $props();
</script>

<div data-slot="code-box">
	<div data-slot="code-box-head">
		<Segmented
			{value}
			{options}
			{label}
			onchange={(next) => (value = next)}
			optionTestid={testId}
		/>
		<Button
			variant="ghost"
			size="icon-sm"
			aria-label={m.common_copy()}
			title={m.common_copy()}
			onclick={() => void copyText(lines)}
		>
			<ThemeIcon role="copy" class="size-4" />
		</Button>
	</div>
	<pre class="font-mono" dir="ltr" data-testid={testId ? `${testId}-lines` : undefined}><code
			>{lines}</code
		></pre>
</div>
