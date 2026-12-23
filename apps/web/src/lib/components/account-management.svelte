<script lang="ts">
	import { UserFacingError, toUserMessage } from '#lib/errors.ts';
	import { onDestroy, untrack } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { auth, type AuthIdentityToken } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { client, type ProviderInfo } from '#lib/api/client.ts';
	import type { AccountManagementProps } from '#lib/account-management.ts';
	import { Button } from '@openpost/ui/components/button';
	import PageLoading from '#lib/components/page-loading.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import CredentialConnectDialog from '#lib/components/credential-connect-dialog.svelte';
	import OAuthConfirmDialog from '#lib/components/oauth-confirm-dialog.svelte';
	import AccountSlackDialog from './account-slack-dialog.svelte';
	import CredentialNetworkDialog from '#lib/postmovo/credential-network-dialog.svelte';
	import FediverseConnectDialog from '#lib/components/fediverse-connect-dialog.svelte';
	import TelegramConnectionDialog from '#lib/components/telegram-connection-dialog.svelte';
	import AppToast from '#lib/components/app-toast.svelte';
	import {
		isConnectorProvider,
		providerHasNativeConnection,
		providerCanConnect,
		providerNeedsAdminSetup,
		providerReadiness,
		providerReadinessMessage,
		providerTitle
	} from './account-presentation';
	import { m } from '#lib/paraglide/messages.js';
	import { featureVisibilityQueryOptions } from '#lib/postmovo/shell.ts';
	import { offeredNetworks } from '#lib/postmovo/channel-networks.ts';
	import ConnectGrid from '#lib/postmovo/channels/connect-grid.svelte';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import { createPlanStanding } from '#lib/postmovo/billing/plan-standing.svelte.ts';
	import type { components } from '#lib/api/types.js';
	import {
		accountProvidersQueryOptions,
		OpenPostQueryError,
		openPostQueryKeys,
		workspaceAccountsQueryOptions
	} from '@openpost/query-catalog';
	import {
		accountCatalogQueryAPI,
		invalidateAccountMutationDependencies
	} from '#lib/query/accounts.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { queryClient } from '#lib/query/client.ts';

	type ProviderEntry = ProviderInfo;
	let {
		workspace,
		links,
		onContinue,
		onAccountsChanged,
		onConnected,
		startPlatform = ''
	}: AccountManagementProps = $props();

	let selectedWorkspaceId = $derived(workspace?.id ?? '');
	// Connecting an account is its own capability: a client may do it without
	// being able to author content.
	let canConnectWorkspace = $derived(workspace?.can_connect ?? workspace?.can_edit ?? false);

	const providersQuery = createQuery(
		() => accountProvidersQueryOptions(accountCatalogQueryAPI, selectedWorkspaceId),
		() => queryClient
	);
	const providersDenied = $derived(isAuthorizationError(providersQuery.error));
	const providerEntries = $derived(providersDenied ? [] : (providersQuery.data ?? []));
	const providersReady = $derived(providersQuery.data !== undefined && !providersDenied);
	const providersLoading = $derived(providersQuery.isPending);
	const providersLoadError = $derived(
		providersQuery.error ? toUserMessage(providersQuery.error, m.accounts_load_failed()) : ''
	);

	function isAuthorizationError(cause: unknown) {
		return cause instanceof OpenPostQueryError && (cause.status === 401 || cause.status === 403);
	}
	let compatModalOpen = $state(false);
	let compatModalProvider = $state<'mastodon' | 'pixelfed'>('mastodon');
	let customCompatInstance = $state('');
	let customCompatLoading = $state(false);
	let compatError = $state('');
	function compatProvidersFor(provider: 'mastodon' | 'pixelfed') {
		return providerEntries.filter((entry) => entry.platform === provider);
	}
	let connectionProviderEntries = $derived.by(() => {
		const entries: typeof providerEntries = [];
		for (const provider of providerEntries) {
			if (provider.platform !== 'mastodon' && provider.platform !== 'pixelfed') {
				entries.push(provider);
				continue;
			}
			const siblings = compatProvidersFor(provider.platform);
			const preferred = siblings.find(isCustomCompatProvider) ?? siblings[0];
			if (provider === preferred) entries.push(provider);
		}
		return entries;
	});
	let fediverseModalOpen = $state(false);
	let fediverseProvider = $state<'peertube' | 'lemmy' | 'piefed'>('peertube');
	let fediverseInstance = $state('');
	let fediverseUsername = $state('');
	let fediversePassword = $state('');
	let fediverseChannel = $state('');
	let fediverseLoading = $state(false);
	let fediverseError = $state('');
	let fediverseChannels = $state<{ id: string; display_name?: string | null }[]>([]);
	let fediverseConnectionID = $state('');
	let toastMessage = $state('');
	let toastActionHref = $state('');
	let toastActionLabel = $state('');
	let toastTone = $state<'neutral' | 'error'>('neutral');
	let lastFailedProvider = $state.raw<ProviderEntry | null>(null);
	let lastFailedMessage = $state('');
	let connectingInstallationID = $state('');

	let blueskyModalOpen = $state(false);
	let blueskyHandle = $state('');
	let blueskyAppPassword = $state('');
	let blueskyLoading = $state(false);
	let blueskyError = $state('');
	let devnullModalOpen = $state(false);
	let devnullUsername = $state('');
	let devnullPrivateKey = $state('');
	let devnullLoading = $state(false);
	let devnullError = $state('');
	let discordModalOpen = $state(false);
	let telegramModalOpen = $state(false);
	let discordWebhookUrl = $state('');
	let discordLoading = $state(false);
	let discordError = $state('');
	let oauthConfirmOpen = $state(false);
	let oauthConfirmProvider = $state.raw<ProviderEntry | null>(null);
	let slackRequest = $state.raw<ConnectionRequest | null>(null);
	let credentialRequest = $state.raw<{
		request: ConnectionRequest;
		provider: ProviderEntry;
	} | null>(null);

	let activeAccountScope = '';
	let connectionMutationSequence = 0;
	type ConnectionRequest = {
		workspaceID: string;
		identity: AuthIdentityToken;
		sequence: number;
	};

	function actorIsCurrent(identity: AuthIdentityToken) {
		return auth.isIdentityCurrent(identity);
	}

	function beginConnectionRequest(): ConnectionRequest | null {
		const workspaceID = selectedWorkspaceId;
		const identity = auth.captureIdentity();
		if (!workspaceID || !identity) return null;
		return { workspaceID, identity, sequence: ++connectionMutationSequence };
	}

	function isCurrentConnectionRequest(request: ConnectionRequest): boolean {
		return (
			request.sequence === connectionMutationSequence &&
			selectedWorkspaceId === request.workspaceID &&
			actorIsCurrent(request.identity)
		);
	}

	function clearToast() {
		toastMessage = '';
		toastActionHref = '';
		toastActionLabel = '';
		toastTone = 'neutral';
	}

	function showToast(
		message: string,
		action?: { href: string; label: string },
		tone: 'neutral' | 'error' = 'error'
	) {
		toastMessage = message;
		toastActionHref = action?.href ?? '';
		toastActionLabel = action?.label ?? '';
		toastTone = tone;
	}

	function connectErrorMessage(error: Error, fallback: string): string {
		const message = error.message.trim();
		if (/failed to resolve instance_url host/i.test(message)) {
			return m.accounts_mastodon_connection_start_failed();
		}
		if (
			/x auth url generation failed|oauth1 .*request token failed|callback url not approved/i.test(
				message
			)
		) {
			return m.accounts_x_connection_start_failed();
		}
		// Thrown errors here carry a translated context; their cause holds the API problem.
		return toUserMessage(error, message || fallback);
	}

	function showConnectError(
		error: Error,
		fallback: string = m.accounts_connect_failed(),
		provider: ProviderEntry | null = null
	) {
		const message = connectErrorMessage(error, fallback);
		const lower = message.toLowerCase();
		const needsBilling = lower.includes('subscription') || lower.includes('social account limit');
		// Only Organization owners and admins can open Plan & usage.
		const organizationRole = workspaceCtx.currentWorkspace?.organization_role;
		const canOpenPlan = organizationRole === 'owner' || organizationRole === 'admin';
		lastFailedProvider = provider ?? lastFailedProvider;
		lastFailedMessage = message;
		showToast(
			message,
			needsBilling && canOpenPlan
				? { href: links.billingHref, label: m.common_open_billing() }
				: undefined
		);
	}

	function clearConnectionFailure() {
		lastFailedProvider = null;
		lastFailedMessage = '';
	}

	async function loadProviders() {
		const workspaceID = selectedWorkspaceId;
		const result = await providersQuery.refetch();
		if (result.isSuccess && selectedWorkspaceId === workspaceID) clearConnectionFailure();
	}

	// PostMovo fork: customers never see the networks waiting for the operator's
	// setup.
	const postmovoVisibility = createQuery(() => featureVisibilityQueryOptions());
	const offeredProviderEntries = $derived(
		offeredNetworks(connectionProviderEntries, postmovoVisibility.data?.hidden)
	);
	let directProviders = $derived(
		offeredProviderEntries.filter((provider) => !providerNeedsAdminSetup(provider))
	);
	// PostMovo fork: networks still reviewing PostMovo's app close the grid.
	const comingSoonProviders = $derived(
		offeredProviderEntries.filter((provider) => provider.status === 'planned')
	);

	let discordBotConfigured = $derived(
		providerEntries
			.find((provider) => provider.platform === 'discord')
			?.configured_connection_modes?.includes('bot') ?? false
	);

	async function refreshAccountsAfterMutation(workspaceID: string, identity: AuthIdentityToken) {
		if (!actorIsCurrent(identity)) return;
		await invalidateAccountMutationDependencies(queryClient, workspaceID);
		if (!actorIsCurrent(identity)) return;
		try {
			await queryClient.fetchQuery(workspaceAccountsQueryOptions(queryAPI, workspaceID));
		} catch {
			// The connection itself succeeded; the next reader loads the list again.
			if (!actorIsCurrent(identity)) return;
			queryClient.removeQueries({
				queryKey: openPostQueryKeys.accounts(workspaceID),
				exact: true
			});
		}
	}

	// PostMovo fork: a channel's Refresh connection goes straight to its
	// network's sign-in once the providers load.
	let startedPlatform = '';
	$effect(() => {
		if (!startPlatform || startedPlatform === startPlatform) return;
		const provider = providerEntries.find((entry) => entry.platform === startPlatform);
		if (!provider) return;
		startedPlatform = startPlatform;
		untrack(() => connectProvider(provider));
	});

	onDestroy(() => {
		connectionMutationSequence += 1;
	});

	$effect(() => {
		const workspaceID = selectedWorkspaceId;
		if (workspaceID !== activeAccountScope) {
			activeAccountScope = workspaceID;
			connectionMutationSequence += 1;
			oauthConfirmOpen = false;
			slackRequest = null;
			credentialRequest = null;
			blueskyModalOpen = false;
			blueskyLoading = false;
			blueskyError = '';
			discordModalOpen = false;
			telegramModalOpen = false;
			discordLoading = false;
			discordError = '';
			compatModalOpen = false;
			customCompatLoading = false;
			compatError = '';
			fediverseModalOpen = false;
			fediverseLoading = false;
			fediverseError = '';
			fediverseChannels = [];
			fediverseConnectionID = '';
			connectingInstallationID = '';
		}
	});

	async function connectTwitter() {
		const request = beginConnectionRequest();
		if (!request) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		try {
			const { data, error: err } = await client.GET('/accounts/{platform}/auth-url', {
				params: {
					path: { platform: 'x' },
					query: {
						workspace_id: request.workspaceID
					}
				}
			});
			if (!isCurrentConnectionRequest(request)) return;
			if (err) throw new Error(m.accounts_x_connection_start_failed(), { cause: err });
			if (!data?.url) throw new UserFacingError(m.accounts_x_connection_start_failed());
			clearConnectionFailure();
			onContinue({
				kind: 'external-oauth',
				url: data.url,
				workspaceID: request.workspaceID
			});
		} catch (e) {
			if (!isCurrentConnectionRequest(request)) return;
			const provider = providerEntries.find((entry) => entry.platform === 'x') ?? null;
			showConnectError(
				e instanceof Error ? e : new Error(m.accounts_connect_failed()),
				undefined,
				provider
			);
		}
	}

	type CompatConnectionOptions = {
		serverName?: string;
		instanceURL?: string;
	};

	async function connectCompat(
		provider: 'mastodon' | 'pixelfed',
		options: CompatConnectionOptions
	) {
		const request = beginConnectionRequest();
		if (!request) {
			throw new UserFacingError(m.accounts_create_workspace_first());
		}

		const { data, error: err } = await client.GET('/accounts/{platform}/auth-url', {
			params: {
				path: { platform: provider },
				query: {
					workspace_id: request.workspaceID,
					server_name: options.serverName,
					instance_url: options.instanceURL
				}
			}
		});
		if (!isCurrentConnectionRequest(request)) return;
		if (err) throw new Error(m.accounts_connect_failed(), { cause: err });
		if (!data?.url) throw new UserFacingError(m.accounts_connect_failed());
		onContinue({
			kind: 'external-oauth',
			url: data.url,
			workspaceID: request.workspaceID,
			fediverse: { provider, ...options }
		});
	}

	async function connectCustomCompat() {
		const options = compatConnectionOptions();
		if (!options) return;
		customCompatLoading = true;
		compatError = '';
		try {
			await connectCompat(compatModalProvider, options);
		} catch (e) {
			compatError = connectErrorMessage(
				e instanceof Error ? e : new Error(m.accounts_connect_failed()),
				m.accounts_connect_failed()
			);
		} finally {
			customCompatLoading = false;
		}
	}

	function openFediverseModal(provider: 'peertube' | 'lemmy' | 'piefed') {
		if (!selectedWorkspaceId) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		clearToast();
		fediverseProvider = provider;
		fediverseInstance = '';
		fediverseUsername = '';
		fediversePassword = '';
		fediverseChannel = '';
		fediverseError = '';
		fediverseChannels = [];
		fediverseConnectionID = '';
		fediverseModalOpen = true;
	}

	async function finishConnection(
		request: ConnectionRequest,
		data: components['schemas']['AccountConnectionResponse'] | undefined,
		close: () => void
	) {
		await refreshAccountsAfterMutation(request.workspaceID, request.identity);
		if (!isCurrentConnectionRequest(request)) return;
		close();
		onAccountsChanged();
		onConnected(data?.account_ids ?? []);
	}

	async function submitFediverseLogin() {
		if (!fediverseInstance.trim() || !fediverseUsername.trim() || !fediversePassword.trim()) {
			fediverseError = m.accounts_fediverse_fields_required();
			return;
		}
		const request = beginConnectionRequest();
		if (!request) return;
		const workspaceID = request.workspaceID;
		const isCurrentRequest = () => isCurrentConnectionRequest(request);
		fediverseLoading = true;
		fediverseError = '';
		try {
			const loginBody = {
				workspace_id: workspaceID,
				instance_url: fediverseInstance.trim(),
				username: fediverseUsername.trim(),
				password: fediversePassword,
				channel: fediverseChannel.trim() || undefined
			};
			const loginResult =
				fediverseProvider === 'peertube'
					? await client.POST('/accounts/peertube/login', { body: loginBody })
					: fediverseProvider === 'lemmy'
						? await client.POST('/accounts/lemmy/login', { body: loginBody })
						: await client.POST('/accounts/piefed/login', { body: loginBody });
			const { data, error: err } = loginResult;
			if (err) throw new Error(m.accounts_login_failed(), { cause: err });
			if (!isCurrentRequest()) return;
			if (data?.selection_required && data?.connection_id) {
				fediverseChannels = (data.options ?? []).map((option) => ({
					id: option.id,
					display_name: option.display_name ?? option.username ?? option.id
				}));
				fediverseConnectionID = data.connection_id;
				return;
			}
			await finishConnection(request, data, () => {
				fediverseModalOpen = false;
			});
		} catch (e) {
			if (!isCurrentRequest()) return;
			fediverseError = toUserMessage(e, m.accounts_login_failed());
		} finally {
			if (isCurrentRequest()) fediverseLoading = false;
		}
	}

	async function submitFediverseChannel(channelID: string) {
		if (!fediverseConnectionID) {
			fediverseError = m.accounts_fediverse_channel_required();
			return;
		}
		const request = beginConnectionRequest();
		if (!request) return;
		const isCurrentRequest = () => isCurrentConnectionRequest(request);
		fediverseLoading = true;
		fediverseError = '';
		try {
			const { data, error: err } = await client.POST(
				'/accounts/selections/{connection_id}/complete',
				{
					params: { path: { connection_id: fediverseConnectionID } },
					body: { selection_id: channelID }
				}
			);
			if (err) throw new Error(m.accounts_login_failed(), { cause: err });
			await finishConnection(request, data, () => {
				fediverseModalOpen = false;
			});
		} catch (e) {
			if (!isCurrentRequest()) return;
			fediverseError = toUserMessage(e, m.accounts_login_failed());
		} finally {
			if (isCurrentRequest()) fediverseLoading = false;
		}
	}

	function connectBluesky() {
		if (!selectedWorkspaceId) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		clearToast();
		blueskyHandle = '';
		blueskyAppPassword = '';
		blueskyError = '';
		blueskyModalOpen = true;
	}

	function connectDevNull() {
		if (!selectedWorkspaceId) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		clearToast();
		devnullUsername = '';
		devnullPrivateKey = '';
		devnullError = '';
		devnullModalOpen = true;
	}

	async function submitBlueskyLogin() {
		if (!blueskyHandle.trim() || !blueskyAppPassword.trim()) {
			blueskyError = m.accounts_bluesky_fields_required();
			return;
		}

		const request = beginConnectionRequest();
		if (!request) return;
		const workspaceID = request.workspaceID;
		const isCurrentRequest = () => isCurrentConnectionRequest(request);
		blueskyLoading = true;
		blueskyError = '';

		try {
			const { data, error: err } = await client.POST('/accounts/bluesky/login', {
				body: {
					workspace_id: workspaceID,
					handle: blueskyHandle.trim(),
					app_password: blueskyAppPassword.trim()
				}
			});
			if (err) throw new Error(m.accounts_login_failed(), { cause: err });
			await finishConnection(request, data, () => {
				blueskyModalOpen = false;
			});
		} catch (e) {
			if (!isCurrentRequest()) return;
			blueskyError = toUserMessage(e, m.accounts_login_failed());
		} finally {
			if (isCurrentRequest()) blueskyLoading = false;
		}
	}

	async function submitDevNullLogin() {
		if (!devnullUsername.trim() || !devnullPrivateKey.trim()) {
			devnullError = m.accounts_devnull_fields_required();
			return;
		}

		const request = beginConnectionRequest();
		if (!request) return;
		const workspaceID = request.workspaceID;
		const isCurrentRequest = () => isCurrentConnectionRequest(request);
		devnullLoading = true;
		devnullError = '';

		try {
			const { data, error: err } = await client.POST('/accounts/devnull/login', {
				body: {
					workspace_id: workspaceID,
					username: devnullUsername.trim(),
					private_key: devnullPrivateKey.trim()
				}
			});
			if (err) throw new Error(m.accounts_login_failed(), { cause: err });
			await finishConnection(request, data, () => {
				devnullModalOpen = false;
				devnullPrivateKey = '';
			});
		} catch (e) {
			if (!isCurrentRequest()) return;
			devnullError = toUserMessage(e, m.accounts_login_failed());
		} finally {
			if (isCurrentRequest()) devnullLoading = false;
		}
	}

	function connectDiscord() {
		if (!selectedWorkspaceId) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		clearToast();
		discordWebhookUrl = '';
		discordError = '';
		discordModalOpen = true;
	}

	async function connectDiscordBot() {
		discordModalOpen = false;
		await connectOAuthProvider('discord');
	}

	async function submitDiscordWebhook() {
		if (!discordWebhookUrl.trim()) {
			discordError = m.accounts_discord_url_required();
			return;
		}
		const request = beginConnectionRequest();
		if (!request) return;
		const workspaceID = request.workspaceID;
		const isCurrentRequest = () => isCurrentConnectionRequest(request);
		discordLoading = true;
		discordError = '';
		try {
			const { data, error: err } = await client.POST('/accounts/discord/webhook', {
				body: {
					workspace_id: workspaceID,
					webhook_url: discordWebhookUrl.trim()
				}
			});
			if (err) throw new Error(m.accounts_connect_failed(), { cause: err });
			await finishConnection(request, data, () => {
				discordModalOpen = false;
			});
		} catch (requestError) {
			if (!isCurrentRequest()) return;
			discordError = connectErrorMessage(
				requestError instanceof Error
					? requestError
					: new Error(m.accounts_discord_verify_failed()),
				m.accounts_discord_verify_failed()
			);
		} finally {
			if (isCurrentRequest()) discordLoading = false;
		}
	}

	async function connectOAuthProvider(
		platform: string,
		connectionMode?: 'oauth' | 'instagram_login'
	) {
		const request = beginConnectionRequest();
		if (!request) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		try {
			const { data, error: err } = await client.GET('/accounts/{platform}/auth-url', {
				params: {
					path: { platform },
					query: {
						workspace_id: request.workspaceID,
						connection_mode: connectionMode
					}
				}
			});
			if (!isCurrentConnectionRequest(request)) return;
			if (err) throw new Error(m.accounts_connect_failed(), { cause: err });
			if (!data?.url) throw new UserFacingError(m.accounts_connect_failed());
			clearConnectionFailure();
			onContinue({
				kind: 'external-oauth',
				url: data.url,
				workspaceID: request.workspaceID
			});
		} catch (e) {
			if (!isCurrentConnectionRequest(request)) return;
			const provider = providerEntries.find((entry) => entry.platform === platform) ?? null;
			showConnectError(
				e instanceof Error ? e : new Error(m.accounts_connect_failed()),
				undefined,
				provider
			);
		}
	}

	function providerKey(provider: ProviderEntry): string {
		return provider.installation_id || provider.platform;
	}

	function providerTestID(provider: ProviderEntry): string {
		return provider.installation_id || provider.platform;
	}

	function providerActionEnabled(provider: ProviderEntry): boolean {
		return (
			connectingInstallationID !== provider.installation_id &&
			(providerCanConnect(provider) || providerReadiness(provider).action === 'retry')
		);
	}

	// PostMovo fork: a network the plan leaves out, or any network once the
	// plan's channels are full, opens the plans instead of the sign-in.
	const connectPlan = createPlanStanding(() => selectedWorkspaceId);
	const planChannelsFull = $derived(
		connectPlan.enabled &&
			connectPlan.channelLimit !== undefined &&
			(connectPlan.usedChannels ?? 0) >= connectPlan.channelLimit
	);
	function planNote(provider: ProviderEntry): string {
		if (provider.platform === 'x' && !connectPlan.xAllowed) return m.postmovo_plan_x_paid();
		return '';
	}

	function handleProviderAction(provider: ProviderEntry) {
		if (planNote(provider) || planChannelsFull) {
			planDialog.show();
			return;
		}
		if (providerCanConnect(provider)) {
			connectProvider(provider);
			return;
		}
		if (providerReadiness(provider).action === 'retry') {
			clearConnectionFailure();
			void loadProviders();
		}
	}

	function isCustomCompatProvider(provider: ProviderEntry): boolean {
		return (
			(provider.platform === 'mastodon' || provider.platform === 'pixelfed') &&
			providerCanConnect(provider) &&
			!provider.instance_url
		);
	}

	function compatHost(value: string): string {
		try {
			const url = new URL(value.includes('://') ? value : `https://${value}`);
			return url.host.toLowerCase();
		} catch {
			return '';
		}
	}

	function compatConnectionOptions(): CompatConnectionOptions | null {
		const instance = customCompatInstance.trim();
		if (!instance) {
			compatError =
				compatModalProvider === 'pixelfed'
					? m.accounts_enter_pixelfed_instance()
					: m.accounts_enter_mastodon_instance();
			return null;
		}

		const instanceHost = compatHost(instance);
		const configuredProvider = compatProvidersFor(compatModalProvider).find(
			(provider) =>
				(provider.instance_url && compatHost(provider.instance_url) === instanceHost) ||
				provider.name?.toLowerCase() === instance.toLowerCase()
		);
		if (configuredProvider) {
			return {
				serverName: configuredProvider.name || configuredProvider.instance_url
			};
		}

		if (compatProvidersFor(compatModalProvider).some(isCustomCompatProvider)) {
			return { instanceURL: instance };
		}

		compatError =
			compatModalProvider === 'pixelfed'
				? m.accounts_pixelfed_instance_unavailable()
				: m.accounts_mastodon_instance_unavailable();
		return null;
	}

	function openCompatModal(provider: 'mastodon' | 'pixelfed') {
		if (!selectedWorkspaceId) {
			showToast(m.accounts_create_workspace_first());
			return;
		}
		clearToast();
		compatModalProvider = provider;
		customCompatInstance = '';
		compatError = '';
		compatModalOpen = true;
	}

	async function openCompatCode() {
		const options = compatConnectionOptions();
		if (!options) return;
		const request = beginConnectionRequest();
		if (!request) {
			compatError = m.accounts_create_workspace_first();
			return;
		}

		const query = {
			workspace_id: request.workspaceID,
			server_name: options.serverName,
			instance_url: options.instanceURL
		};

		try {
			const { error: err } = await client.GET('/accounts/{platform}/auth-url', {
				params: { path: { platform: compatModalProvider }, query }
			});
			if (!isCurrentConnectionRequest(request)) return;
			if (err) {
				throw new Error(
					compatModalProvider === 'pixelfed'
						? m.accounts_pixelfed_connection_start_failed()
						: m.accounts_mastodon_connection_start_failed(),
					{ cause: err }
				);
			}
			onContinue({
				kind: 'fediverse-code',
				href:
					compatModalProvider === 'pixelfed'
						? links.pixelfedCallbackHref
						: links.mastodonCallbackHref,
				workspaceID: request.workspaceID,
				fediverse: { provider: compatModalProvider, ...options }
			});
		} catch (e) {
			if (!isCurrentConnectionRequest(request)) return;
			compatError = connectErrorMessage(
				e instanceof Error ? e : new Error(m.accounts_connect_failed()),
				m.accounts_connect_failed()
			);
		}
	}

	function usesRedirectOAuth(provider: ProviderEntry): boolean {
		return provider.auth_mode === 'oauth';
	}

	function connectProvider(provider: ProviderEntry) {
		if (!providerCanConnect(provider)) return;
		clearConnectionFailure();
		// Only a real choice gets a step of its own; every other network goes
		// straight to its sign-in, as on Buffer.
		if (
			!isConnectorProvider(provider) &&
			(provider.platform === 'instagram' || provider.zernio_available)
		) {
			oauthConfirmProvider = provider;
			oauthConfirmOpen = true;
			return;
		}
		beginProviderConnection(provider);
	}

	function confirmOAuthConnection(connectionMode?: 'oauth' | 'instagram_login') {
		const provider = oauthConfirmProvider;
		if (!provider || !providerHasNativeConnection(provider)) return;
		oauthConfirmOpen = false;
		beginProviderConnection(provider, connectionMode);
	}

	async function connectZernio(method?: 'facebook_login') {
		const provider = oauthConfirmProvider;
		if (!canConnectWorkspace || !provider?.zernio_available || $auth.sessionExpired) return;
		const request = beginConnectionRequest();
		if (!request) return;
		oauthConfirmOpen = false;
		try {
			const { data, error } = await client.POST('/accounts/zernio/connect', {
				body: {
					workspace_id: request.workspaceID,
					platform: provider.platform,
					...(method && { login_method: method })
				},
				cache: 'no-store'
			});
			if (!isCurrentConnectionRequest(request) || $auth.sessionExpired || !canConnectWorkspace)
				return;
			if (error || !data?.auth_url || new URL(data.auth_url).protocol !== 'https:') {
				throw new Error();
			}
			onContinue({
				kind: 'external-oauth',
				url: data.auth_url,
				workspaceID: request.workspaceID
			});
		} catch {
			if (!isCurrentConnectionRequest(request)) return;
			showConnectError(
				new UserFacingError(m.accounts_zernio_connect_failed()),
				undefined,
				provider
			);
		}
	}

	function beginProviderConnection(
		provider: ProviderEntry,
		connectionMode?: 'oauth' | 'instagram_login'
	) {
		if (isConnectorProvider(provider)) {
			void connectConnector(provider);
			return;
		}
		if (provider.auth_mode === 'credentials') {
			const request = beginConnectionRequest();
			credentialRequest = request ? { request, provider } : null;
			return;
		}
		switch (provider.platform) {
			case 'x':
				connectTwitter();
				break;
			case 'mastodon':
				openCompatModal('mastodon');
				break;
			case 'pixelfed':
				openCompatModal('pixelfed');
				break;
			case 'peertube':
				openFediverseModal('peertube');
				break;
			case 'lemmy':
				openFediverseModal('lemmy');
				break;
			case 'piefed':
				openFediverseModal('piefed');
				break;
			case 'bluesky':
				connectBluesky();
				break;
			case 'devnull':
				connectDevNull();
				break;
			case 'discord':
				connectDiscord();
				break;
			case 'slack':
				slackRequest = beginConnectionRequest();
				break;
			case 'telegram':
				telegramModalOpen = true;
				break;
			default:
				if (usesRedirectOAuth(provider)) {
					void connectOAuthProvider(provider.platform, connectionMode);
				}
		}
	}

	async function connectConnector(provider: ProviderEntry) {
		if (!selectedWorkspaceId || !provider.installation_id) {
			showToast(m.accounts_connect_failed());
			return;
		}
		const request = beginConnectionRequest();
		if (!request) return;
		const workspaceID = request.workspaceID;
		const installationID = provider.installation_id;
		const isCurrentRequest = () => isCurrentConnectionRequest(request);
		connectingInstallationID = installationID;
		try {
			const { data, error: requestError } = await client.POST(
				'/accounts/connectors/{installation_id}/connections',
				{
					params: { path: { installation_id: installationID } },
					body: { workspace_id: workspaceID }
				}
			);
			if (requestError) throw new Error(m.accounts_connect_failed(), { cause: requestError });
			await refreshAccountsAfterMutation(workspaceID, request.identity);
			if (!isCurrentRequest()) return;
			clearConnectionFailure();
			onAccountsChanged();
			showToast(
				m.accounts_connector_connected({
					count: data?.account_ids?.length ?? 0
				}),
				undefined,
				'neutral'
			);
		} catch (requestError) {
			if (!isCurrentRequest()) return;
			showConnectError(
				requestError instanceof Error ? requestError : new Error(m.accounts_connect_failed()),
				m.accounts_connect_failed(),
				provider
			);
		} finally {
			if (isCurrentRequest()) connectingInstallationID = '';
		}
	}
