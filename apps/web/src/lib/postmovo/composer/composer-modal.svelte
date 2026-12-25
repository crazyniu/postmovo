<script lang="ts">
	// PostMovo fork: the composer as a drawer over the page. New post links (`/?…`) and Edit links marked
	// `data-composer-modal` open it through a shallow navigation; closing it
	// returns to the page underneath, saving the draft through the composer's
	// own navigation guard. The composer's code loads once the page is quiet, so
	// the first New post opens at once.
	import { onMount, untrack } from 'svelte';
	import { beforeNavigate, goto, onNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { sidebarPreferences } from '#lib/stores/sidebar-preferences.svelte.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { hasNoChannel } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import { connectDialog } from '#lib/postmovo/channels/connect-dialog.svelte.ts';
	import { refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import ComposerLoading from './composer-loading.svelte';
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
	// The dialog's own address, for the moment Back has taken it out of the browser.
	let address = $state.raw<typeof page.shallow>(null);
	// Whether the navigation that ends the dialog went through the guards.
	let released = $state(false);
	let holdsWork = () => false;
	onNavigate((navigation) => {
		if (!navigation.shallow) released = true;
	});
	$effect.pre(() => {
		const next = target;
		const shown = page.shallow;
		const asked = released;
		untrack(() => {
			if (next) {
				address = shown;
				if (!mode) {
					mode = next;
					released = false;
				}
				return;
			}
			if (!mode) return;
			// Back asks nobody. The dialog takes its address back and leaves like by its Close button.
			if (!asked && address && holdsWork()) {
				void goto(address.url.href, { shallow: true }).then(close, close);
				return;
			}
			mode = null;
			holdsWork = () => false;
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
			return (target ? page.shallow : address)?.url ?? page.url;
		},
		get params() {
			return (target ? page.shallow : address)?.params ?? {};
		},
		close,
		startOver,
		openPost,
		guardBack: (check) => (holdsWork = check)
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

<!-- Asked to close, the window stays until the address lets go of it: a draft saves itself first,
     and changes to a planned post ask what should become of them. -->
<Drawer.Root bind:open={() => mode !== null, (open) => !open && close()}>
	<Drawer.Content size="full" data-testid="composer-modal">
		{#if mode}
			{#await composerBody()}
				<ComposerLoading />
			{:then { default: Body }}
				<Body target={mode} />
			{/await}
		{/if}
	</Drawer.Content>
</Drawer.Root>
