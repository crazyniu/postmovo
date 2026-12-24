<script lang="ts">
	// Follows a feed by its address, or a suggested one with a click. The server
	// reads the feed at once, so a wrong address fails here.
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Input } from '@openpost/ui/components/input';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import CuratedFeeds from './curated-feeds.svelte';

	let {
		open = $bindable(false),
		followed,
		adding,
		onadd
	}: {
		open?: boolean;
		/** `feedKey`s of the feeds the workspace follows. */
		followed: ReadonlySet<string>;
		/** The address being added, if any. */
		adding: string;
		/** Throws when the feed can't be read. */
		onadd: (url: string) => Promise<void>;
	} = $props();

	let address = $state('');
	let failure = $state('');
	$effect(() => {
		if (!open) return;
		address = '';
		failure = '';
	});
	async function add(url: string) {
		if (adding || !url) return;
		failure = '';
		try {
			await onadd(url);
		} catch (cause) {
			failure = toUserMessage(cause, m.postmovo_feeds_add_failed());
		}
	}
</script>

<Drawer.Root bind:open>
	<Drawer.Content data-testid="add-feed">
		<Drawer.Header title={m.postmovo_feeds_add()} description={m.postmovo_feeds_add_hint()} />
		<form
			class="contents"
			onsubmit={(event) => {
				event.preventDefault();
				void add(address.trim());
			}}
		>
			<Drawer.Body>
				<FormField id="feed-url" label={m.workflows_feed_url()}>
					{#snippet children({ id })}
						<Input
							{id}
							type="url"
							inputmode="url"
							dir="ltr"
							bind:value={address}
							maxlength={2048}
							placeholder={m.postmovo_feeds_url_placeholder()}
							required
						/>
					{/snippet}
				</FormField>
				{#if failure}<InlineNotice tone="error" message={failure} />{/if}
				<CuratedFeeds {followed} {adding} onadd={(url) => void add(url)} />
			</Drawer.Body>
			<Drawer.Footer>
				<Button type="button" variant="outline" onclick={() => (open = false)}
					>{m.common_cancel()}</Button
				>
				<Button type="submit" variant="focal" disabled={adding !== '' || !address.trim()}
					>{m.postmovo_feeds_add()}</Button
				>
			</Drawer.Footer>
		</form>
	</Drawer.Content>
</Drawer.Root>
