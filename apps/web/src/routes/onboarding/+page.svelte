<script lang="ts">
	import { appBranding } from '#lib/app-branding.svelte.ts';
	import { onDestroy, onMount } from 'svelte';
	import { ThemeIcon, ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { get } from 'svelte/store';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { captureTelemetryEvent } from '@openpost/telemetry';
	import { auth } from '#lib/stores/auth.ts';
	import { client } from '#lib/api/client.ts';
	import { workspaceCreationCachePlan } from '@openpost/query-catalog';
	import { executeQueryCachePlan } from '#lib/query/cache-plan.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { Label } from '@openpost/ui/components/label';
	import TimezoneSelect from '#lib/components/timezone-select.svelte';
	import { browserTimezone } from '#lib/browser-timezone.ts';
	import NoWorkspaceAccount from '#lib/postmovo/account/no-workspace-account.svelte';
	import WorkStyleChoice from '#lib/components/work-style-choice.svelte';
	import StandaloneShell from '#lib/components/standalone-shell.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { safeSameOriginRedirect } from '#lib/redirects.ts';

	let isSubmitting = $state(false);
	let loadError = $state('');
	let submitError = $state('');
	let authReady = $state(false);
	let pageLoading = $state(true);
	let managedAccount = $state(false);
	let managedOrganizationName = $state('');
	let workspaceName = $state('');
	let timezone = $state(browserTimezone());
	let onboardingLoadSequence = 0;
	let onboardingSubmissionSequence = 0;
	let active = true;

	onDestroy(() => {
		active = false;
		onboardingLoadSequence += 1;
		onboardingSubmissionSequence += 1;
	});

	function loginTarget() {
		return `/login?redirect=${encodeURIComponent(`${page.url.pathname}${page.url.search}`)}`;
	}

	function workspaceTarget() {
		return safeSameOriginRedirect(page.url);
	}

	onMount(() => {
		const unsubscribe = auth.subscribe((state) => {
			if (!state.isLoading && !authReady) {
				authReady = true;
				managedAccount = state.user?.is_managed ?? false;
				managedOrganizationName = state.user?.managed_organization_name ?? '';
				if (!state.isAuthenticated) {
					void goto(resolveAppPath(loginTarget()));
					return;
				}
				void loadWelcome();
			}
		});
		return unsubscribe;
	});

	async function loadWelcome() {
		const requestSequence = ++onboardingLoadSequence;
		pageLoading = true;
		loadError = '';
		try {
			await workspaceCtx.initialize();
			if (requestSequence !== onboardingLoadSequence) return;
			const currentWorkspace = workspaceCtx.currentWorkspace;
			if (currentWorkspace) {
				await goto(resolveAppPath(workspaceTarget()));
				return;
			}
			// Only a fresh account counts as a sign-up, not one that comes back without a workspace.
			if (Date.now() - Date.parse(get(auth).user?.created_at ?? '') < 60 * 60 * 1000) {
				captureTelemetryEvent('welcome opened');
			}
		} catch (caught) {
			if (requestSequence !== onboardingLoadSequence) return;
			console.error('Failed to load welcome state:', caught);
			loadError = m.workspace_load_failed();
		} finally {
			if (requestSequence === onboardingLoadSequence) pageLoading = false;
		}
	}

	// New workspaces schedule in the browser's timezone unless the owner picks another.
	async function applyWorkspaceTimezone(isCurrent: () => boolean) {
		if (!timezone || timezone === workspaceCtx.settings.timezone || !isCurrent()) return;
		try {
			await workspaceCtx.saveSettings({ timezone });
		} catch (cause) {
			// The workspace exists; the timezone stays editable in Settings.
			console.error('Failed to apply the onboarding timezone:', cause);
		}
	}

	async function createWorkspace(event: SubmitEvent) {
		event.preventDefault();
		if (isSubmitting || !workspaceName.trim()) return;
		isSubmitting = true;
		submitError = '';
		const actorID = get(auth).user?.id ?? '';
		const submissionSequence = ++onboardingSubmissionSequence;
		const isCurrentSubmission = () =>
			active &&
			submissionSequence === onboardingSubmissionSequence &&
			Boolean(actorID) &&
			get(auth).user?.id === actorID;
		const isSameActor = () => Boolean(actorID) && get(auth).user?.id === actorID;
		try {
			const { data, error } = await client.POST('/workspaces', {
				body: { name: workspaceName.trim() }
			});
			if (error || !data?.id) {
				throw new Error(error?.detail || m.onboarding_create_failed());
			}
			if (!isSameActor()) return;
			await executeQueryCachePlan(queryClient, workspaceCreationCachePlan());
			const projection = auth.captureUserProjection(actorID);
			if (!projection) return;
			const bootstrap = await workspaceCtx.loadWorkspaces(data.id, {
				selectionIsCurrent: isCurrentSubmission
			});
			if (!isSameActor() || !auth.projectBootstrap(bootstrap, projection)) return;
			if (!isCurrentSubmission()) return;
			await applyWorkspaceTimezone(isCurrentSubmission);
			if (!isCurrentSubmission()) return;
			await goto(resolveAppPath(workspaceTarget()));
		} catch (caught) {
			if (isCurrentSubmission()) {
				submitError = caught instanceof Error ? caught.message : m.onboarding_create_failed();
			}
		} finally {
			if (isCurrentSubmission()) isSubmitting = false;
		}
	}
</script>

<svelte:head>
	<title>{appBranding.title(m.onboarding_title())}</title>
</svelte:head>

<StandaloneShell
	title={managedAccount ? m.common_workspace_access() : m.onboarding_heading()}
	loading={pageLoading}
	loadingLabel={m.common_loading()}
>
	{#snippet icon()}<ThemeIcon role="launch" class="size-6" />{/snippet}

	<div class="space-y-5">
		{#if loadError}
			<div data-testid="onboarding-load-error">
				<InlineNotice tone="error" message={loadError}>
					{#snippet actions()}
						<Button variant="outline" size="sm" onclick={() => void loadWelcome()}
							>{m.common_retry()}</Button
						>
					{/snippet}
				</InlineNotice>
			</div>
		{:else if managedAccount}
			<p class="text-sm leading-6 text-muted-foreground">
				{m.onboarding_managed_waiting({
					organization: managedOrganizationName || m.onboarding_managed_organization()
				})}
				{m.onboarding_managed_help()}
			</p>
		{:else}
			<form class="space-y-6" onsubmit={createWorkspace}>
				<WorkStyleChoice />

				<div class="space-y-2">
					<label for="workspace-name" class="text-sm font-medium">{m.common_workspace_name()}</label
					>
					<Input
						id="workspace-name"
						bind:value={workspaceName}
						maxlength={100}
						required
						placeholder={m.onboarding_workspace_placeholder()}
						autocomplete="organization"
					/>
				</div>

				<div class="space-y-2">
					<Label for="onboarding-timezone">{m.common_timezone()}</Label>
					<TimezoneSelect id="onboarding-timezone" bind:value={timezone} />
				</div>

				{#if submitError}<InlineNotice tone="error" message={submitError} />{/if}
				<Button
					class="w-full"
					size="lg"
					type="submit"
					disabled={isSubmitting || !workspaceName.trim()}
				>
					{#if isSubmitting}<ProtectedIcon
							icon="loading"
							class="size-4 animate-spin motion-reduce:animate-none"
						/>{/if}
					{isSubmitting ? m.onboarding_confirming() : m.common_create_workspace()}
				</Button>
			</form>
		{/if}
		<NoWorkspaceAccount />
	</div>
</StandaloneShell>