</script>

{#if toastMessage}
	<AppToast
		message={toastMessage}
		tone={toastTone}
		onDismiss={clearToast}
		dismissLabel={m.common_dismiss()}
		actionHref={toastActionHref || undefined}
		actionLabel={toastActionLabel || undefined}
	/>
{/if}

{#if canConnectWorkspace}
	<div>
		{#if providersLoadError}
			<div data-testid="providers-load-error" class="mb-4">
				<InlineNotice tone={providersReady ? 'warning' : 'error'} message={providersLoadError}>
					{#snippet actions()}
						<Button
							variant="outline"
							size="sm"
							onclick={() => void loadProviders()}
							disabled={providersLoading}
						>
							{m.common_retry()}
						</Button>
					{/snippet}
				</InlineNotice>
			</div>
		{/if}
		{#if lastFailedMessage}
			<div data-testid="provider-connection-error" class="mb-4">
				<InlineNotice tone="error" message={lastFailedMessage}>
					{#snippet actions()}
						<div class="flex gap-2">
							{#if lastFailedProvider && providerCanConnect(lastFailedProvider)}
								<Button size="sm" onclick={() => handleProviderAction(lastFailedProvider!)}>
									{m.common_retry()}
								</Button>
							{:else}
								<Button
									variant="outline"
									size="sm"
									onclick={() => void loadProviders()}
									disabled={providersLoading}
								>
									{m.common_retry()}
								</Button>
							{/if}
							<Button variant="ghost" size="sm" onclick={clearConnectionFailure}>
								{m.common_dismiss()}
							</Button>
						</div>
					{/snippet}
				</InlineNotice>
			</div>
		{/if}
		{#if providersLoading && !providersReady}
			<PageLoading layout="grid" label={m.common_loading()} items={4} />
		{:else if providersReady && providerEntries.length > 0}
			{#if directProviders.length > 0}
				<!-- PostMovo fork: the connect dialog offers networks as a grid. -->
				{#if planChannelsFull}
					<div class="mb-3" data-testid="connect-plan-full">
						<InlineNotice
							tone="info"
							message={m.postmovo_plan_channels_full({ count: connectPlan.channelLimit ?? 0 })}
						/>
					</div>
				{/if}
				<ConnectGrid
					providers={[...directProviders, ...comingSoonProviders]}
					key={providerKey}
					testId={providerTestID}
					title={providerTitle}
					enabled={providerActionEnabled}
					connecting={(provider) =>
						Boolean(connectingInstallationID) &&
						connectingInstallationID === provider.installation_id}
					note={(provider) =>
						planNote(provider) ||
						(provider.status === 'planned'
							? m.accounts_provider_planned()
							: !provider.zernio_available && !providerReadiness(provider).quiet
								? providerReadinessMessage(provider)
								: '')}
					onselect={handleProviderAction}
				/>
			{/if}
		{/if}
	</div>
{/if}

<OAuthConfirmDialog
	bind:open={oauthConfirmOpen}
	provider={oauthConfirmProvider}
	title={oauthConfirmProvider
		? providerTitle(oauthConfirmProvider)
		: m.accounts_callback_social_account()}
	onConfirm={confirmOAuthConnection}
	onZernio={connectZernio}
	onRetry={() => {
		oauthConfirmOpen = false;
		void loadProviders();
	}}
/>

{#if slackRequest && canConnectWorkspace && $auth.user?.id === slackRequest.identity.userID}
	{@const request = slackRequest}
	<AccountSlackDialog
		workspaceID={request.workspaceID}
		isCurrent={() => isCurrentConnectionRequest(request)}
		onClose={() => (slackRequest = null)}
		onConnected={(connection) => finishConnection(request, connection, () => (slackRequest = null))}
	/>
{/if}
{#if credentialRequest && canConnectWorkspace && $auth.user?.id === credentialRequest.request.identity.userID}
	{@const { request, provider } = credentialRequest}
	<CredentialNetworkDialog
		workspaceID={request.workspaceID}
		{provider}
		isCurrent={() => isCurrentConnectionRequest(request)}
		onClose={() => (credentialRequest = null)}
		onConnected={(connection) =>
			finishConnection(request, connection, () => (credentialRequest = null))}
	/>
{/if}
<CredentialConnectDialog
	bind:open={compatModalOpen}
	title={compatModalProvider === 'pixelfed'
		? m.accounts_connect_pixelfed()
		: m.accounts_connect_mastodon()}
	fields={[
		{
			id: `${compatModalProvider}-server`,
			label:
				compatModalProvider === 'pixelfed'
					? m.accounts_mastodon_server_address()
					: m.accounts_mastodon_server_address(),
			placeholder: compatModalProvider === 'pixelfed' ? 'pixelfed.social' : 'mastodon.social',
			autocomplete: 'url',
			get value() {
				return customCompatInstance;
			},
			set value(next) {
				customCompatInstance = next;
			}
		}
	]}
	loading={customCompatLoading}
	error={compatError}
	onSubmit={connectCustomCompat}
	onErrorDismiss={() => (compatError = '')}
>
	<!-- PostMovo: no code to paste when the server sends people back by itself. -->
	{#snippet actions()}
		{#if !compatProvidersFor(compatModalProvider).some(usesRedirectOAuth)}
			<Button
				variant="ghost"
				type="button"
				class="sm:order-first sm:me-auto"
				onclick={openCompatCode}
			>
				{m.accounts_use_code()}
			</Button>
		{/if}
	{/snippet}
</CredentialConnectDialog>

<FediverseConnectDialog
	bind:open={fediverseModalOpen}
	provider={fediverseProvider}
	bind:instance={fediverseInstance}
	bind:username={fediverseUsername}
	bind:password={fediversePassword}
	bind:channel={fediverseChannel}
	loading={fediverseLoading}
	error={fediverseError}
	channels={fediverseChannels}
	connectionID={fediverseConnectionID}
	onSubmit={submitFediverseLogin}
	onChannel={submitFediverseChannel}
	onErrorDismiss={() => (fediverseError = '')}
/>

<CredentialConnectDialog
	bind:open={blueskyModalOpen}
	title={m.accounts_connect_bluesky()}
	description={m.accounts_bluesky_description()}
	descriptionHref="https://bsky.app/settings/app-passwords"
	fields={[
		{
			id: 'bluesky-handle',
			label: m.accounts_handle(),
			placeholder: 'user.bsky.social',
			autocomplete: 'username',
			get value() {
				return blueskyHandle;
			},
			set value(next) {
				blueskyHandle = next;
			}
		},
		{
			id: 'bluesky-password',
			label: m.accounts_app_password(),
			kind: 'password',
			placeholder: 'xxxx-xxxx-xxxx-xxxx',
			get value() {
				return blueskyAppPassword;
			},
			set value(next) {
				blueskyAppPassword = next;
			}
		}
	]}
	loading={blueskyLoading}
	error={blueskyError}
	onSubmit={submitBlueskyLogin}
	onErrorDismiss={() => (blueskyError = '')}
/>

<CredentialConnectDialog
	bind:open={devnullModalOpen}
	title={m.accounts_connect_devnull()}
	description={m.accounts_devnull_description()}
	fields={[
		{
			id: 'devnull-username',
			label: m.common_username(),
			placeholder: 'octocat',
			autocomplete: 'username',
			get value() {
				return devnullUsername;
			},
			set value(next) {
				devnullUsername = next;
			}
		},
		{
			id: 'devnull-private-key',
			label: m.accounts_devnull_private_key(),
			kind: 'textarea',
			placeholder: m.accounts_devnull_private_key_placeholder(),
			get value() {
				return devnullPrivateKey;
			},
			set value(next) {
				devnullPrivateKey = next;
			}
		}
	]}
	loading={devnullLoading}
	error={devnullError}
	onSubmit={submitDevNullLogin}
	onErrorDismiss={() => (devnullError = '')}
/>

{#if telegramModalOpen && selectedWorkspaceId}
	{#key selectedWorkspaceId}
		<TelegramConnectionDialog
			workspaceID={selectedWorkspaceId}
			onClose={() => (telegramModalOpen = false)}
			onRefresh={async () => {
				const identity = auth.captureIdentity();
				if (identity) await refreshAccountsAfterMutation(selectedWorkspaceId, identity);
			}}
		/>
	{/key}
{/if}

<CredentialConnectDialog
	bind:open={discordModalOpen}
	wide
	title={m.accounts_oauth_confirm_title({ platform: 'Discord' })}
	description={discordBotConfigured
		? m.accounts_discord_bot_description()
		: m.accounts_discord_description()}
	submitVariant={discordBotConfigured ? 'outline' : 'default'}
	fields={[
		{
			id: 'discord-webhook-url',
			label: m.accounts_discord_webhook_url(),
			kind: 'password',
			placeholder: 'https://discord.com/api/webhooks/…',
			help: m.accounts_discord_url_help(),
			get value() {
				return discordWebhookUrl;
			},
			set value(next) {
				discordWebhookUrl = next;
			}
		}
	]}
	loading={discordLoading}
	loadingLabel={m.common_verifying()}
	error={discordError}
	onSubmit={() => void submitDiscordWebhook()}
	onErrorDismiss={() => (discordError = '')}
>
	{#snippet intro()}
		{#if discordBotConfigured}
			<Button class="w-full" type="button" onclick={connectDiscordBot}>
				{m.accounts_connect_discord_bot()}
			</Button>
			<p
				class="flex items-center gap-3 text-xs text-muted-foreground before:h-px before:flex-1 before:bg-border after:h-px after:flex-1 after:bg-border"
			>
				{m.accounts_discord_webhook_alternative()}
			</p>
		{/if}
	{/snippet}
</CredentialConnectDialog>
