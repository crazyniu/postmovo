<script lang="ts">
	import type { SVGAttributes } from 'svelte/elements';
	import type { ThemeIconRole } from '../contracts.js';
	import { THEME_ICONS } from './lucide.generated.js';

	type Props = Omit<SVGAttributes<SVGSVGElement>, 'role'> & {
		role: ThemeIconRole;
		label?: string;
	};

	let {
		role,
		label,
		class: className,
		width = '1em',
		height = '1em',
		...restProps
	}: Props = $props();
	// Icons that point along the reading direction mirror in right-to-left
	// text. style.css mirrors them with :dir(rtl), which follows the nearest
	// dir attribute, so left-to-right regions such as timelines keep them.
	const MIRRORED_ROLES: ReadonlySet<ThemeIconRole> = new Set([
		'arrow-left',
		'arrow-right',
		'chevron-left',
		'chevron-right',
		'logout',
		'redo',
		'reply',
		'send',
		'undo'
	]);
	const icon = $derived(THEME_ICONS[role]);
</script>

<svg
	class={className}
	{width}
	{height}
	viewBox={icon.viewBox}
	fill="currentColor"
	xmlns="http://www.w3.org/2000/svg"
	focusable="false"
	role={label ? 'img' : undefined}
	aria-label={label}
	aria-hidden={label ? undefined : 'true'}
	data-theme-icon={role}
	data-mirror-rtl={MIRRORED_ROLES.has(role) ? '' : undefined}
	{...restProps}
>
	<!-- Icon bodies are compiled from a pinned, local Iconify JSON package. -->
	<!-- eslint-disable-next-line svelte/no-at-html-tags -->
	{@html icon.body}
</svg>
