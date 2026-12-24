<script lang="ts">
	// PostMovo fork: the composer as a dialog over the page, like Buffer's
	// Create post. New post links (`/?…`) and Edit links marked
	// `data-composer-modal` open it through a shallow navigation; closing it
	// returns to the page underneath, saving the draft through the composer's
	// own navigation guard. The composer's code loads once the page is quiet, so
	// the first New post opens at once.
	import { onMount, untrack } from 'svelte';
	import { beforeNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { sidebarPreferences } from '#lib/stores/sidebar-preferences.svelte.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { hasNoChannel } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import { connectDialog } from '#lib/postmovo/channels/connect-dialog.svelte.ts';
	import { refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import { composerHeader } from './composer-header.svelte.ts';
	import {
		composerModalTarget,
		describesPost,
		isComposerRoute,
		provideComposerModal,
		type ComposerModalTarget
	} from './composer-modal.ts';

	const composerBody = () => import('./composer-modal-body.svelte');
	onMount(() => {
		const timer = setTimeout(() => void composerBody().catch(() => undefined), 3000);
		return () => clearTimeout(timer);
	});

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
			// Back closes the dialog too, so a reload must not bring it back.
			sidebarPreferences.leaveComposer();
			// The page underneath stayed mounted: show what the composer saved.
			const workspaceId = workspaceCtx.currentWorkspace?.id;
			if (workspaceId) refreshPublishViews(workspaceId);
		});
	});

	function close() {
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
		startOver,
		openPost
	});

	function startOver() {
		// The next target names the kind: an edited post gives way to a new one.
		mode = { kind: 'new' };
		open(resolveAppPath('/'), true);
	}

	function openPost(id: string) {
		mode = { kind: 'edit', id };
		open(resolveAppPath(`/publications/${encodeURIComponent(id)}`), true);
	}

	function open(href: string, replace: boolean) {
		void goto(href, { shallow: true, replace });
	}

	beforeNavigate((navigation) => {
		const to = navigation.to;
		if (!to || navigation.willUnload || navigation.shallow) return;
		if (navigation.type !== 'link' && navigation.type !== 'goto') return;
		if (isComposerRoute(page.route.id) || to.route.id !== '/') return;
		const hasPost = describesPost(to.url.searchParams);
		if (!mode && !sidebarPreferences.shouldOpenComposer(hasPost)) return;
		navigation.cancel();
		// New post from inside the dialog starts over in place.
		if (mode || hasPost) open(to.url.href, mode !== null);
		else void openEmptyPost(to.url.href);
	});

	// Without a channel an empty post leads nowhere, so connecting one comes first.
	async function openEmptyPost(href: string) {
		const workspace = workspaceCtx.currentWorkspace;
		if (workspace?.can_connect && (await hasNoChannel(workspace.id))) {
			sidebarPreferences.leaveComposer();
			connectDialog.show();
			return;
		}
		open(href, false);
	}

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
			{#await composerBody()}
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
