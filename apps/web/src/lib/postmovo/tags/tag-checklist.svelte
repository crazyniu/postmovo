<script lang="ts">
	// PostMovo fork: find, tick or create tags. The picker and the post Tags
	// dialog share it.
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { createTag } from './api.ts';
	import { nextTagColor, tagHex, type Tag } from './tags.ts';

	let {
		workspaceId,
		tags,
		selected,
		onchange
	}: {
		workspaceId: string;
		tags: readonly Tag[];
		selected: readonly string[];
		onchange: (ids: string[]) => void;
	} = $props();

	let search = $state('');
	let busy = $state(false);
	let failure = $state('');

	const term = $derived(search.trim().replace(/\s+/g, ' '));
	const shown = $derived(
		term ? tags.filter((tag) => tag.name.toLowerCase().includes(term.toLowerCase())) : tags
	);
	const exact = $derived(tags.some((tag) => tag.name.toLowerCase() === term.toLowerCase()));

	function toggle(id: string, on: boolean) {
		onchange(on ? [...selected, id] : selected.filter((value) => value !== id));
	}

	async function create() {
		if (!term || exact || busy) return;
		busy = true;
		failure = '';
		try {
			const tag = await createTag(workspaceId, term, nextTagColor(tags));
			if (tag) onchange([...selected, tag.id]);
			search = '';
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_tags_save_failed());
		} finally {
			busy = false;
		}
	}
</script>

<div class="grid gap-2">
	<Input
		bind:value={search}
		maxlength={50}
		aria-label={m.media_tag_search_or_create()}
		placeholder={m.media_tag_search_or_create()}
		class="h-8"
		onkeydown={(event) => {
			if (event.key === 'Enter') {
				event.preventDefault();
				void create();
			}
		}}
	/>
	<div class="grid max-h-56 gap-0.5 overflow-y-auto">
		{#each shown as tag (tag.id)}
			<label
				class="flex min-h-8 cursor-pointer items-center gap-2 rounded-md px-2 text-sm hover:bg-muted [@media(pointer:coarse)]:min-h-11"
			>
				<Checkbox
					checked={selected.includes(tag.id)}
					onCheckedChange={(on) => toggle(tag.id, on === true)}
				/>
				<i class="size-2 shrink-0 rounded-full" style:background={tagHex(tag.color)}></i>
				<span class="truncate">{tag.name}</span>
			</label>
		{/each}
	</div>
	{#if term && !exact}
		<Button variant="ghost" size="sm" class="w-full justify-start" disabled={busy} onclick={create}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_tags_create_named({ name: term })}
		</Button>
	{:else if !tags.length}
		<p class="px-2 py-1 text-sm text-muted-foreground">{m.postmovo_tags_type_to_create()}</p>
	{/if}
	{#if failure}<p class="px-2 text-sm text-destructive">{failure}</p>{/if}
</div>
