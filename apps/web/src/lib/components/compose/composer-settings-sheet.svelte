<script lang="ts">
	import { tick } from 'svelte';
	import type { components } from '#lib/api/types.js';
	import { Button } from '@openpost/ui/components/button';
	import * as Sheet from '@openpost/ui/components/sheet';
	import { m } from '#lib/paraglide/messages.js';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	// PostMovo fork: repost rules show only to people who can see Automations.
	import ComposerRepostControl from '#lib/postmovo/composer/repost-control.svelte';

	interface Props {
		open: boolean;
		workspaceId: string;
		sourcePlatforms: string[];
		repostOverride: components['schemas']['Override'];
		/** Disables repost edits while the composer saves or submits. */
		busy: boolean;
		onRepostChange: () => void;
		onOpenVersionHistory?: () => void;
		onCopyAsDraft?: () => void | Promise<void>;
		copyingDraft?: boolean;
	}

	// Per-post settings: version history, copying, and repost behavior.
	let {
		open = $bindable(),
		workspaceId,
		sourcePlatforms,
		repostOverride = $bindable(),
		busy,
		onRepostChange,
		onOpenVersionHistory,
		onCopyAsDraft,
		copyingDraft = false
	}: Props = $props();

	async function openVersionHistory() {
		open = false;
		await tick();
		onOpenVersionHistory?.();
	}
</script>

<Sheet.Root bind:open>
	<Sheet.Content
		side="right"
		class="w-full! gap-0 overflow-y-auto p-0 sm:max-w-lg!"
		data-testid="composer-settings-sheet"
	>
		<Sheet.Header class="border-b px-5 py-5 pe-16 text-start">
			<Sheet.Title>{m.compose_post_settings()}</Sheet.Title>
		</Sheet.Header>
		{#if onOpenVersionHistory || onCopyAsDraft}
			<div class="grid gap-1 border-b p-3">
				{#if onOpenVersionHistory}
					<Button
						type="button"
						variant="ghost"
						class="h-11 w-full justify-start gap-3 px-3"
						onclick={openVersionHistory}
					>
						<ThemeIcon role="history" class="size-4 text-muted-foreground" />
						{m.common_version_history()}
					</Button>
				{/if}
				{#if onCopyAsDraft}
					<Button
						type="button"
						variant="ghost"
						class="h-11 w-full justify-start gap-3 px-3"
						onclick={onCopyAsDraft}
						disabled={copyingDraft}
					>
						{#if copyingDraft}
							<ProtectedIcon
								icon="loading"
								class="size-4 animate-spin text-muted-foreground motion-reduce:animate-none"
							/>
							{m.publication_copying()}
						{:else}
							<ThemeIcon role="copy" class="size-4 text-muted-foreground" />
							{m.publication_copy_as_draft()}
						{/if}
					</Button>
				{/if}
			</div>
		{/if}
		<div class="p-5">
			<ComposerRepostControl
				workspaceID={workspaceId}
				{sourcePlatforms}
				bind:value={repostOverride}
				disabled={!workspaceId || busy}
				onChange={onRepostChange}
			/>
		</div>
	</Sheet.Content>
</Sheet.Root>
