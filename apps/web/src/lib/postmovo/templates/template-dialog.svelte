<script lang="ts">
	// PostMovo fork: a template's full text before using it. Use template
	// opens a new post with the text; own templates can be edited or deleted.
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import { openComposerWith } from './open-composer.ts';

	let {
		open = $bindable(false),
		title,
		text,
		networks,
		onedit,
		ondelete
	}: {
		open?: boolean;
		title: string;
		text: string;
		networks: readonly string[];
		onedit?: () => void;
		ondelete?: () => void;
	} = $props();

	let busy = $state(false);
	let failure = $state('');

	async function use() {
		if (busy) return;
		busy = true;
		failure = '';
		try {
			await openComposerWith(text);
			open = false;
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_tpl_open_failed());
		} finally {
			busy = false;
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="sm:max-w-lg">
		<Dialog.Header>
			<Dialog.Title>{title}</Dialog.Title>
			<Dialog.Description>{m.postmovo_tpl_fill_hint()}</Dialog.Description>
		</Dialog.Header>
		<p class="rounded-lg bg-muted/60 p-3 text-sm break-words whitespace-pre-line">{text}</p>
		{#if networks.length}
			<div class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
				{m.postmovo_tpl_suits()}
				{#each networks as network (network)}
					{#if network === 'youtube'}<span class="text-xs font-medium"
							>{getPlatformName(network)}</span
						>{:else}<span title={getPlatformName(network)}
							><PlatformIcon platform={network} class="size-4" /><span class="sr-only"
								>{getPlatformName(network)}</span
							></span
						>{/if}
				{/each}
			</div>
		{/if}
		{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		<Dialog.Footer class="gap-2">
			{#if ondelete}
				<Button variant="ghost" class="text-destructive sm:me-auto" onclick={ondelete}>
					<ThemeIcon role="delete" class="size-4" />{m.common_delete()}
				</Button>
			{/if}
			{#if onedit}
				<Button variant="outline" onclick={onedit}>
					<ThemeIcon role="edit" class="size-4" />{m.common_edit()}
				</Button>
			{/if}
			<Button variant="focal" disabled={busy} onclick={use}>
				<ThemeIcon role="compose" class="size-4" />{m.workflows_use_template()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
