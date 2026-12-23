<script lang="ts">
	import { tick } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import * as Sheet from '@openpost/ui/components/sheet';
	import { m } from '#lib/paraglide/messages.js';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';

	interface Props {
		open: boolean;
		onOpenVersionHistory?: () => void;
		onCopyAsDraft?: () => void | Promise<void>;
		copyingDraft?: boolean;
	}

	// Per-post actions: version history and copying.
	let {
		open = $bindable(),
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
		<div class="grid gap-1 p-3">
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
	</Sheet.Content>
</Sheet.Root>
