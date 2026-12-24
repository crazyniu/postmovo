<script lang="ts">
	// PostMovo fork: the language of a post or its captions, picked by name.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestinationOptionCombobox from '#lib/components/destination-option-combobox.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { postLanguages } from './post-languages.ts';

	interface Props {
		id: string;
		label: string;
		platform: string;
		/** A language code, or several with commas between them. */
		value: string;
		/** How many languages the network takes. */
		limit?: number;
		required?: boolean;
		disabled?: boolean;
		onChange: (value: string) => void;
	}

	let {
		id,
		label,
		platform,
		value,
		limit = 1,
		required = false,
		disabled = false,
		onChange
	}: Props = $props();

	const NONE = '__none__';
	const chosen = $derived(
		value
			.split(/[,\n]/u)
			.map((code) => code.trim())
			.filter(Boolean)
	);
	const languages = $derived(postLanguages(platform, getLocaleTag(), chosen));
	const nameOf = (code: string) =>
		languages.find((language) => language.value === code)?.label ?? code;

	function pick(code: string) {
		if (limit === 1) onChange(code === NONE ? '' : code);
		else if (!chosen.includes(code)) onChange([...chosen, code].join(', '));
	}
</script>

{#if limit > 1 && chosen.length > 0}
	<div class="mb-2 flex flex-wrap gap-2">
		{#each chosen as code (code)}
			<Button
				type="button"
				variant="outline"
				size="sm"
				aria-label={m.compose_remove_tag({ tag: nameOf(code) })}
				onclick={() => onChange(chosen.filter((item) => item !== code).join(', '))}
			>
				{nameOf(code)}
				<ThemeIcon role="remove" class="ms-1 size-3" />
			</Button>
		{/each}
	</div>
{/if}
<DestinationOptionCombobox
	{id}
	value={limit === 1 ? chosen[0] || (required ? '' : NONE) : ''}
	{label}
	placeholder={m.compose_choose_setting({ setting: label })}
	searchPlaceholder={m.compose_search_options()}
	emptyLabel=""
	loadingLabel={m.compose_loading_provider_options()}
	disabled={disabled || (limit > 1 && chosen.length >= limit)}
	options={limit === 1 && !required
		? [{ value: NONE, label: m.common_none() }, ...languages]
		: languages}
	onValueChange={pick}
	class="w-full"
/>
