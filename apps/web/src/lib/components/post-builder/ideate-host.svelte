<script lang="ts">
	import { onDestroy, untrack } from 'svelte';
	import { ideate } from '#lib/post-builder/ideate.svelte.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { z } from 'zod';
	import { m } from '#lib/paraglide/messages.js';
	import type IdeateDialog from './ideate-dialog.svelte';
	let component = $state<typeof IdeateDialog>();
	let loading = false;
	let loadError = $state(false);
	let owner = '';
	const entrySchema = z.object({
		contextKey: z.string(),
		buildId: z.string().optional(),
		open: z.boolean(),
		scratchpad: z
			.object({ item_id: z.string(), expected_revision: z.number().int().positive() })
			.optional()
	});
	// One builder instance owns generation, so closing the dialog or leaving the
	// page never stops a running build.
	const identity = $derived(`${$auth.user?.id ?? ''}:${workspaceCtx.currentWorkspace?.id ?? ''}`);
	$effect(() => {
		const next = identity;
		const canEdit = workspaceCtx.currentWorkspace?.can_edit;
		untrack(() => {
			if ((owner && owner !== next) || !canEdit) ideate.reset();
			if (owner !== next && canEdit && workspaceCtx.currentWorkspace?.id) {
				try {
					const parsed = entrySchema.safeParse(
						JSON.parse(sessionStorage.getItem(`openpost:ideate:last:${next}`) ?? '{}')
					);
					if (parsed.success && !ideate.entry) {
						ideate.show({
							workspaceId: workspaceCtx.currentWorkspace.id,
							contextKey: parsed.data.contextKey,
							buildId: parsed.data.buildId,
							scratchpad: parsed.data.scratchpad
						});
						ideate.open = parsed.data.open;
						load();
					}
				} catch {
					/* Device recovery is optional. */
				}
			}
			owner = next;
		});
	});
	$effect(() => {
		const entry = ideate.entry,
			open = ideate.open,
			key = identity;
		if (!entry || entry.workspaceId !== workspaceCtx.currentWorkspace?.id) return;
		try {
			sessionStorage.setItem(
				`openpost:ideate:last:${key}`,
				JSON.stringify({
					contextKey: entry.contextKey,
					buildId: entry.buildId,
					scratchpad: entry.scratchpad,
					open
				})
			);
		} catch {
			/* Server builds retain their own durable state. */
		}
	});
	function load() {
		loading = true;
		loadError = false;
		void import('./ideate-dialog.svelte')
			.then((module) => {
				component = module.default;
			})
			.catch(() => {
				loadError = true;
			})
			.finally(() => {
				loading = false;
			});
	}
	$effect(() => {
		if (!ideate.open || component || loading || loadError) return;
		load();
	});
	onDestroy(() => ideate.reset());
</script>

{#if loadError && ideate.open}
	<InlineNotice tone="error" message={m.compose_ai_build_failed()}
		>{#snippet actions()}<Button variant="ghost" onclick={load}>{m.common_retry()}</Button
			>{/snippet}</InlineNotice
	>
{/if}
{#if component && workspaceCtx.currentWorkspace?.can_edit}
	{@const Component = component}
	{#key identity}<Component />{/key}
{/if}
{#if !ideate.open && ideate.status !== 'idle'}
	<div class="fixed end-4 bottom-[calc(var(--mobile-bottom-nav-clearance,0px)+1rem)] z-30">
		<Button variant="secondary" onclick={() => ideate.show()}
			>{m.common_ideas()} · {ideate.status === 'working'
				? m.ideate_generating()
				: m.ideate_resume()}</Button
		>
	</div>
{/if}
