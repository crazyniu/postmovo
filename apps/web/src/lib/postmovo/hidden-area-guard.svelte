<script lang="ts">
	// PostMovo fork: pages of areas hidden from the signed-in user send them
	// to Publish. The server refuses those areas' requests either way.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { createQuery } from '@tanstack/svelte-query';
	import { featureVisibilityQueryOptions, isHiddenAreaRoute } from './shell.ts';

	const visibility = createQuery(() => featureVisibilityQueryOptions());

	$effect(() => {
		const hidden = visibility.data?.hidden ?? [];
		if (isHiddenAreaRoute(page.url.pathname, hidden)) {
			void goto(resolveAppPath('/publications'), { replaceState: true });
		}
	});
</script>
