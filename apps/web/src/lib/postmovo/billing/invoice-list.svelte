<script lang="ts">
	// PostMovo fork: the payments of the subscription. Paddle makes the PDFs.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { moneyFromSmallestUnit } from './billing.ts';
	import { invoicesQueryOptions, invoiceURL, openLink } from './checkout.ts';

	// A subscription that has ended keeps its invoices.
	let { workspaceId, available }: { workspaceId: string; available: boolean } = $props();
	const invoices = createQuery(() => ({
		...invoicesQueryOptions(workspaceId),
		enabled: available
	}));
	const list = $derived(invoices.data ?? []);
	const day = $derived(new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }));

	async function open(id: string) {
		try {
			await openLink(() => invoiceURL(workspaceId, id));
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_billing_link_failed()), 'error');
		}
	}
</script>

{#if available && invoices.isPending}
	<Skeleton class="mt-3 h-24 rounded-xl" />
{:else if invoices.isError && invoices.data === undefined}
	<InlineNotice tone="error" message={m.postmovo_billing_invoices_failed()} class="mt-3">
		{#snippet actions()}
			<Button variant="outline" size="sm" onclick={() => invoices.refetch()}
				>{m.common_retry()}</Button
			>
		{/snippet}
	</InlineNotice>
{:else if list.length === 0}
	<p
		class="mt-3 rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground"
		data-testid="billing-invoices-empty"
	>
		{m.postmovo_billing_invoices_empty()}
	</p>
{:else}
	<ul class="mt-3 divide-y rounded-xl border" data-testid="billing-invoice-list">
		{#each list as invoice (invoice.id)}
			<li class="flex items-center gap-3 px-4 py-2.5 text-sm">
				<div class="min-w-0 flex-1">
					<p class="truncate font-medium">{invoice.number}</p>
					<p class="text-muted-foreground">
						{invoice.billed_at ? day.format(new Date(invoice.billed_at)) : ''}
						{#if !invoice.paid}<span class="text-destructive"
								>{m.postmovo_billing_invoice_unpaid()}</span
							>{/if}
					</p>
				</div>
				<span class="tabular-nums">{moneyFromSmallestUnit(invoice.total, invoice.currency)}</span>
				<Button
					variant="ghost"
					size="icon"
					class="[@media(pointer:coarse)]:size-11"
					aria-label={m.postmovo_billing_invoice_open({ number: invoice.number })}
					onclick={() => open(invoice.id)}><ThemeIcon role="download" class="size-4" /></Button
				>
			</li>
		{/each}
	</ul>
{/if}
