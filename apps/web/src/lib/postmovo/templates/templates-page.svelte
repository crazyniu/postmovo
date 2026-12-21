<script lang="ts">
	// PostMovo fork: Create › Templates, Buffer's template library. Explore
	// holds the built-in starters; My templates holds the workspace's own.
	// Using either opens a new post with its text.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import NetworkMark from '#lib/postmovo/network-mark.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import CreateTabs from '../create/create-tabs.svelte';
	import { deleteTemplate, postTemplatesQueryOptions, type PostTemplate } from './api.ts';
	import TemplateCard from './template-card.svelte';
	import TemplateDialog from './template-dialog.svelte';
	import TemplateEditor from './template-editor.svelte';
	import {
		catalogTemplates,
		categoryLabel,
		audienceLabel,
		filterCatalog,
		isTemplateAudience,
		isTemplateCategory,
		isTemplateNetwork,
		matchesSearch,
		templateAudiences,
		templateCategories,
		templateNetworks,
		type CatalogTemplate
	} from './templates.ts';

	let { workspaceId }: { workspaceId: string } = $props();

	// Source, category and network live in the URL, so a reload keeps them.
	const mine = $derived(page.url.searchParams.get('source') === 'mine');
	const categoryParam = $derived(page.url.searchParams.get('category') ?? '');
	const category = $derived(isTemplateCategory(categoryParam) ? categoryParam : '');
	const networkParam = $derived(page.url.searchParams.get('network') ?? '');
	const network = $derived(isTemplateNetwork(networkParam) ? networkParam : '');
	const madeForParam = $derived(page.url.searchParams.get('for') ?? '');
	const madeFor = $derived(isTemplateAudience(madeForParam) ? madeForParam : '');
	let search = $state('');
	const sourceOptions: { id: '' | 'mine'; label: () => string; icon: ThemeIconRole }[] = [
		{ id: '', label: m.preview_explore, icon: 'eye' },
		{ id: 'mine', label: m.postmovo_tpl_mine, icon: 'folder' }
	];

	function hrefWith(changes: [string, string][]) {
		const url = new URL(page.url.href);
		for (const [key, value] of changes) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		return `${url.pathname}${url.search}`;
	}
	function setParam(key: string, value: string) {
		void goto(hrefWith([[key, value]]), { replace: true, reset: false });
	}

	const sections = $derived(
		templateCategories
			.map((id) => ({
				id,
				templates: filterCatalog(catalogTemplates, { search, category, network, madeFor }).filter(
					(template) => template.category === id
				)
			}))
			.filter((section) => section.templates.length)
	);
	const categoryOptions = $derived([
		{ value: '', label: m.prompts_all_categories() },
		...templateCategories.map((id) => ({ value: id, label: categoryLabel(id) }))
	]);

	const madeForOptions = $derived([
		{ value: '', label: m.postmovo_tpl_made_for() },
		...templateAudiences.map((id) => ({ value: id, label: audienceLabel(id) }))
	]);
	// A card shows the template as a post from the workspace's first channel.
	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const author = $derived.by(() => {
		const channel = accountsQuery.data?.[0];
		return channel
			? {
					name: destinationAccountLabel(channel),
					platform: channel.platform,
					avatarUrl: channel.account_avatar_url
				}
			: undefined;
	});

	const ownQuery = createQuery(() => postTemplatesQueryOptions(workspaceId));
	const own = $derived(
		(ownQuery.data ?? []).filter((template) => matchesSearch(search, template.title, template.body))
	);

	// Preview, editor and delete dialogs.
	type Preview = { title: string; text: string; own?: PostTemplate; networks?: readonly string[] };
	let preview = $state.raw<Preview>();
	let previewOpen = $state(false);
	function openCatalog(template: CatalogTemplate) {
		preview = { title: template.title(), text: template.text(), networks: template.networks };
		previewOpen = true;
	}
	function openOwn(template: PostTemplate) {
		preview = { title: template.title, text: template.body, own: template };
		previewOpen = true;
	}

	let editorOpen = $state(false);
	let editing = $state.raw<PostTemplate>();
	function openEditor(template?: PostTemplate) {
		editing = template;
		previewOpen = false;
		editorOpen = true;
	}

	let deleting = $state.raw<PostTemplate>();
	let deleteOpen = $state(false);
	function askDelete(template: PostTemplate) {
		deleting = template;
		previewOpen = false;
		deleteOpen = true;
	}
	async function confirmDelete(): Promise<DestructiveActionOutcome> {
		const template = deleting;
		if (!template) return { ok: false };
		try {
			await deleteTemplate(workspaceId, template.id);
			return { ok: true };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.postmovo_tpl_save_failed()) };
		}
	}
</script>

