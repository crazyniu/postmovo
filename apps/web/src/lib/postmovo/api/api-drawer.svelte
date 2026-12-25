<script lang="ts">
	// What the API does with the things on a page: a start for an assistant or an
	// editor, then the page's operations with a request each to copy.
	import type { Snippet } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { docsIndexURL } from '../home/guide.ts';
	import { createApiAddress, createMcpAddress } from '../service-addresses.svelte.ts';
	import AiBox from './ai-box.svelte';
	import EndpointRow from './endpoint-row.svelte';
	import { apiPages, referenceURL, type ApiPageID } from './endpoints.ts';
	import type { ExampleLanguage } from './request-example.ts';

	let {
		open = $bindable(false),
		page,
		children
	}: {
		open?: boolean;
		page: ApiPageID;
		/** What the page adds below the start. */
		children?: Snippet;
	} = $props();

	const GUIDE_URL = 'https://postmovo.com/docs/automate/api';
	const apiAddress = createApiAddress();
	const mcpAddress = createMcpAddress();
	const listed = $derived(apiPages[page]);
	const onKeys = $derived(page === 'keys');
	const prompt = $derived(
		onKeys
			? m.postmovo_home_coding_prompt({ docs: docsIndexURL, api: apiAddress.current })
			: m.postmovo_api_ai_prompt({
					task: listed.name(),
					docs: docsIndexURL,
					api: apiAddress.current
				})
	);
	let language = $state<ExampleLanguage>('curl');
</script>

<Drawer.Root bind:open>
	<Drawer.Content size="wide" data-testid="api-drawer">
		<Drawer.Header
			title={onKeys
				? m.postmovo_settings_api()
				: m.postmovo_api_page_title({ page: listed.name() })}
		/>
		<Drawer.Body>
			<AiBox {prompt} server={mcpAddress.current} />
			{@render children?.()}
			{#if listed.endpoints.length}
				<Card.Root data-slot="endpoint-list">
					{#each listed.endpoints as endpoint (endpoint.operation)}
						<EndpointRow
							{endpoint}
							api={apiAddress.current}
							workspaceId={workspaceCtx.currentWorkspace?.id ?? ''}
							bind:language
						/>
					{/each}
				</Card.Root>
			{/if}
		</Drawer.Body>
		<Drawer.Footer>
			{#if onKeys}
				<Button variant="ghost" href={GUIDE_URL} target="_blank" rel="noreferrer"
					>{m.postmovo_api_docs()}</Button
				>
			{:else}
				<Button
					variant="ghost"
					href={resolveAppPath('/api-keys?new=1')}
					onclick={() => (open = false)}>{m.postmovo_home_create_key()}</Button
				>
			{/if}
			<Button variant="outline" href={referenceURL} target="_blank" rel="noreferrer">
				{m.postmovo_api_reference()}<ThemeIcon role="external-link" class="size-4" />
			</Button>
		</Drawer.Footer>
	</Drawer.Content>
</Drawer.Root>
