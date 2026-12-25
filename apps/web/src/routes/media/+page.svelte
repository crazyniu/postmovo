<script lang="ts">
	import type { Snapshot } from '@sveltejs/kit';
	import type { MediaDiscoverySnapshot } from '#lib/postmovo/media/media-library.svelte.ts';
	import { followLinkWorkspace } from '#lib/postmovo/link-workspace.svelte.ts';
	import MediaPage from '#lib/postmovo/media/media-page.svelte';

	followLinkWorkspace();

	let view = $state<MediaPage>();
	export const snapshot: Snapshot<MediaDiscoverySnapshot | undefined> = {
		capture: () => view?.capture(),
		restore: (saved) => {
			if (saved) view?.restore(saved);
		}
	};
</script>

<MediaPage bind:this={view} />
