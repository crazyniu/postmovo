<script lang="ts">
	// The other ways to reach PostMovo, each leading to where it is set up or to
	// its guide.
	import { Code, KeyRound, Terminal, Webhook, Workflow } from '@lucide/svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';

	const docs = 'https://postmovo.com/docs/automate';
	const tools = [
		{
			icon: KeyRound,
			title: m.postmovo_apps_api(),
			body: m.postmovo_apps_api_body(),
			href: resolveAppPath('/api-keys')
		},
		{
			icon: Webhook,
			title: m.postmovo_settings_webhooks(),
			body: m.postmovo_apps_webhooks_body(),
			href: resolveAppPath('/webhooks')
		},
		{
			icon: Terminal,
			title: m.postmovo_apps_cli(),
			body: m.postmovo_apps_cli_body(),
			guide: `${docs}/cli`
		},
		{
			icon: Code,
			title: m.postmovo_apps_sdk(),
			body: m.postmovo_apps_sdk_body(),
			guide: `${docs}/sdk`
		},
		{
			icon: Workflow,
			title: m.postmovo_apps_n8n(),
			body: m.postmovo_apps_n8n_body(),
			guide: `${docs}/n8n`
		}
	];
</script>

<SettingSection title={m.common_tools()} testId="tools">
	{#each tools as tool (tool.title)}
		{@const Icon = tool.icon}
		<SettingRow label={tool.title} description={tool.body}>
			{#snippet lead()}<Icon class="size-5 shrink-0" aria-hidden="true" />{/snippet}
			{#if tool.guide}
				<Button
					variant="outline"
					href={tool.guide}
					target="_blank"
					rel="noreferrer"
					aria-label={`${m.postmovo_integrations_setup_guide()}: ${tool.title}`}
					>{m.postmovo_integrations_setup_guide()}<ThemeIcon
						role="external-link"
						class="size-4"
					/></Button
				>
			{:else}
				<Button
					variant="outline"
					href={tool.href}
					aria-label={`${m.postmovo_mail_open()}: ${tool.title}`}>{m.postmovo_mail_open()}</Button
				>
			{/if}
		</SettingRow>
	{/each}
</SettingSection>
