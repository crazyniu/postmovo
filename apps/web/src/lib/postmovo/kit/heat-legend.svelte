<script lang="ts">
	// What the shades of a heat map mean.
	import { m } from '#lib/paraglide/messages.js';
</script>

<p data-slot="heat-legend" aria-hidden="true">
	{m.chart_less()}
	<span
		>{#each { length: 5 } as _, index (index)}<i data-level={index + 1}></i>{/each}</span
	>
	{m.chart_more()}
</p>
