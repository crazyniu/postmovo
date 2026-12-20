<script lang="ts">
	// PostMovo fork: the composer's text format menu. Networks show plain
	// text, so formats are Unicode characters; each item shows how it looks.
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { m } from '#lib/paraglide/messages.js';
	import { formatText, type TextFormat } from './unicode-format.ts';

	interface Props {
		disabled?: boolean;
		hasSelection: () => boolean;
		onFormat: (format: TextFormat) => void;
	}

	let { disabled = false, hasSelection, onFormat }: Props = $props();

	let selected = $state(false);
	const formats = $derived<{ format: TextFormat; label: string; sample: string }[]>([
		{ format: 'bold', label: m.common_bold(), sample: formatText('B', 'bold') },
		{ format: 'italic', label: m.common_italic(), sample: formatText('I', 'italic') },
		{
			format: 'underline',
			label: m.video_editor_text_underline(),
			sample: formatText('U', 'underline')
		},
		{
			format: 'strikethrough',
			label: m.image_editor_strikethrough(),
			sample: formatText('S', 'strikethrough')
		},
		{ format: 'bullets', label: m.postmovo_format_bullets(), sample: '•' },
		{ format: 'numbers', label: m.postmovo_format_numbers(), sample: '1.' }
	]);
</script>

<DropdownMenu.Root onOpenChange={(open) => open && (selected = hasSelection())}>
	<DropdownMenu.Trigger {disabled}>
		{#snippet child({ props })}
			<button
				{...props}
				type="button"
				class="flex size-11 items-center justify-center rounded-md font-serif text-sm font-semibold text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:pointer-events-none disabled:opacity-50 md:size-7"
				aria-label={m.postmovo_format_text()}
				title={m.postmovo_format_text()}
				data-testid="composer-format">Aa</button
			>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="start" class="w-56">
		{#if selected}
			{#each formats as item (item.format)}
				<DropdownMenu.Item onSelect={() => onFormat(item.format)}>
					<span class="w-5 text-center" aria-hidden="true">{item.sample}</span>
					{item.label}
				</DropdownMenu.Item>
			{/each}
		{:else}
			<p class="px-2 py-1.5 text-sm text-muted-foreground">{m.postmovo_format_select_first()}</p>
		{/if}
	</DropdownMenu.Content>
</DropdownMenu.Root>