<PageContainer title={m.common_create()} themeIconRole="idea" contentLayout="document">
	{#snippet trailing()}
		<SaveViewButton />
	{/snippet}
	{#snippet actions()}
		<Button variant="focal" onclick={() => openEditor()}>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_tpl_new()}
		</Button>
	{/snippet}
	{#snippet navigation()}
		<CreateTabs active="templates" />
	{/snippet}

	<section class="grid justify-items-center gap-4 rounded-xl bg-muted/60 px-4 py-8 text-center">
		<h2 class="text-xl font-semibold">{m.postmovo_tpl_hero()}</h2>
		<div class="relative w-full max-w-md">
			<ThemeIcon
				role="search"
				class="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
			/>
			<Input
				type="search"
				bind:value={search}
				class="bg-background ps-9"
				placeholder={m.common_search_templates()}
				aria-label={m.common_search_templates()}
			/>
		</div>
		<nav
			aria-label={m.common_templates()}
			class="inline-flex gap-0.5 rounded-lg border bg-background p-0.5"
		>
			{#each sourceOptions as option (option.id)}
				<a
					href={hrefWith([['source', option.id]])}
					aria-current={(option.id === 'mine') === mine ? 'page' : undefined}
					class={[
						'inline-flex min-h-9 items-center gap-1.5 rounded-md px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11',
						(option.id === 'mine') === mine
							? 'bg-muted text-foreground'
							: 'text-muted-foreground hover:text-foreground'
					]}
				>
					<ThemeIcon role={option.icon} class="size-4" />{option.label()}
				</a>
			{/each}
		</nav>
	</section>

	{#if !mine}
		<div class="mt-6 flex flex-wrap items-center gap-2">
			<AppSelect
				value={madeFor}
				options={madeForOptions}
				ariaLabel={m.postmovo_tpl_made_for()}
				class="w-full sm:w-44"
				onValueChange={(value) => setParam('for', value)}
			/>
			<AppSelect
				value={category}
				options={categoryOptions}
				ariaLabel={m.common_category()}
				class="w-full sm:w-56"
				onValueChange={(value) => setParam('category', value)}
			/>
			<div class="flex flex-wrap gap-1">
				{#each templateNetworks as option (option)}
					<button
						type="button"
						aria-pressed={network === option}
						aria-label={m.postmovo_tpl_network_filter({ network: getPlatformName(option) })}
						title={getPlatformName(option)}
						class={[
							'grid h-9 min-w-9 place-items-center rounded-lg border px-2 transition-colors focus-visible:outline-2 focus-visible:outline-ring [@media(pointer:coarse)]:h-11 [@media(pointer:coarse)]:min-w-11',
							network === option
								? 'border-primary bg-primary/10'
								: 'border-transparent opacity-60 hover:opacity-100'
						]}
						onclick={() => setParam('network', network === option ? '' : option)}
					>
						<NetworkMark platform={option} class="size-5" />
					</button>
				{/each}
			</div>
		</div>

		{#each sections as section (section.id)}
			<section class="mt-8" aria-labelledby={`templates-${section.id}`}>
				<h3 id={`templates-${section.id}`} class="mb-3 font-semibold">
					{categoryLabel(section.id)}
				</h3>
				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
					{#each section.templates as template (template.id)}
						<TemplateCard
							icon={template.icon}
							title={template.title()}
							text={template.text()}
							{author}
							onopen={() => openCatalog(template)}
						/>
					{/each}
				</div>
			</section>
		{:else}
			<p class="mt-10 text-center text-sm text-muted-foreground">{m.postmovo_tpl_none_found()}</p>
		{/each}
	{:else if ownQuery.isPending}
		<div class="mt-6 grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
			{#each [0, 1, 2, 3] as card (card)}<div
					class="h-36 animate-pulse rounded-xl bg-muted"
				></div>{/each}
		</div>
	{:else if ownQuery.error}
		<div class="mt-6">
			<InlineNotice
				tone="error"
				message={toUserMessage(ownQuery.error, m.postmovo_tpl_load_failed())}
			/>
		</div>
	{:else if !(ownQuery.data ?? []).length}
		<div
			class="mt-6 grid justify-items-center gap-3 rounded-xl border border-dashed px-6 py-12 text-center"
		>
			<ThemeIcon role="folder" class="size-8 text-muted-foreground" />
			<p class="font-medium">{m.postmovo_tpl_mine_empty()}</p>
			<p class="max-w-sm text-sm text-muted-foreground">{m.postmovo_tpl_mine_hint()}</p>
			<Button variant="focal" onclick={() => openEditor()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_tpl_new()}
			</Button>
		</div>
	{:else if own.length}
		<div class="mt-6 grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-4">
			{#each own as template (template.id)}
				<TemplateCard
					icon="folder"
					title={template.title}
					text={template.body}
					{author}
					onopen={() => openOwn(template)}
				/>
			{/each}
		</div>
	{:else}
		<p class="mt-10 text-center text-sm text-muted-foreground">{m.postmovo_tpl_none_found()}</p>
	{/if}
</PageContainer>

<TemplateDialog
	bind:open={previewOpen}
	title={preview?.title ?? ''}
	text={preview?.text ?? ''}
	networks={preview?.networks ?? []}
	onedit={preview?.own ? () => openEditor(preview?.own) : undefined}
	ondelete={preview?.own
		? () => {
				if (preview?.own) askDelete(preview.own);
			}
		: undefined}
/>

<TemplateEditor bind:open={editorOpen} {workspaceId} template={editing} />

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_tags_delete_title({ name: deleting?.title ?? '' })}
	description={m.postmovo_tpl_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
