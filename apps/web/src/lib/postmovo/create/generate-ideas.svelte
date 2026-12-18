<script lang="ts">
	// PostMovo fork: Buffer's Generate ideas, on PostMovo's topic discovery.
	// Only the ideas the user keeps are saved, in Unassigned.
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Label } from '@openpost/ui/components/label';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		discoverPublicationOpportunities,
		type PublicationOpportunity
	} from '#lib/post-builder/client.ts';
	import { saveNote } from '#lib/scratchpad/client.ts';
	import { showToast } from '#lib/toast.ts';

	let {
		open = $bindable(false),
		workspaceId,
		platforms
	}: { open?: boolean; workspaceId: string; platforms: readonly string[] } = $props();

	let topic = $state('');
	let ideas = $state.raw<PublicationOpportunity[]>([]);
	let kept = $state<string[]>([]);
	let loading = $state(false);
	let saving = $state(false);
	let failure = $state('');
	let controller: AbortController | undefined;

	$effect(() => {
		if (open) return;
		controller?.abort();
		ideas = [];
		kept = [];
		failure = '';
	});

	async function generate() {
		controller?.abort();
		const current = new AbortController();
		controller = current;
		loading = true;
		failure = '';
		ideas = [];
		try {
			const result = await discoverPublicationOpportunities(
				{
					workspace_id: workspaceId,
					focus: Array.from(topic.trim()).slice(0, 1000).join('') || undefined,
					platforms: [...platforms],
					limit: 3
				},
				current.signal
			);
			if (current.signal.aborted) return;
			ideas = result.opportunities;
			kept = ideas.map((idea) => idea.id);
			if (!ideas.length) failure = m.ideate_no_ideas();
		} catch (cause) {
			if (!current.signal.aborted) failure = toUserMessage(cause, m.compose_ai_find_ideas_failed());
		} finally {
			if (controller === current) loading = false;
		}
	}

	async function add() {
		saving = true;
		failure = '';
		try {
			for (const idea of ideas.filter((option) => kept.includes(option.id))) {
				await saveNote({ workspace_id: workspaceId, text: idea.title, draft_text: idea.hook });
			}
			showToast(m.postmovo_ideas_added(), 'success');
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.scratchpad_failed());
		} finally {
			saving = false;
		}
	}

	function toggle(id: string, on: boolean) {
		kept = on ? [...kept, id] : kept.filter((value) => value !== id);
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="flex max-h-[calc(100dvh-2rem)] flex-col overflow-hidden sm:max-w-xl">
		<Dialog.Header>
			<Dialog.Title>{m.meme_generator_generate()}</Dialog.Title>
		</Dialog.Header>
		<div class="grid min-h-0 gap-4 overflow-y-auto px-1 pb-1">
			<div class="grid gap-1.5">
				<Label for="idea-topic">{m.ideate_idea_label()}</Label>
				<Textarea id="idea-topic" bind:value={topic} rows={3} maxlength={1000} />
			</div>
			{#if ideas.length}
				<fieldset class="grid gap-2">
					<legend class="mb-2 text-sm font-medium">{m.common_ideas()}</legend>
					{#each ideas as idea (idea.id)}
						<label
							class="flex cursor-pointer items-start gap-3 rounded-lg border p-3 hover:bg-muted/40"
						>
							<Checkbox
								checked={kept.includes(idea.id)}
								onCheckedChange={(on) => toggle(idea.id, on === true)}
								class="mt-0.5"
							/>
							<span class="grid min-w-0 gap-1">
								<strong class="text-sm font-medium">{idea.title}</strong>
								{#if idea.hook}<span class="text-sm text-muted-foreground">{idea.hook}</span>{/if}
							</span>
						</label>
					{/each}
				</fieldset>
			{/if}
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		</div>
		<Dialog.Footer class="gap-2">
			{#if ideas.length}
				<Button variant="ghost" disabled={loading || saving} onclick={generate}>
					<ThemeIcon role="refresh" class="size-4" />{m.common_retry()}
				</Button>
				<Button variant="focal" disabled={saving || kept.length === 0} onclick={add}
					>{m.postmovo_ideas_add({ count: kept.length })}</Button
				>
			{:else}
				<Button variant="focal" disabled={loading} onclick={generate}>
					<ThemeIcon role={loading ? 'refresh' : 'sparkles'} class="size-4" />{loading
						? m.meme_generator_generating()
						: m.common_generate()}
				</Button>
			{/if}
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
