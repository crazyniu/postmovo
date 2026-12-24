<script lang="ts">
	import { tick } from 'svelte';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { Button } from '@openpost/ui/components/button';
	import * as Command from '@openpost/ui/components/command';
	import * as Popover from '@openpost/ui/components/popover';
	import { m } from '#lib/paraglide/messages.js';
	import { communityName } from '#lib/postmovo/composer/community-name.ts';
	import { cn } from '#lib/utils.ts';

	interface Option {
		value: string;
		label: string;
		disabled?: boolean;
		/** Why a disabled option cannot be chosen, shown under its label. */
		reason?: string;
	}

	let {
		id,
		value,
		label,
		placeholder,
		searchPlaceholder,
		emptyLabel,
		loadingLabel,
		options,
		loading = false,
		disabled = false,
		class: className,
		onValueChange,
		onSearch
	}: {
		id: string;
		value: string;
		label: string;
		placeholder: string;
		searchPlaceholder: string;
		emptyLabel: string;
		loadingLabel: string;
		options: Option[];
		loading?: boolean;
		disabled?: boolean;
		class?: string;
		onValueChange: (value: string) => void;
		onSearch?: (search: string) => void;
	} = $props();

	let open = $state(false);
	let search = $state('');
	let triggerRef = $state<HTMLButtonElement>(null!);
	// A choice found by searching keeps its name when the list goes back to normal.
	let picked = $state.raw<Option>();
	let selectedLabel = $derived(
		options.find((option) => option.value === value)?.label ??
			(picked?.value === value ? picked.label : communityName(value))
	);

	function setOpen(next: boolean): void {
		open = next;
		if (!next && search) {
			search = '';
			onSearch?.('');
		}
	}

	function updateSearch(next: string): void {
		search = next;
		onSearch?.(next);
	}

	function selectOption(next: string): void {
		picked = options.find((option) => option.value === next);
		onValueChange(next);
		setOpen(false);
		void tick().then(() => triggerRef.focus());
	}
</script>

<Popover.Root {open} onOpenChange={setOpen}>
	<Popover.Trigger bind:ref={triggerRef}>
		{#snippet child({ props })}
			<Button
				{...props}
				{id}
				variant="outline"
				role="combobox"
				aria-label={label}
				aria-expanded={open}
				aria-controls={`${id}-options`}
				{disabled}
				class={cn('h-11 w-full justify-between px-3 font-normal', className)}
			>
				<span class={cn('truncate', !selectedLabel && 'text-muted-foreground')}>
					{selectedLabel || placeholder}
				</span>
				<ThemeIcon role="chevron-down" class="ms-2 size-4 shrink-0 opacity-50" />
			</Button>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content
		align="start"
		class="w-(--bits-popover-anchor-width) min-w-56 p-0"
		aria-busy={loading}
	>
		<Command.Root>
			<Command.Input
				value={search}
				placeholder={searchPlaceholder}
				aria-label={searchPlaceholder}
				oninput={(event) => updateSearch(event.currentTarget.value)}
			/>
			<Command.List id={`${id}-options`}>
				{#if loading}
					<div
						class="flex min-h-16 items-center justify-center gap-2 px-3 text-xs text-muted-foreground"
					>
						<ProtectedIcon
							icon="loading"
							class="size-3.5 animate-spin motion-reduce:animate-none"
						/>
						{loadingLabel}
					</div>
				{:else}
					<Command.Empty>{search.trim() ? m.stock_media_empty() : emptyLabel}</Command.Empty>
					<Command.Group>
						{#each options as option (option.value)}
							<Command.Item
								value={`${option.label} ${option.value}`}
								data-checked={option.value === value}
								disabled={option.disabled}
								aria-disabled={option.disabled || undefined}
								onSelect={() => selectOption(option.value)}
							>
								{#if option.reason}
									<div class="flex min-w-0 flex-col">
										<span class="truncate">{option.label}</span>
										<span class="text-xs text-muted-foreground">{option.reason}</span>
									</div>
								{:else}
									<span class="truncate">{option.label}</span>
								{/if}
							</Command.Item>
						{/each}
					</Command.Group>
				{/if}
			</Command.List>
		</Command.Root>
	</Popover.Content>
</Popover.Root>
