<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { IconComponent } from '#lib/component-types.ts';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { cn } from '#lib/utils.ts';

	interface Props {
		title: string;
		icon?: IconComponent;
		/** Semantic icon role resolved from the active organization theme (preferred over icon) */
		themeIconRole?: ThemeIconRole;
		eyebrow?: string;
		description?: string;
		meta?: Snippet;
		/** Replaces the title icon, such as a channel's avatar. */
		leading?: Snippet;
		/** Follows the title inside the heading, such as a settings link. */
		trailing?: Snippet;
		actions?: Snippet;
		actionLayout?: 'responsive' | 'inline';
		contentClass?: string;
		titleClass?: string;
		class?: string;
	}

	let {
		title,
		icon: Icon,
		themeIconRole,
		eyebrow,
		description,
		meta,
		leading,
		trailing,
		actions,
		actionLayout = 'responsive',
		contentClass,
		titleClass,
		class: className
	}: Props = $props();
</script>

<header
	data-slot="page-header"
	data-theme-header
	data-testid="page-header"
	class={cn(
		'page-header flex min-w-0 flex-col',
		actionLayout === 'inline' && 'page-header-inline',
		className
	)}
>
	<div class={cn('page-header-text min-w-0', contentClass)}>
		{#if eyebrow}
			<div data-theme-type="label" class="mb-1 flex items-center gap-2 text-muted-foreground">
				{#if themeIconRole}
					<ThemeIcon role={themeIconRole} class="size-4 shrink-0" />
				{:else if Icon}
					<Icon class="size-4 shrink-0" />
				{/if}
				<span>{eyebrow}</span>
			</div>
		{/if}
		<h1
			data-theme-type="title"
			data-app-title
			class="flex min-h-9 items-center gap-2.5 [@media(pointer:coarse)]:min-h-11"
		>
			{#if leading}
				{@render leading()}
			{:else if themeIconRole && !eyebrow}
				<ThemeIcon role={themeIconRole} class="size-5 shrink-0 text-primary" />
			{:else if Icon && !eyebrow}
				<Icon class="size-5 shrink-0 text-primary" />
			{/if}
			<span class={cn('min-w-0 break-words', titleClass)}>{title}</span>
			{@render trailing?.()}
		</h1>
		{#if description}
			<p data-theme-type="body" class="max-w-2xl text-muted-foreground">{description}</p>
		{/if}
		{#if meta}
			<div
				data-theme-type="metadata"
				class="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground"
			>
				{@render meta()}
			</div>
		{/if}
	</div>

	{#if actions}
		<div
			data-slot="page-header-actions"
			class="page-header-actions flex w-full shrink-0 flex-wrap items-center gap-2"
		>
			{@render actions()}
		</div>
	{/if}
</header>

<style>
	/* The actions stay on the title's line, with or without text under it. */
	.page-header-inline {
		flex-direction: row;
		align-items: flex-start;
		justify-content: space-between;
	}
	.page-header-inline .page-header-actions {
		width: auto;
		justify-content: flex-end;
	}

	/* On phones the text under the title takes the whole width, below the actions. */
	@container (max-width: 43.99rem) {
		.page-header-inline {
			display: grid;
			grid-template-columns: minmax(0, 1fr) auto;
			row-gap: 0;
		}
		.page-header-inline .page-header-text {
			display: contents;
		}
		.page-header-inline .page-header-text > :global(:not(h1)) {
			grid-column: 1 / -1;
		}
		.page-header-inline .page-header-actions {
			grid-area: 1 / 2;
		}
	}

	@container (min-width: 44rem) {
		.page-header {
			flex-direction: row;
			align-items: flex-start;
			justify-content: space-between;
		}

		.page-header-actions {
			width: auto;
			justify-content: flex-end;
		}
	}
</style>
