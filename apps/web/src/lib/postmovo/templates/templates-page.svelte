<script lang="ts">
	// Texts to start a post with: "Explore" holds the built-in ones, "My
	// templates" the workspace's own. Which ones are shown is in the address.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import FilterMenu from '../kit/filter-menu.svelte';
	import type { FilterGroup, PickOption } from '../kit/options.ts';
	import PickMenu from '../kit/pick-menu.svelte';
	import TextDrawer from '../kit/text-drawer.svelte';
	import SaveViewButton from '../views/save-view-button.svelte';
	import {
		deleteTemplate,
		postTemplatesQueryOptions,
		saveTemplate,
		type PostTemplate
	} from './api.ts';
	import TemplateCard from './template-card.svelte';
	import TemplateDrawer from './template-drawer.svelte';
	import {
		audienceLabel,
		catalogTemplates,
		categoryLabel,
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

	const keys = ['source', 'for', 'category', 'network'] as const;
	type Key = (typeof keys)[number];
	// Two choices can change at once, before the address has followed the first.
	let choice = $derived.by(() => {
		const read = (key: Key) => page.url.searchParams.get(key) ?? '';
		return {
			source: read('source'),
			for: read('for'),
			category: read('category'),
			network: read('network')
		};
	});
	function choose(key: Key, value: string) {
		choice = { ...choice, [key]: value };
		const url = new URL(page.url.href);
		for (const name of keys) {
			if (choice[name]) url.searchParams.set(name, choice[name]);
			else url.searchParams.delete(name);
		}
		void goto(`${url.pathname}${url.search}`, { replace: true, reset: false });
	}
	const mine = $derived(choice.source === 'mine');
	const madeFor = $derived(isTemplateAudience(choice.for) ? choice.for : '');
	const category = $derived(isTemplateCategory(choice.category) ? choice.category : '');
	const network = $derived(isTemplateNetwork(choice.network) ? choice.network : '');
	let search = $state('');

	const single = (key: Key, label: string, chosen: string, options: PickOption[]): FilterGroup => ({
		id: key,
		label,
		options,
		single: true,
		chosen: chosen ? [chosen] : [],
		onchange: ([value = '']) => choose(key, value)
	});
	const groups = $derived([
		single(
			'for',
			m.postmovo_tpl_made_for(),
			madeFor,
			templateAudiences.map((value) => ({ value, label: audienceLabel(value) }))
		),
		single(
			'category',
			m.common_category(),
			category,
			templateCategories.map((value) => ({ value, label: categoryLabel(value) }))
		),
		single(
			'network',
			m.calendar_platform_filter(),
			network,
			templateNetworks.map((value) => ({ value, label: getPlatformName(value), platform: value }))
		)
	]);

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
	const ownQuery = createQuery(() => postTemplatesQueryOptions(workspaceId));
	const own = $derived(
		(ownQuery.data ?? []).filter((template) => matchesSearch(search, template.title, template.body))
	);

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

	/** A new one shows where it went. */
	async function save(title: string, body: string) {
		await saveTemplate(workspaceId, editing?.id ?? '', title, body.trim());
		if (!mine) choose('source', 'mine');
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

{#snippet noneFound()}
	<EmptyState themeIconRole="search" title={m.postmovo_tpl_none_found()} />
{/snippet}

<PageContainer
	title={m.common_templates()}
	themeIconRole="idea"
	loading={mine && ownQuery.isPending}
	loadingLayout="gallery"
>
	{#snippet navigation()}
		<Toolbar.Root data-testid="templates-toolbar">
			<Toolbar.Fill>
				<ListSearch
					label={m.common_search_templates()}
					clearLabel={m.posts_clear_search()}
					bind:value={search}
					onclear={() => (search = '')}
				/>
			</Toolbar.Fill>
			<PickMenu
				label={m.common_templates()}
				value={mine ? 'mine' : ''}
				options={[
					{ value: '', label: m.preview_explore() },
					{ value: 'mine', label: m.postmovo_tpl_mine() }
				]}
				onpick={(source) => choose('source', source)}
				testId="templates-source"
			/>
			{#if !mine}<FilterMenu {groups} testId="templates-filter" />{/if}
			{#if mine || madeFor || category || network}<SaveViewButton />{/if}
			<Button variant="focal" onclick={() => openEditor()}>
				<ThemeIcon role="add" class="size-4" />{m.postmovo_tpl_new()}
			</Button>
		</Toolbar.Root>
	{/snippet}

	<div data-slot="page-stack">
		{#if !mine}
			{#each sections as section (section.id)}
				<section data-slot="form-section" aria-labelledby={`templates-${section.id}`}>
					<div data-slot="form-section-label">
						<h2 id={`templates-${section.id}`}>{categoryLabel(section.id)}</h2>
					</div>
					<CardGrid.Root>
						{#each section.templates as template (template.id)}
							<TemplateCard
								icon={template.icon}
								title={template.title()}
								text={template.text()}
								onopen={() => openCatalog(template)}
							/>
						{/each}
					</CardGrid.Root>
				</section>
			{:else}
				{@render noneFound()}
			{/each}
		{:else if ownQuery.error}
			<InlineNotice
				tone="error"
				message={toUserMessage(ownQuery.error, m.postmovo_tpl_load_failed())}
			>
				{#snippet actions()}
					<Button variant="outline" onclick={() => void ownQuery.refetch()}
						>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
		{:else if !(ownQuery.data ?? []).length}
			<EmptyState
				themeIconRole="folder"
				title={m.postmovo_tpl_mine_empty()}
				description={m.postmovo_tpl_mine_hint()}
				size="lg"
			/>
		{:else if own.length}
			<CardGrid.Root>
				{#each own as template (template.id)}
					<TemplateCard
						icon="folder"
						title={template.title}
						text={template.body}
						onopen={() => openOwn(template)}
					/>
				{/each}
			</CardGrid.Root>
		{:else}
			{@render noneFound()}
		{/if}
	</div>
</PageContainer>

<TemplateDrawer
	bind:open={previewOpen}
	title={preview?.title ?? ''}
	text={preview?.text ?? ''}
	networks={preview?.networks ?? []}
	onedit={preview?.own ? () => openEditor(preview?.own) : undefined}
	ondelete={preview?.own ? () => preview?.own && askDelete(preview.own) : undefined}
/>

<TextDrawer
	bind:open={editorOpen}
	heading={editing ? m.templates_edit() : m.postmovo_tpl_new()}
	text={editing}
	textLabel={m.common_post_text()}
	titlePlaceholder={m.postmovo_tpl_announce_title()}
	textPlaceholder={m.postmovo_tpl_announce_text()}
	maxlength={5000}
	onsave={save}
	saveFailed={m.postmovo_tpl_save_failed()}
	testId="template-editor"
/>

<DestructiveConfirmDialog
	bind:open={deleteOpen}
	title={m.postmovo_tags_delete_title({ name: deleting?.title ?? '' })}
	description={m.postmovo_tpl_delete_description()}
	confirmLabel={m.common_delete()}
	onConfirm={confirmDelete}
/>
