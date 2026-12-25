<script lang="ts">
	// A template's full text before using it. "Use template" opens a new post
	// with the text; the workspace's own templates can be edited or deleted.
	import { Button } from '@openpost/ui/components/button';
	import * as Card from '@openpost/ui/components/card';
	import * as Drawer from '@openpost/ui/components/drawer';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import FormSection from '../kit/form-section.svelte';
	import PlatformTile from '../platform-tile.svelte';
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

<Drawer.Root bind:open>
	<Drawer.Content data-testid="template-drawer">
		<Drawer.Header {title} description={m.postmovo_tpl_fill_hint()} />
		<Drawer.Body>
			<Card.Root size="sm">
				<Card.Content>
					<p dir="auto" class="leading-6 break-words whitespace-pre-line">{text}</p>
				</Card.Content>
			</Card.Root>
			{#if networks.length}
				<FormSection label={m.postmovo_tpl_suits()}>
					<ul class="flex flex-wrap gap-2">
						{#each networks as network (network)}
							<li class="inline-flex items-center gap-1.5 rounded-full border px-2 py-0.5">
								<PlatformTile
									platform={network}
									glyph={10}
									class="size-4 rounded-[3px]"
								/>{getPlatformName(network)}
							</li>
						{/each}
					</ul>
				</FormSection>
			{/if}
			{#if failure}<InlineNotice tone="error" message={failure} />{/if}
		</Drawer.Body>
		<Drawer.Footer>
			{#if ondelete}
				<Button variant="outline" class="me-auto text-destructive" onclick={ondelete}
					>{m.common_delete()}</Button
				>
			{/if}
			{#if onedit}
				<Button variant="outline" onclick={onedit}>{m.common_edit()}</Button>
			{/if}
			<Button disabled={busy} onclick={use}>{m.workflows_use_template()}</Button>
		</Drawer.Footer>
	</Drawer.Content>
</Drawer.Root>
