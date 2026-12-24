<script lang="ts">
	// The "API" button of a page's toolbar with the drawer it opens. People who
	// only approve have no keys, so they do not see it.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ApiDrawer from './api-drawer.svelte';
	import type { ApiPageID } from './endpoints.ts';

	let {
		page,
		compact = false,
		children
	}: {
		page: ApiPageID;
		/** Only the sign, where a pane has little room. */
		compact?: boolean;
		children?: Snippet;
	} = $props();

	let open = $state(false);
</script>

{#if !isConfinedApprover(workspaceCtx.currentWorkspace)}
	<Button
		variant="outline"
		size={compact ? 'icon' : 'default'}
		aria-label={m.postmovo_settings_api()}
		title={compact ? m.postmovo_settings_api() : undefined}
		onclick={() => (open = true)}
		data-testid="api-open"
	>
		<ThemeIcon role="code" class="size-4" />{#if !compact}{m.postmovo_settings_api()}{/if}
	</Button>
	<ApiDrawer bind:open {page} {children} />
{/if}
