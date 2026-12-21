<script lang="ts" generics="T extends string | number">
	// PostMovo fork: a small set of choices side by side, the chosen one filled,
	// as Zernio's calendar "View" and "Week starts" controls.
	let {
		value,
		options,
		label,
		onchange,
		testid
	}: {
		value: T;
		options: readonly { value: T; label: string }[];
		/** What the choice is about, shown before it from tablet width up. */
		label: string;
		onchange: (value: T) => void;
		testid?: string;
	} = $props();
</script>

<div class="flex items-center gap-2" data-testid={testid}>
	<span class="text-sm text-muted-foreground max-md:sr-only" aria-hidden="true">{label}</span>
	<div role="group" aria-label={label} class="inline-flex gap-0.5 rounded-lg border p-0.5">
		{#each options as option (option.value)}
			<button
				type="button"
				aria-pressed={value === option.value}
				class={[
					'inline-flex h-7 items-center rounded-md px-2.5 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:h-10 [@media(pointer:coarse)]:px-3',
					value === option.value
						? 'bg-foreground text-background'
						: 'text-muted-foreground hover:text-foreground'
				]}
				data-value={option.value}
				onclick={() => onchange(option.value)}
			>
				{option.label}
			</button>
		{/each}
	</div>
</div>
