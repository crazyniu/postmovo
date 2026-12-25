<script lang="ts">
	// PostMovo fork: the page an API customer's end user opens from a connect
	// link. No PostMovo account is involved: the user picks a network, signs in
	// on the network's own page, and goes back to the customer's site.
	import { page } from '$app/state';
	import { onDestroy } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import StandaloneShell from '#lib/components/standalone-shell.svelte';
	import YouTubeBrand from '#lib/components/youtube-brand.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { serverWords } from '../server-words.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import {
		chooseAccounts,
		ConnectPageError,
		loadConnectPage,
		startConnecting,
		type ConnectPage
	} from './api.ts';

	const returnDelay = 3000;
	const token = $derived(page.params.token ?? '');

	let data = $state.raw<ConnectPage>();
	let loadFailure = $state<'invalid' | 'error' | ''>('');
	let busy = $state('');
	let actionFailure = $state('');
	let chosen = $state<string[]>([]);
	let returnTimer: ReturnType<typeof setTimeout> | undefined;

	const platforms = $derived(data?.platforms ?? []);
	const host = $derived(data?.return_host ?? '');
	/** Who asks for the channel: the site that sent the link, else the workspace. */
	const asker = $derived(host || (data?.workspace_name ?? ''));

	async function load() {
		try {
			data = await loadConnectPage(token);
			loadFailure = '';
			if (data.status === 'connected' && data.return_url) {
				clearTimeout(returnTimer);
				returnTimer = setTimeout(goBack, returnDelay);
			}
		} catch (cause) {
			loadFailure = cause instanceof ConnectPageError && cause.status === 404 ? 'invalid' : 'error';
		}
	}

	$effect(() => {
		if (token) void load();
	});

	onDestroy(() => clearTimeout(returnTimer));

	function goBack() {
		if (data?.return_url) window.location.assign(data.return_url);
	}

	async function start(platform: string) {
		busy = platform;
		actionFailure = '';
		try {
			window.location.assign(await startConnecting(token, platform));
		} catch (cause) {
			busy = '';
			await failed(cause);
		}
	}

	/** A link that ended in the meantime shows its end; anything else can be tried again. */
	async function failed(cause: unknown) {
		if (cause instanceof ConnectPageError && cause.status === 409) await load();
		else actionFailure = m.postmovo_connect_start_failed();
	}

	async function submitChoice() {
		if (!chosen.length) return;
		busy = 'selection';
		actionFailure = '';
		try {
			data = await chooseAccounts(token, chosen);
			if (data.status === 'connected' && data.return_url)
				returnTimer = setTimeout(goBack, returnDelay);
		} catch (cause) {
			await failed(cause);
		} finally {
			busy = '';
		}
	}

	function toggle(id: string, on: boolean) {
		chosen = on ? [...chosen, id] : chosen.filter((item) => item !== id);
	}

	const connectedTitle = $derived.by(() => {
		const accounts = data?.accounts ?? [];
		if (accounts.length > 1) return m.postmovo_channels_summary({ count: accounts.length });
		const name = accounts[0]?.username ?? getPlatformName(data?.platform ?? '');
		return m.postmovo_connect_done_title({ name });
	});

	const title = $derived.by(() => {
		if (loadFailure === 'invalid') return m.postmovo_connect_invalid_title();
		if (loadFailure) return m.postmovo_connect_load_failed();
		if (!data) return m.common_loading();
		switch (data.status) {
			case 'expired':
				return m.postmovo_connect_expired_title();
			case 'connected':
				return connectedTitle;
			case 'selecting':
				return m.postmovo_connect_choose_title();
		}
		if (platforms.length === 1) {
			return m.postmovo_connect_one_title({ network: getPlatformName(platforms[0]) });
		}
		return m.checkout_connect_account();
	});

	const description = $derived.by(() => {
		if (loadFailure === 'invalid') return m.postmovo_connect_invalid();
		if (loadFailure || !data) return undefined;
		switch (data.status) {
			case 'expired':
				return m.postmovo_connect_expired_ask({ name: asker });
			case 'connected':
				return host
					? m.postmovo_connect_returning({ site: host })
					: m.postmovo_connect_close_page();
			case 'selecting':
				if (data.platform === 'slack') return m.postmovo_slack_channel_selection();
				return m.postmovo_connect_choose({ network: getPlatformName(data.platform ?? '') });
		}
		if (!platforms.length) return m.postmovo_connect_none();
		if (platforms.length === 1) {
			return m.postmovo_connect_one({ site: asker, network: getPlatformName(platforms[0]) });
		}
		return m.postmovo_connect_intro({ site: asker });
	});
