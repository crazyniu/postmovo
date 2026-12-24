<script lang="ts">
	// The composer's drawer until its code and its post are there.
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
</script>

<div class="grid flex-1 place-items-center" role="status" data-testid="composer-loading">
	<ProtectedIcon
		icon="loading"
		class="size-6 animate-spin text-muted-foreground motion-reduce:animate-none"
	/>
	<span class="sr-only">{m.common_loading()}</span>
</div>
