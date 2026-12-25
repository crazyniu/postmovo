<script lang="ts">
	import * as Tooltip from '@openpost/ui/components/tooltip';

	let { hint }: { hint?: string } = $props();
</script>

<Tooltip.Provider>
	<Tooltip.TitleTips />
	<div class="flex gap-4 p-20">
		<button type="button" title={hint}>Copy</button>
		<button type="button" title="Refresh"><svg class="size-4" aria-hidden="true"></svg></button>
		<span title="Readable">Readable</span>
		<p>Plain</p>
	</div>
</Tooltip.Provider>
