<script lang="ts">
	import type { ComponentProps, Snippet } from 'svelte';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import PageHeader from '#lib/components/page-header.svelte';
	import PageLoading from '#lib/components/page-loading.svelte';
	import { createDelayedVisibility } from '#lib/query/presentation.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';

	type PageLoadingProps = ComponentProps<typeof PageLoading>;

	interface Props {
		title: string;
		/** How many things the page lists; the top bar shows it beside the title. */
		count?: number;
		themeIconRole?: ThemeIconRole;
		description?: string;
		/** Replaces the title icon, such as a channel's avatar. */
		leading?: Snippet;
		/** Follows the title inside the heading, such as a settings link. */
		trailing?: Snippet;
		/** A line under the title, such as a channel's posting goal. */
		meta?: Snippet;
		actions?: Snippet;
		/** Keep a single compact action beside the title at phone widths. */
		headerActionLayout?: 'responsive' | 'inline';
		/** Navigation and filters that remain usable while content loads. */
		navigation?: Snippet;
		loading?: boolean;
		loadingMessage?: string;
		loadingLayout?: PageLoadingProps['layout'];
		loadingVariant?: PageLoadingProps['variant'];
		loadingItems?: number;
		/** Mount content during its first load so child reads can start behind the page placeholder. */
		mountWhileLoading?: boolean;
		/** Let a canvas or calendar own scrolling within the remaining page height; two panes also take the page's edges. */
		contentLayout?: 'document' | 'fill' | 'split';
		children?: Snippet;
	}

	let {
		title,
		count,
		themeIconRole,
		description,
		leading,
		trailing,
		meta,
		actions,
		headerActionLayout = 'responsive',
		navigation,
		loading = false,
		loadingMessage = m.common_loading(),
		loadingLayout = 'list',
		loadingVariant = 'sections',
		loadingItems = 4,
		mountWhileLoading = false,
		contentLayout = 'document',
		children
	}: Props = $props();

	const loadingPlaceholder = createDelayedVisibility(() => loading);
</script>

{#snippet pageBody()}
	{#if navigation}
		<div data-slot="page-navigation" class="min-w-0 empty:hidden">
			{@render navigation()}
		</div>
	{/if}
	<div data-slot="page-content" class="min-w-0" aria-busy={loading}>
		{#if loading && loadingPlaceholder.current}
			<PageLoading
				layout={loadingLayout}
				variant={loadingVariant}
				label={loadingMessage}
				items={loadingItems}
				defer={false}
			/>
		{/if}
		{#if mountWhileLoading}
			<div data-slot="page-mounted-content" class="min-w-0" hidden={loading}>
				{#if children}{@render children()}{/if}
			</div>
		{:else if !loading && children}
			{@render children()}
		{/if}
	</div>
{/snippet}

<div
	data-slot="page-container"
	data-content-layout={contentLayout}
	data-theme-content
	style="container-type: inline-size;"
>
	<PageHeader
		{title}
		{count}
		{themeIconRole}
		{description}
		{leading}
		{trailing}
		{meta}
		{actions}
		actionLayout={headerActionLayout}
	/>
	{@render pageBody()}
</div>
