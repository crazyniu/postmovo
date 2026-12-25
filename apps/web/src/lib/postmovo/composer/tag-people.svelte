<script lang="ts">
	// People tagged on the files of an Instagram post. With several files each one
	// has its own names.
	import * as ToggleGroup from '@openpost/ui/components/toggle-group';
	import { m } from '#lib/paraglide/messages.js';
	import SwitchRow from '../kit/switch-row.svelte';
	import { taggedNames, withTaggedNames } from './instagram-people.ts';
	import MediaStill from './media-still.svelte';
	import PeopleInput from './people-input.svelte';

	interface TaggedFile {
		id: string;
		mimeType: string;
		/** The tags as the post stores them. */
		tags: string;
	}

	let {
		files,
		maximum,
		onChange
	}: {
		files: readonly TaggedFile[];
		maximum: number;
		onChange: (fileId: string, tags: string) => void;
	} = $props();

	const uid = $props.id();
	let opened = $state(false);
	const on = $derived(opened || files.some(({ tags }) => tags));
	let chosenId = $state('');
	const chosen = $derived(files.find(({ id }) => id === chosenId) ?? files[0]);

	// Switched off and on again, the names are back.
	let setAside: { id: string; tags: string }[] = [];
	function toggle(next: boolean) {
		opened = next;
		if (next) {
			for (const { id, tags } of setAside)
				if (files.some((file) => file.id === id)) onChange(id, tags);
			setAside = [];
			return;
		}
		setAside = files.filter(({ tags }) => tags).map(({ id, tags }) => ({ id, tags }));
		for (const { id } of setAside) onChange(id, '');
	}
</script>

<SwitchRow
	label={m.postmovo_tag_people()}
	icon="user"
	checked={on}
	onchange={toggle}
	testId="composer-tag-people"
>
	<div class="grid gap-2">
		{#if files.length > 1}
			<ToggleGroup.Root
				type="single"
				variant="outline"
				spacing={1}
				value={chosen?.id}
				onValueChange={(id: string) => {
					if (id) chosenId = id;
				}}
				aria-label={m.postmovo_tag_people_file()}
				class="flex-wrap"
			>
				{#each files as file, index (file.id)}
					{@const count = taggedNames(file.tags).length}
					<ToggleGroup.Item
						value={file.id}
						class="h-auto gap-1.5 p-1 pe-2"
						aria-label={m.postmovo_tag_people_number({ number: index + 1 })}
					>
						<span class="size-9 overflow-hidden rounded">
							<MediaStill
								mediaId={file.id}
								video={file.mimeType.startsWith('video/')}
								class="size-full object-cover"
							/>
						</span>
						{index + 1}
						{#if count}<span class="text-xs text-muted-foreground">@{count}</span>{/if}
					</ToggleGroup.Item>
				{/each}
			</ToggleGroup.Root>
		{/if}
		{#if chosen}
			{#key chosen.id}
				<PeopleInput
					id="{uid}-names"
					label={m.postmovo_tag_people()}
					names={taggedNames(chosen.tags)}
					{maximum}
					onChange={(names) => onChange(chosen.id, withTaggedNames(chosen.tags, names))}
				/>
			{/key}
		{/if}
	</div>
</SwitchRow>
