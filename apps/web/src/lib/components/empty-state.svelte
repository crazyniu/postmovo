<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import * as Empty from '@openpost/ui/components/empty';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';

	type Props = {
		/** Semantic icon role */
		themeIconRole: ThemeIconRole;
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

<Empty.Root
	data-slot="empty-state"
	data-testid={testid}
	class={['flex-none', variant !== 'muted' && 'border', sizeClasses[size]]}
>
	<Empty.Header>
		<Empty.Media variant="icon"><ThemeIcon role={themeIconRole} /></Empty.Media>
		<Empty.Title role="heading" aria-level={headingLevel}>{title}</Empty.Title>
		{#if description}<Empty.Description>{description}</Empty.Description>{/if}
	</Empty.Header>
	{#if actionLabel && (actionHref || onAction)}
		<Empty.Content>
			<Button
				href={actionHref}
				onclick={onAction}
				variant={primary ? 'default' : 'outline'}
				disabled={actionDisabled}
				data-testid={actionTestid}
			>
				{#if primary}<ThemeIcon role="add" />{/if}{actionLabel}
			</Button>
		</Empty.Content>
	{/if}
</Empty.Root>
