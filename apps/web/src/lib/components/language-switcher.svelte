<script lang="ts">
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { locales, type Locale } from '#lib/paraglide/runtime.js';
	import { getCurrentLocale, localeLabels, switchLocale } from '#lib/i18n.ts';

	let currentLocale = $derived(getCurrentLocale());

	function selectLocale(locale: Locale) {
		switchLocale(locale);
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button variant="outline" size="icon" {...props} aria-label={m.common_language()}>
				<ThemeIcon role="language" class="h-4 w-4" />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content class="w-44" align="end">
		<DropdownMenu.Label>{m.common_language()}</DropdownMenu.Label>
		<DropdownMenu.Separator />
		{#each locales as locale (locale)}
			<DropdownMenu.Item onclick={() => selectLocale(locale)}>
				<div class="flex w-full items-center justify-between gap-3">
					<span>{localeLabels[locale]}</span>
					{#if locale === currentLocale}
						<ThemeIcon role="check" class="h-4 w-4 text-primary" />
					{/if}
				</div>
			</DropdownMenu.Item>
		{/each}
	</DropdownMenu.Content>
</DropdownMenu.Root>
