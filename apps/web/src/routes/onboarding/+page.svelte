<script lang="ts">
	// PostMovo fork: a new account gets its workspace by itself, named after the
	// person and in the browser's time zone, and starts on Home. A form stood here
	// and people left at it. Settings renames the workspace.
	import { onDestroy, onMount } from 'svelte';
	import { get } from 'svelte/store';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { captureTelemetryEvent } from '@openpost/telemetry';
	import { workspaceCreationCachePlan } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { browserTimezone } from '#lib/browser-timezone.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import StandaloneShell from '#lib/components/standalone-shell.svelte';
	import { apiProblem, toUserMessage, UserFacingError } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import NoWorkspaceAccount from '#lib/postmovo/account/no-workspace-account.svelte';
	import { executeQueryCachePlan } from '#lib/query/cache-plan.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { safeSameOriginRedirect } from '#lib/redirects.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	const workspaceNameLimit = 100;
	const signUpAge = 60 * 60 * 1000;

	let failure = $state('');
	let managedOrganization = $state<string | null>(null);
	let started = false;
	let attempts = 0;
	let active = true;
	onDestroy(() => (active = false));

	const working = $derived(!failure && managedOrganization === null);
	const heading = $derived.by(() => {
		if (managedOrganization !== null) return m.common_workspace_access();
		return failure ? m.onboarding_title() : m.onboarding_heading();
	});

	onMount(() =>
		auth.subscribe((state) => {
			if (state.isLoading || started) return;
			started = true;
			if (state.isAuthenticated) void openApp();
			else
				void goto(
					resolveAppPath(
						`/login?redirect=${encodeURIComponent(`${page.url.pathname}${page.url.search}`)}`
					)
				);
		})
	);

	async function openApp() {
		const attempt = ++attempts;
		const isCurrent = () => active && attempt === attempts;
		failure = '';
		try {
			// Asked afresh, so nobody who has a workspace gets a second one.
			const bootstrap = await workspaceCtx.loadWorkspaces();
			if (!isCurrent()) return;
			if (!bootstrap) throw new UserFacingError(m.postmovo_first_workspace_failed());
			const destination = safeSameOriginRedirect(page.url);
			// An invitation brings a workspace of its own.
			if (!bootstrap.workspaces?.length && !destination.startsWith('/invite?')) {
				const user = get(auth).user;
				if (user?.is_managed) {
					managedOrganization = user.managed_organization_name ?? '';
					return;
				}
				// Only a fresh account counts as a sign-up, not one that comes back without a workspace.
				if (attempt === 1 && Date.now() - Date.parse(user?.created_at ?? '') < signUpAge) {
					captureTelemetryEvent('welcome opened');
				}
				await createFirstWorkspace(isCurrent);
				if (!isCurrent()) return;
			}
			await goto(resolveAppPath(destination));
		} catch (cause) {
			if (isCurrent()) failure = toUserMessage(cause, m.postmovo_first_workspace_failed());
		}
	}

	async function createFirstWorkspace(isCurrent: () => boolean) {
		const user = get(auth).user;
		const name = (user?.display_name ?? '').trim().slice(0, workspaceNameLimit);
		const created = await client.POST('/workspaces', {
			body: { name: name || m.postmovo_first_workspace_name() }
		});
		if (created.data) {
			// The workspace exists now; Settings changes the time zone if this fails.
			await client
				.PATCH('/workspaces/{id}/settings', {
					params: { path: { id: created.data.id } },
					body: { timezone: browserTimezone() }
				})
				.catch(() => undefined);
		}
		const projection = auth.captureUserProjection(user?.id ?? '');
		if (!isCurrent() || !projection) return;
		await executeQueryCachePlan(queryClient, workspaceCreationCachePlan());
		const bootstrap = await workspaceCtx.loadWorkspaces(created.data?.id, {
			selectionIsCurrent: isCurrent
		});
		// A second tab can be faster: then the workspace is there although this request was refused.
		if (!created.data && !bootstrap?.workspaces?.length) throw apiProblem(created);
		auth.projectBootstrap(bootstrap, projection);
	}
</script>

<svelte:head>
	<title>{m.onboarding_title()}</title>
</svelte:head>

<StandaloneShell title={heading} align={working ? 'center' : 'start'}>
	{#snippet icon()}
		{#if working}
			<ProtectedIcon icon="loading" class="size-6 animate-spin motion-reduce:animate-none" />
		{:else}
			<ThemeIcon role="launch" class="size-6" />
		{/if}
	{/snippet}

	{#if failure}
		<div class="space-y-5">
			<InlineNotice tone="error" message={failure}>
				{#snippet actions()}
					<Button variant="outline" size="sm" onclick={() => void openApp()}
						>{m.common_retry()}</Button
					>
				{/snippet}
			</InlineNotice>
			<NoWorkspaceAccount />
		</div>
	{:else if managedOrganization !== null}
		<div class="space-y-5">
			<p class="text-sm leading-6 text-muted-foreground">
				{m.onboarding_managed_waiting({
					organization: managedOrganization || m.onboarding_managed_organization()
				})}
				{m.onboarding_managed_help()}
			</p>
			<NoWorkspaceAccount />
		</div>
	{/if}
</StandaloneShell>
