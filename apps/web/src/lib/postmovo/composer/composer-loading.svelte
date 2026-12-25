<script lang="ts">
	// The composer's drawer until its code and its post are there.
	import { m } from '#lib/paraglide/messages.js';
	import { Spinner } from '@openpost/ui/components/spinner';
</script>

<div class="grid flex-1 place-items-center" role="status" data-testid="composer-loading">
	<Spinner class="size-6 text-muted-foreground" />
	<span class="sr-only">{m.common_loading()}</span>
</div>
