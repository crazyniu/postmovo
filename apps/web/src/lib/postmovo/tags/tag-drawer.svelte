<script lang="ts">
	// Makes a tag or changes one: its name and its colour.
	import { untrack } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import * as RadioGroup from '@openpost/ui/components/radio-group';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { createTag, updateTag } from './api.ts';
	import { nextTagColor, tagColorLabel, tagColors, type Tag, type TagColor } from './tags.ts';

	let {
		open = $bindable(false),
		workspaceId,
		tags,
		tag
	}: {
		open?: boolean;
		workspaceId: string;
		/** All tags: a new one takes a colour they don't use yet. */
		tags: readonly Tag[];
		/** The tag to change; a new one without it. */
		tag?: Tag;
	} = $props();

	const uid = $props.id();
	let name = $state('');
	let color = $state<TagColor>('blue');
	let busy = $state(false);
	let failure = $state('');

	$effect(() => {
		if (!open) return;
		untrack(() => {
			name = tag?.name ?? '';
			color = tag?.color ?? nextTagColor(tags);
			failure = '';
		});
	});

	function pick(value: string) {
		const picked = tagColors.find((option) => option.id === value);
		if (picked) color = picked.id;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy || !name.trim()) return;
		busy = true;
		failure = '';
		try {
			if (tag) await updateTag(workspaceId, tag.id, name.trim(), color);
			else await createTag(workspaceId, name.trim(), color);
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_tags_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Drawer.Root bind:open {busy}>
	<Drawer.Content data-testid="tag-drawer">
		<Drawer.Header title={tag ? m.postmovo_tags_edit() : m.media_new_tag()} />
		<form class="contents" novalidate onsubmit={save}>
			<Drawer.Body>
				<FormField id={`${uid}-name`} label={m.media_sort_name()}>
					{#snippet children({ id })}<Input {id} bind:value={name} maxlength={50} />{/snippet}
				</FormField>
				<div class="grid gap-2">
					<span id={`${uid}-color`} class="font-medium">{m.image_editor_color()}</span>
					<RadioGroup.Root
						value={color}
						onValueChange={pick}
						aria-labelledby={`${uid}-color`}
						class="flex flex-wrap gap-2"
					>
						{#each tagColors as option (option.id)}
							<!-- The swatch is the radio: its own colour fills it and a ring marks the choice. -->
							<RadioGroup.Item
								value={option.id}
								aria-label={tagColorLabel(option.id)}
								style="background: {option.hex}"
								class="m-1 size-6 border-0 shadow-none after:-inset-1 focus-visible:ring-offset-2 focus-visible:ring-offset-background data-[state=checked]:ring-2 data-[state=checked]:ring-ring data-[state=checked]:ring-offset-2 data-[state=checked]:ring-offset-background [&>[data-slot=radio-group-indicator]]:hidden"
							/>
						{/each}
					</RadioGroup.Root>
				</div>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
			</Drawer.Body>
			<Drawer.Footer>
				<Button type="button" variant="outline" disabled={busy} onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" disabled={busy || !name.trim()}
					>{tag ? m.common_save() : m.media_create_tag()}</Button
				>
			</Drawer.Footer>
		</form>
	</Drawer.Content>
</Drawer.Root>
