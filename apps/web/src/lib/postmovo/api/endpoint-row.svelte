<script lang="ts">
	// One thing the API can do: its name and address, and on opening a request to
	// copy. Beside it a prompt for an agent and its page in the reference.
	import { BookOpen } from '@lucide/svelte';
	import { Badge, type BadgeVariant } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { copyText } from '../kit/copy.ts';
	import CodeTabs from '../kit/code-tabs.svelte';
	import { endpointDocsURL, type Endpoint, type EndpointMethod } from './endpoints.ts';
	import { exampleLanguages, requestExample, type ExampleLanguage } from './request-example.ts';

	let {
		endpoint,
		api,
		workspaceId,
		language = $bindable()
	}: {
		endpoint: Endpoint;
		/** The API's address. */
		api: string;
		workspaceId: string;
		/** Shared by the whole list, so the choice is made once. */
		language: ExampleLanguage;
	} = $props();

	const tones = {
		GET: 'info',
		POST: 'success',
		PATCH: 'warning',
		DELETE: 'destructive'
	} satisfies Record<EndpointMethod, BadgeVariant>;
	let open = $state(false);
	const docs = $derived(endpointDocsURL(endpoint));
	const prompt = $derived(
		m.postmovo_api_ai_prompt({
			task: `${endpoint.title()} (${endpoint.method} ${endpoint.path})`,
			docs,
			api
		})
	);
</script>

<Collapsible.Root bind:open>
	<div data-slot="endpoint" data-testid="endpoint-{endpoint.operation}">
		<Collapsible.Trigger>
			<ThemeIcon role={open ? 'chevron-down' : 'chevron-right'} class="size-4" />
			<span class="font-medium">{endpoint.title()}</span>
			<code class="font-mono" dir="ltr">{endpoint.path}</code>
			<Badge variant={tones[endpoint.method]} class="font-mono">{endpoint.method}</Badge>
		</Collapsible.Trigger>
		<Button
			variant="ghost"
			size="icon"
			aria-label={`${m.postmovo_settings_copy_prompt()}: ${endpoint.title()}`}
			title={m.postmovo_settings_copy_prompt()}
			onclick={() => void copyText(prompt)}
		>
			<ThemeIcon role="sparkles" class="size-4" />
		</Button>
		<Button
			variant="ghost"
			size="icon"
			href={docs}
			target="_blank"
			rel="noreferrer"
			aria-label={`${m.postmovo_nav_docs()}: ${endpoint.title()}`}
			title={m.postmovo_nav_docs()}
		>
			<BookOpen class="size-4" aria-hidden="true" />
		</Button>
	</div>
	<Collapsible.Content>
		{#if open}
			<div data-slot="endpoint-body">
				<CodeTabs
					bind:value={language}
					options={exampleLanguages}
					label={m.postmovo_api_language()}
					lines={requestExample(endpoint, language, { api, workspaceId })}
					testId="endpoint-example"
				/>
			</div>
		{/if}
	</Collapsible.Content>
</Collapsible.Root>
