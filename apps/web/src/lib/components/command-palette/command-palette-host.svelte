<script lang="ts">
	import { isApplePlatform } from '#lib/shortcuts.ts';
	import { commandPalette } from './palette-store.svelte';

	interface Props {
		/** The signed-in shell is mounted, so Preferences can open. */
		shellDialogs: boolean;
	}

	let { shellDialogs }: Props = $props();

	let Palette = $state<typeof import('./command-palette.svelte').default | null>(null);
	let loadRequested = false;

	$effect(() => {
		if (!commandPalette.isOpen || loadRequested) return;
		loadRequested = true;
		void import('./command-palette.svelte')
			.then((module) => (Palette = module.default))
			.catch((error) => {
				loadRequested = false;
				commandPalette.close();
				console.error(error);
			});
	});

	// ⌘K / Ctrl+K is a modifier chord, so it also works from inside text fields.
	// No editor binds it; a surface that ever does can call preventDefault first.
	function onKeydown(event: KeyboardEvent) {
		if (event.defaultPrevented || event.repeat || event.isComposing) return;
		if (event.key.toLowerCase() !== 'k' || event.altKey || event.shiftKey) return;
		const apple = isApplePlatform();
		if (apple ? !event.metaKey || event.ctrlKey : !event.ctrlKey || event.metaKey) return;
		event.preventDefault();
		commandPalette.toggle();
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#if Palette}
	<Palette {shellDialogs} />
{/if}
