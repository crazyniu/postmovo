<script lang="ts">
	// PostMovo fork: the composer as a dialog over the page, like Buffer's
	// Create post. New post links (`/?…`) and Edit links marked
	// `data-composer-modal` open it through a shallow navigation; closing it
	// returns to the page underneath, saving the draft through the composer's
	// own navigation guard. The composer itself loads only when opened.
	import { untrack } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { sidebarPreferences } from '#lib/stores/sidebar-preferences.svelte.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import { composerHeader } from './composer-header.svelte.ts';
	import {
		composerModalTarget,
		isComposerRoute,
		provideComposerModal,
		type ComposerModalTarget
	} from './composer-modal.ts';

	const target = $derived(composerModalTarget(page.route.id, page.shallow));
	// The kind is fixed while open: saving a new post moves the dialog's URL to
	// the draft without remounting the composer.
	let mode = $state.raw<ComposerModalTarget | null>(null);
	$effect.pre(() => {
		const next = target;
		untrack(() => {
			if (next) {
				if (!mode) mode = next;
				return;
			}
			if (!mode) return;
			mode = null;
			// The page underneath stayed mounted: show what the composer saved.
			const workspaceId = workspaceCtx.currentWorkspace?.id;
			if (workspaceId) refreshPublishViews(workspaceId);
		});
	});

	function close() {
		sidebarPreferences.leaveComposer();
		void goto(page.url.href, { replace: true, reset: false });
	}

	provideComposerModal({
		get url() {
			return page.shallow?.url ?? page.url;
		},
		get params() {
			return page.shallow?.params ?? {};
		},
		close,
		startOver
	});

	function startOver() {
		// The next target names the kind: an edited post gives way to a new one.
		mode = { kind: 'new' };
		open(resolveAppPath('/'), true);
	}

	function open(href: string, replace: boolean) {
		void goto(href, { shallow: true, replace });
	}

	beforeNavigate((navigation) => {
		const to = navigation.to;
		if (!to || navigation.willUnload || navigation.shallow) return;
		if (navigation.type !== 'link' && navigation.type !== 'goto') return;
		if (isComposerRoute(page.route.id) || to.route.id !== '/') return;
		if (!mode && !sidebarPreferences.shouldOpenComposer(to.url.search !== '')) return;
		navigation.cancel();
		// New post from inside the dialog starts over in place.
		open(to.url.href, mode !== null);
	});

	function openEditLink(event: MouseEvent) {
		if (event.defaultPrevented || event.button !== 0) return;
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
		if (!(event.target instanceof Element) || isComposerRoute(page.route.id)) return;
		const link = event.target.closest('a[data-composer-modal]');
		if (!(link instanceof HTMLAnchorElement) || link.target === '_blank') return;
		event.preventDefault();
		open(link.href, mode !== null);
	}
</script>

<svelte:window onclickcapture={openEditLink} />

<Dialog.Root
	open={mode !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content
		showCloseButton={false}
		mobileLayout="fullscreen"
		class={[
			'flex flex-col gap-0 overflow-hidden p-0 text-sm sm:max-h-none sm:translate-y-0',
			composerHeader.expanded
				? 'sm:top-2 sm:h-[calc(100dvh-1rem)] sm:max-w-[calc(100%-1rem)]'
				: 'sm:top-6 sm:h-[calc(100dvh-3rem)] sm:max-w-[min(78rem,calc(100%-3rem))]'
		]}
		data-testid="composer-modal"
	>
		{#if mode}
			{#await import('./composer-modal-body.svelte')}
				<div class="grid flex-1 place-items-center" role="status" data-testid="composer-loading">
					<ProtectedIcon
						icon="loading"
						class="size-6 animate-spin text-muted-foreground motion-reduce:animate-none"
					/>
					<span class="sr-only">{m.common_loading()}</span>
				</div>
			{:then { default: Body }}
				<Body target={mode} />
			{/await}
		{/if}
	</Dialog.Content>
</Dialog.Root>
