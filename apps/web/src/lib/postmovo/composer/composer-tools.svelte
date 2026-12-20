<script lang="ts">
	// PostMovo fork: Buffer's Tools panel beside the composer. It hands the
	// post to the AI assistants this person connected over MCP, and inserts
	// templates and snippets. An assistant acts as the person who connected it.
	import { createQuery } from '@tanstack/svelte-query';
	import { apiTokensQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/contracts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { developerQueryAPI } from '#lib/query/developer.ts';
	import chatgptMark from '../../../../../../assets/marketing/postmovo/clients/chatgpt.svg?url';
	import claudeMark from '../../../../../../assets/marketing/postmovo/clients/claude.svg?url';
	import { aiConnections } from '../integrations/connections.ts';
	import { snippetsQueryOptions } from '../snippets/api.ts';
	import { postTemplatesQueryOptions } from '../templates/api.ts';
	import { catalogTemplates } from '../templates/templates.ts';
	import { assistantLink, assistants, connectedAssistants } from './composer-tools.ts';

	let {
		workspaceId,
		publicationId,
		text,
		onInsert
	}: {
		workspaceId: string;
		/** Empty until the post has been saved once. */
		publicationId: string;
		text: string;
		onInsert: (text: string) => void;
	} = $props();

	type View = 'tools' | 'templates' | 'snippets';
	let view = $state<View>('tools');

	const marks = new Map([
		['claude', claudeMark],
		['chatgpt', chatgptMark]
	]);

	const tokens = createQuery(() => apiTokensQueryOptions(developerQueryAPI));
	const connected = $derived(connectedAssistants(aiConnections(tokens.data ?? [])));
	const prompt = $derived(
		publicationId
			? m.postmovo_tools_prompt_saved({ id: publicationId })
			: text.trim()
				? m.postmovo_tools_prompt_text({ text: text.trim() })
				: m.postmovo_tools_prompt_empty()
	);

	const own = createQuery(() => ({
		...postTemplatesQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && view === 'templates'
	}));
	const snippets = createQuery(() => ({
		...snippetsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId) && view === 'snippets'
	}));

	function insert(value: string) {
		onInsert(value);
		view = 'tools';
	}
</script>

{#snippet tile(role: ThemeIconRole, tone: string)}
	<span class={['flex size-11 shrink-0 items-center justify-center rounded-lg', tone]}>
		<ThemeIcon {role} class="size-5" />
	</span>
{/snippet}

{#snippet row(title: string, body: string)}
	<span class="grid min-w-0 flex-1 gap-0.5 text-start">
		<span class="truncate text-sm font-medium">{title}</span>
		<span class="text-xs leading-4 text-muted-foreground">{body}</span>
	</span>
	<ThemeIcon role="chevron-right" class="size-4 shrink-0 text-muted-foreground" />
{/snippet}

{#snippet pick(title: string, body: string)}
	<li>
		<button
			type="button"
			class="grid w-full gap-0.5 rounded-lg border bg-card px-3 py-2.5 text-start hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
			onclick={() => insert(body)}
			data-testid="composer-tools-pick"
		>
			<span class="truncate text-sm font-medium">{title}</span>
			<span class="line-clamp-2 text-xs leading-4 text-muted-foreground">{body}</span>
		</button>
	</li>
{/snippet}

{#snippet back(title: string)}
	<div class="mb-3 flex items-center gap-1">
		<Button
			variant="ghost"
			size="icon-sm"
			class="-ms-1.5 text-muted-foreground"
			aria-label={m.common_back()}
			onclick={() => (view = 'tools')}
		>
			<ThemeIcon role="chevron-left" class="size-4" />
		</Button>
		<h2 class="text-base font-semibold">{title}</h2>
	</div>
{/snippet}

<div class="min-h-0 flex-1 overflow-y-auto p-4" data-testid="composer-tools">
	{#if view === 'tools'}
		<h2 class="mb-3 text-base font-semibold">{m.common_tools()}</h2>
		<ul class="grid gap-2.5">
			{#each assistants as assistant (assistant.id)}
				{#if connected.has(assistant.id)}
					<li>
						<a
							href={assistantLink(assistant, prompt)}
							target="_blank"
							rel="noreferrer"
							class="flex items-center gap-3 rounded-xl border bg-card p-3 hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
							data-testid="composer-tools-assistant"
						>
							<span
								class="flex size-11 shrink-0 items-center justify-center rounded-lg border bg-white p-2"
							>
								<img src={marks.get(assistant.id)} alt="" class="size-full" />
							</span>
							<span class="grid min-w-0 flex-1 gap-0.5">
								<span class="flex items-center gap-2">
									<span class="truncate text-sm font-medium">{assistant.name}</span>
									<Badge tone="success">{m.postmovo_tools_connected()}</Badge>
								</span>
								<span class="text-xs leading-4 text-muted-foreground"
									>{m.postmovo_tools_work_in({ tool: assistant.name })}</span
								>
							</span>
							<ThemeIcon role="chevron-right" class="size-4 shrink-0 text-muted-foreground" />
						</a>
					</li>
				{/if}
			{/each}
			<li>
				<a
					href={resolveAppPath('/settings?tab=integrations')}
					target="_blank"
					rel="noreferrer"
					class="flex items-center gap-3 rounded-xl border bg-card p-3 hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					data-testid="composer-tools-connect"
				>
					{@render tile('assistant', 'bg-warning/15 text-warning-foreground')}
					{@render row(m.postmovo_tools_connect_ai(), m.postmovo_tools_connect_ai_body())}
				</a>
			</li>
			<li>
				<button
					type="button"
					class="flex w-full items-center gap-3 rounded-xl border bg-card p-3 hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					onclick={() => (view = 'templates')}
					data-testid="composer-tools-templates"
				>
					{@render tile('file', 'bg-info/15 text-info-foreground')}
					{@render row(m.postmovo_tools_template(), m.postmovo_tools_template_body())}
				</button>
			</li>
			<li>
				<button
					type="button"
					class="flex w-full items-center gap-3 rounded-xl border bg-card p-3 hover:border-primary/40 hover:bg-navigation-hover focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
					onclick={() => (view = 'snippets')}
					data-testid="composer-tools-snippets"
				>
					{@render tile('copy', 'bg-success/15 text-success-foreground')}
					{@render row(m.postmovo_snippets_title(), m.postmovo_tools_snippets_body())}
				</button>
			</li>
		</ul>
	{:else if view === 'templates'}
		{@render back(m.common_templates())}
		<ul class="grid gap-2">
			{#each own.data ?? [] as template (template.id)}
				{@render pick(template.title, template.body)}
			{/each}
			{#each catalogTemplates as template (template.id)}
				{@render pick(template.title(), template.text())}
			{/each}
		</ul>
	{:else}
		{@render back(m.postmovo_snippets_title())}
		<ul class="grid gap-2">
			{#each snippets.data ?? [] as snippet (snippet.id)}
				{@render pick(snippet.title, snippet.body)}
			{:else}
				{#if snippets.isSuccess}
					<li class="py-2 text-sm text-muted-foreground">{m.postmovo_snippets_empty()}</li>
				{/if}
			{/each}
		</ul>
		<Button
			variant="ghost"
			size="sm"
			class="mt-3"
			href={resolveAppPath('/settings?tab=snippets')}
			target="_blank"
		>
			<ThemeIcon role="settings" class="size-4" />{m.postmovo_snippets_manage()}
		</Button>
	{/if}
</div>
