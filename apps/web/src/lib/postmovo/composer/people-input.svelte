<script lang="ts">
	// Instagram accounts by username, one after the other.
	import TagInput from '#lib/components/tag-input.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { instagramUsername } from './instagram-people.ts';

	let {
		id,
		label,
		names,
		maximum,
		onChange
	}: {
		id: string;
		/** For screen readers, where no visible label belongs to the field. */
		label?: string;
		names: readonly string[];
		maximum: number;
		onChange: (names: string[]) => void;
	} = $props();
</script>

<TagInput
	{id}
	{label}
	value={names.join(', ')}
	placeholder={m.postmovo_people_placeholder()}
	mark="@"
	{maximum}
	read={instagramUsername}
	invalid={m.postmovo_people_invalid()}
	onChange={(value) => onChange(value ? value.split(', ') : [])}
/>