</script>

<svelte:head><title>{title}</title></svelte:head>

{#snippet connectedIcon()}<ThemeIcon role="check" class="size-7" />{/snippet}

<StandaloneShell
	{title}
	{description}
	icon={data?.status === 'connected' ? connectedIcon : undefined}
	loading={!data && !loadFailure}
>
	{#snippet lead()}
		{#if host}
			<p
				class="mx-auto mb-4 inline-flex max-w-full items-center gap-2 rounded-full border px-3 py-1 text-sm font-medium"
				data-testid="connect-site"
			>
				<ThemeIcon role="external-link" class="size-3.5 shrink-0 text-muted-foreground" />
				<span class="truncate">{host}</span>
			</p>
		{/if}
	{/snippet}

	<div class="grid gap-4" data-testid="connect-page" data-status={data?.status ?? loadFailure}>
		{#if loadFailure === 'error'}
			<Button class="min-h-11 w-full" onclick={load}>{m.common_retry()}</Button>
		{:else if data?.status === 'expired'}
			{#if host}
				<Button class="min-h-11 w-full" onclick={goBack}
					>{m.postmovo_connect_back({ site: host })}</Button
				>
			{/if}
		{:else if data?.status === 'connected'}
			{#if host}
				<Button class="min-h-11 w-full" onclick={goBack}>{m.postmovo_connect_return_now()}</Button>
			{/if}
		{:else if data?.status === 'selecting'}
			<ul class="max-h-96 divide-y overflow-y-auto rounded-xl border">
				{#each data.options ?? [] as option (option.id)}
					<li>
						<label class="flex min-h-14 cursor-pointer items-center gap-3 px-4 py-2">
							<Checkbox
								checked={chosen.includes(option.id)}
								onCheckedChange={(on) => toggle(option.id, on === true)}
							/>
							{#if option.avatar_url}
								<img src={option.avatar_url} alt="" class="size-8 rounded-full" />
							{/if}
							<span class="grid min-w-0 gap-0.5">
								<span class="truncate text-sm font-medium"
									>{option.display_name || option.username || option.id}</span
								>
								{#if option.description}
									<span class="truncate text-xs text-muted-foreground"
										>{serverWords(option.description)}</span
									>
								{/if}
							</span>
						</label>
					</li>
				{/each}
			</ul>
			{#if actionFailure}<InlineNotice tone="error" message={actionFailure} />{/if}
			<Button
				class="min-h-11 w-full"
				disabled={!chosen.length || busy !== ''}
				onclick={submitChoice}>{m.common_connect()}</Button
			>
		{:else if data}
			{#if data.status === 'failed' || actionFailure}
				<div data-testid="connect-failed">
					<InlineNotice tone="error" message={actionFailure || m.postmovo_connect_failed()} />
				</div>
			{/if}
			{#if platforms.length === 1}
				<Button class="min-h-11 w-full" disabled={busy !== ''} onclick={() => start(platforms[0])}>
					{m.postmovo_connect_continue({ network: getPlatformName(platforms[0]) })}
				</Button>
			{:else if platforms.length}
				<ul class="grid gap-2">
					{#each platforms as platform (platform)}
						<li class="flex min-h-14 items-center gap-3 rounded-xl border px-4 py-1.5">
							{#if platform === 'youtube'}
								<YouTubeBrand />
							{:else}
								<PlatformIcon {platform} class="size-6" />
							{/if}
							<span class="flex-1 text-sm font-medium">{getPlatformName(platform)}</span>
							<Button
								variant="outline"
								disabled={busy !== ''}
								aria-label={m.postmovo_connect_continue({ network: getPlatformName(platform) })}
								onclick={() => start(platform)}>{m.common_connect()}</Button
							>
						</li>
					{/each}
				</ul>
			{/if}
			{#if host}
				<Button variant="ghost" class="min-h-11 w-full" onclick={goBack}
					>{m.postmovo_connect_cancel({ site: host })}</Button
				>
			{/if}
		{/if}
		{#if data || loadFailure}
			<p class="flex items-center justify-center gap-1.5 text-xs text-muted-foreground">
				<ThemeIcon role="lock" class="size-3.5" />{m.postmovo_connect_secured({
					name: 'PostMovo'
				})}
			</p>
		{/if}
	</div>
</StandaloneShell>
