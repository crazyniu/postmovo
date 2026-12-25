<script lang="ts">
	import { tick } from 'svelte';
	import { isApplePlatform } from '#lib/shortcuts.ts';
	import { KeySequence, pressedKey, takesLetters } from './command-keys.ts';
	import { commandPalette } from './palette-store.svelte';

	let Palette = $state<typeof import('./command-palette.svelte').default | null>(null);
	let loading: Promise<void> | undefined;

	// The palette holds the commands, so a key loads it as well as opening it does.
	function load(): Promise<void> {
		loading ??= import('./command-palette.svelte')
			.then((module) => {
				Palette = module.default;
				return tick();
			})
			.catch((error) => {
				loading = undefined;
				commandPalette.close();
				console.error(error);
			});
		return loading;
	}

	$effect(() => {
		if (commandPalette.isOpen) void load();
	});

	const sequence = new KeySequence();
	async function runCommand(id: string) {
		await load();
		const items = commandPalette.groups().flatMap((group) => group.items);
		await items.find((item) => item.id === id && !item.disabled)?.run();
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.defaultPrevented || event.repeat || event.isComposing) return;
		togglePalette(event);
		// Shift alone comes before the ? it types.
		if (event.key === 'Shift') return;
		if (event.ctrlKey || event.metaKey || event.altKey || takesLetters(event.target)) {
			sequence.reset();
			return;
		}
		const key = pressedKey(event);
		if (key === '/') {
			event.preventDefault();
			sequence.reset();
			commandPalette.open();
			return;
		}
		const command = sequence.press(key, event.timeStamp);
		if (!command) return;
		event.preventDefault();
		void runCommand(command);
	}

	// ⌘K / Ctrl+K is a modifier chord, so it also works from inside text fields.
	// No editor binds it; a surface that ever does can call preventDefault first.
	function togglePalette(event: KeyboardEvent) {
		if (event.key.toLowerCase() !== 'k' || event.altKey || event.shiftKey) return;
		const apple = isApplePlatform();
		if (apple ? !event.metaKey || event.ctrlKey : !event.ctrlKey || event.metaKey) return;
		event.preventDefault();
		commandPalette.toggle();
	}
</script>

<svelte:window onkeydown={onKeydown} />

{#if Palette}
	<Palette />
{/if}
