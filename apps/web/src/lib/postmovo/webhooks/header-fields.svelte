<script lang="ts">
	// The headers an endpoint adds to its requests. A value is never shown again:
	// one that is already there stays until another is typed or the address changes.
	import { Button } from '@openpost/ui/components/button';
	import * as Field from '@openpost/ui/components/field';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { maxHeaders, type HeaderDraft } from './header-drafts.ts';

	let {
		headers = $bindable(),
		moved
	}: {
		headers: HeaderDraft[];
		/** The endpoint gets another address. */
		moved: boolean;
	} = $props();
</script>

<Field.Set class="grid gap-2">
	<Field.Legend variant="label">
		{m.postmovo_webhooks_headers()}
		<span class="font-normal text-muted-foreground">({m.common_optional()})</span>
	</Field.Legend>
	<Field.Description>{m.postmovo_webhooks_headers_hint()}</Field.Description>
	{#each headers as header, index (header)}
		<div class="flex items-center gap-2" data-testid="webhook-header">
			<Input
				class="min-w-0 flex-1"
				aria-label={m.postmovo_webhooks_header_name()}
				placeholder="Authorization"
				autocomplete="off"
				maxlength={100}
				readonly={header.kept}
				bind:value={header.name}
			/>
			<Input
				class="min-w-0 flex-1"
				type="password"
				aria-label={m.postmovo_webhooks_header_value()}
				placeholder={header.kept && !moved
					? m.postmovo_webhooks_header_kept()
					: m.postmovo_webhooks_header_value()}
				autocomplete="new-password"
				maxlength={2048}
				bind:value={header.value}
			/>
			<Button
				variant="ghost"
				size="icon"
				aria-label={`${m.common_remove()}: ${header.name}`}
				onclick={() => headers.splice(index, 1)}
			>
				<ThemeIcon role="close" class="size-4" />
			</Button>
		</div>
	{/each}
	{#if headers.length < maxHeaders}
		<Button
			variant="outline"
			class="justify-self-start"
			onclick={() => headers.push({ name: '', value: '', kept: false })}
		>
			<ThemeIcon role="add" class="size-4" />{m.postmovo_webhooks_header_add()}
		</Button>
	{/if}
</Field.Set>
