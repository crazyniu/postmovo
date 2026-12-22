<script lang="ts">
	import type { IconComponent } from '#lib/component-types.ts';
	import { Button } from '@openpost/ui/components/button';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	type IconProps =
		| {
				/** Custom or protected icon component to display */
				icon: IconComponent;
				themeIconRole?: never;
		  }
		| {
				icon?: never;
				/** Semantic icon role resolved from the active organization theme */
				themeIconRole: ThemeIconRole;
		  };

	type Props = IconProps & {
		/** Main title text */
		title: string;
		/** Description text */
		description?: string;
		/** Primary action button text */
		actionLabel?: string;
		/** Primary action button callback */
		onAction?: () => void;
		/** Optional href for the action button (instead of onAction) */
		actionHref?: string;
		/** "muted" has no frame, for panels and dialogs that already have one. */
		variant?: 'default' | 'dashed' | 'muted';
		/** The action makes the first item: a filled button with a plus. */
		primary?: boolean;
		actionDisabled?: boolean;
		testid?: string;
		actionTestid?: string;
		/** Additional padding size */
		size?: 'sm' | 'md' | 'lg';
		/** Heading level within the surrounding page hierarchy */
		headingLevel?: 2 | 3 | 4;
	};

	let {
		icon: Icon,
		themeIconRole,
		title,
		description,
		actionLabel,
		onAction,
		actionHref,
		variant = 'default',
		primary = false,
		actionDisabled = false,
		testid,
		actionTestid,
		size = 'md',
		headingLevel = 2
	}: Props = $props();

	const sizeClasses = {
		sm: 'py-6',
		md: 'py-10',
		lg: 'py-14'
	};
</script>

<div
	data-slot="empty-state"
	data-testid={testid}
	class={[
		'flex flex-col items-center gap-3 px-6 text-center',
		variant !== 'muted' && 'rounded-xl border border-dashed',
		sizeClasses[size]
	]}
>
	{#if themeIconRole}
		<ThemeIcon role={themeIconRole} class="size-8 text-muted-foreground" />
	{:else if Icon}
		<Icon class="size-8 text-muted-foreground" />
	{/if}
	{#if headingLevel === 3}
		<h3 class="text-base font-medium">{title}</h3>
	{:else if headingLevel === 4}
		<h4 class="text-base font-medium">{title}</h4>
	{:else}
		<h2 class="text-base font-medium">{title}</h2>
	{/if}
	{#if description}
		<p class="max-w-md text-sm text-muted-foreground">{description}</p>
	{/if}
	{#if actionLabel && (actionHref || onAction)}
		<Button
			href={actionHref}
			onclick={onAction}
			variant={primary ? 'focal' : 'outline'}
			disabled={actionDisabled}
			data-testid={actionTestid}
		>
			{#if primary}<ThemeIcon role="add" class="size-4" />{/if}{actionLabel}
		</Button>
	{/if}
</div>
