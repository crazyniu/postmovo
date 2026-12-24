<script lang="ts">
	// PostMovo fork: the shape of the networks while they load.
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { m } from '#lib/paraglide/messages.js';
</script>

<div class="@container" role="status">
	<span class="sr-only">{m.common_loading()}</span>
	<div class="grid grid-cols-2 gap-3 @md:grid-cols-3 @3xl:grid-cols-4">
		{#each { length: 8 } as _, index (index)}<Skeleton class="h-16 rounded-xl" />{/each}
	</div>
</div>
