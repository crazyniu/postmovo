<script lang="ts">
	// PostMovo fork: Settings › Apps & Extras, as Buffer's page of the same
	// name: the other ways to reach PostMovo, each leading to where it is set
	// up or to its guide. Only what customers can use today is listed.
	import { Bot, Code, KeyRound, Terminal, Webhook, Workflow } from '@lucide/svelte';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { m } from '#lib/paraglide/messages.js';

	const docs = 'https://postmovo.com/docs';
	const extras = [
		{
			id: 'assistants',
			icon: Bot,
			title: m.postmovo_apps_assistants,
			body: m.postmovo_apps_assistants_body,
			href: resolveAppPath('/settings?tab=integrations'),
			external: false
		},
		{
			id: 'api',
			icon: KeyRound,
			title: m.postmovo_apps_api,
			body: m.postmovo_apps_api_body,
			href: resolveAppPath('/settings?tab=developer'),
			external: false
		},
		{
			id: 'webhooks',
			icon: Webhook,
			title: m.postmovo_settings_webhooks,
			body: m.postmovo_apps_webhooks_body,
			href: resolveAppPath('/settings?tab=webhooks'),
			external: false
		},
		{
			id: 'cli',
			icon: Terminal,
			title: m.postmovo_apps_cli,
			body: m.postmovo_apps_cli_body,
			href: `${docs}/automate/cli`,
			external: true
		},
		{
			id: 'sdk',
			icon: Code,
			title: m.postmovo_apps_sdk,
			body: m.postmovo_apps_sdk_body,
			href: `${docs}/automate/sdk`,
			external: true
		},
		{
			id: 'n8n',
			icon: Workflow,
			title: m.postmovo_apps_n8n,
			body: m.postmovo_apps_n8n_body,
			href: `${docs}/automate/n8n`,
			external: true
		}
	];
</script>

<ul class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3" data-testid="apps-panel">
	{#each extras as extra (extra.id)}
		{@const Icon = extra.icon}
		<li>
			<a
				href={extra.href}
				target={extra.external ? '_blank' : undefined}
				rel={extra.external ? 'noreferrer' : undefined}
				class="flex h-full gap-3 rounded-xl border bg-card p-4 hover:border-primary/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
				data-testid="apps-extra"
			>
				<span
					class="grid size-10 shrink-0 place-items-center rounded-lg bg-primary/10 text-primary"
					aria-hidden="true"
				>
					<Icon class="size-5" />
				</span>
				<span class="min-w-0 flex-1">
					<span class="flex items-center gap-1.5 text-sm font-semibold">
						{extra.title()}
						{#if extra.external}
							<ThemeIcon role="external-link" class="size-3.5 text-muted-foreground" />
						{/if}
					</span>
					<span class="mt-1 block text-sm text-muted-foreground">{extra.body()}</span>
				</span>
			</a>
		</li>
	{/each}
</ul>
