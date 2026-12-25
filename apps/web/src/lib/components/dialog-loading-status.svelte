<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { Spinner } from '@openpost/ui/components/spinner';
</script>

<!--
	Shared loading placeholder for delete dialogs. The live status exposes the
	loading label to assistive technology instead of silently ignoring it on a
	role-less container.
-->
<div
	class="flex min-h-32 items-center justify-center"
	role="status"
	aria-label={m.common_loading()}
>
	<Spinner class="size-5" />
</div>
