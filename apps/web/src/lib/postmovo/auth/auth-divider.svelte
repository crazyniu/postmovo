<script lang="ts">
	// PostMovo fork: the "or" rule between provider buttons and the email form.
	import { m } from '#lib/paraglide/messages.js';
</script>

<div class="my-6 flex items-center gap-4" aria-hidden="true">
	<div class="h-px flex-1 bg-border"></div>
	<span class="text-sm text-muted-foreground">{m.common_or()}</span>
	<div class="h-px flex-1 bg-border"></div>
</div>
