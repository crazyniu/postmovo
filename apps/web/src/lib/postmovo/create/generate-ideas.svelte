<script lang="ts">
	// Finds ideas about a topic with AI. Only the ones that are kept are saved,
	// in Unassigned.
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Textarea } from '@openpost/ui/components/textarea';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		discoverPublicationOpportunities,
		type PublicationOpportunity
	} from '#lib/post-builder/client.ts';
	import { whileSamePerson } from '#lib/query/authorization-boundary.ts';
	import { saveNote } from '#lib/scratchpad/client.ts';
	import { showToast } from '#lib/toast.ts';
	import FormSection from '../kit/form-section.svelte';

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
			for (const idea of whileSamePerson(ideas.filter((option) => kept.includes(option.id)))) {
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

<Drawer.Root bind:open>
	<Drawer.Content>
		<Drawer.Header title={m.meme_generator_generate()} />
		<Drawer.Body>
			<FormField id="idea-topic" label={m.ideate_idea_label()}>
				{#snippet children({ id })}
					<Textarea {id} bind:value={topic} rows={3} maxlength={1000} />
				{/snippet}
			</FormField>
			{#if ideas.length}
				<FormSection label={m.common_ideas()}>
					<ul data-slot="choice-list">
						{#each ideas as idea (idea.id)}
							<li>
								<label data-slot="choice">
									<Checkbox
										checked={kept.includes(idea.id)}
										onCheckedChange={(on) => toggle(idea.id, on === true)}
									/>
									<span class="grid min-w-0 gap-1">
										<span class="font-medium">{idea.title}</span>
										{#if idea.hook}<span class="text-muted-foreground">{idea.hook}</span>{/if}
									</span>
								</label>
							</li>
						{/each}
					</ul>
				</FormSection>
			{/if}
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		</Drawer.Body>
		<Drawer.Footer>
			{#if ideas.length}
				<Button variant="outline" disabled={loading || saving} onclick={generate}
					>{m.common_retry()}</Button
				>
				<Button disabled={saving || kept.length === 0} onclick={add}
					>{m.postmovo_ideas_add({ count: kept.length })}</Button
				>
			{:else}
				<Button disabled={loading} onclick={generate}>
					<ThemeIcon role={loading ? 'refresh' : 'sparkles'} class="size-4" />{loading
						? m.meme_generator_generating()
						: m.common_generate()}
				</Button>
			{/if}
		</Drawer.Footer>
	</Drawer.Content>
</Drawer.Root>
