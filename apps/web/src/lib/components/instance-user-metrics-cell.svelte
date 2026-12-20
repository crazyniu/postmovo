<script lang="ts">
	import { getLocaleTag } from '#lib/i18n.ts';

	interface Props {
		primaryLabel: string;
		primaryValue: number;
		secondaryLabel: string;
		secondaryValue: number;
	}

	let { primaryLabel, primaryValue, secondaryLabel, secondaryValue }: Props = $props();

	function formatNumber(value: number) {
		return new Intl.NumberFormat(getLocaleTag()).format(value);
	}
</script>

<!-- Columns size to their labels: equal halves of a fixed width let "Organizations" run into "Workspaces". -->
<dl class="grid w-max grid-cols-[auto_auto] gap-x-4">
	<div>
		<dt class="text-xs whitespace-nowrap text-muted-foreground">{primaryLabel}</dt>
		<dd class="mt-0.5 text-sm font-medium tabular-nums">{formatNumber(primaryValue)}</dd>
	</div>
	<div>
		<dt class="text-xs whitespace-nowrap text-muted-foreground">{secondaryLabel}</dt>
		<dd class="mt-0.5 text-sm font-medium tabular-nums">{formatNumber(secondaryValue)}</dd>
	</div>
</dl>
