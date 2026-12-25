<script lang="ts">
	// Where the person is signed in, and a way to end it, one by one or all.
	import { Monitor, Smartphone } from '@lucide/svelte';
	import { get } from 'svelte/store';
	import { createQuery } from '@tanstack/svelte-query';
	import { authQueryKeys, authSessionsQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import { goto } from '$app/navigation';
	import { client } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { authQueryAPI } from '#lib/query/auth.ts';
	import { queryClient } from '#lib/query/client.ts';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import {
		registerSettingsInitialLoad,
		SETTINGS_INITIAL_LOAD_PARTICIPANT
	} from '#lib/settings-initial-load.svelte.ts';
	import type { AuthSessionSummary } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { dotted } from '#lib/i18n.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import { deviceName, isHandheld } from './devices.ts';
	import type { Security } from './security.svelte.ts';

	let { security }: { security: Security } = $props();

	const query = createQuery(() => authSessionsQueryOptions(authQueryAPI));
	const sessions = $derived(
		(query.data ?? []).toSorted((left, right) => Number(right.current) - Number(left.current))
	);

	const report = registerSettingsInitialLoad(SETTINGS_INITIAL_LOAD_PARTICIPANT.authSessions);
	$effect(() => report(query.isPending));

	let ending = $state.raw<AuthSessionSummary>();
	let endOpen = $state(false);
	let everywhereOpen = $state(false);

	async function end(session: AuthSessionSummary) {
		const result = await client.DELETE('/auth/sessions/{session_id}', {
			params: { path: { session_id: session.id } }
		});
		if (result.error !== undefined) throw apiProblem(result);
	}

	async function leave() {
		auth.clearLocal();
		if (!get(auth).user) await goto(resolveAppPath('/login'));
	}

	async function endOne(): Promise<DestructiveActionOutcome> {
		if (!ending) return { ok: false };
		const samePerson = security.begin();
		try {
			await end(ending);
			if (!samePerson()) return { ok: true };
			if (ending.current) {
				await leave();
				return { ok: true };
			}
			await queryClient.invalidateQueries({ queryKey: authQueryKeys.sessions() });
			return { ok: true, successMessage: m.settings_session_revoked() };
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.settings_action_failed()) };
		}
	}

	// This one ends last, or the others could no longer be ended.
	async function endAll(): Promise<DestructiveActionOutcome> {
		const samePerson = security.begin();
		try {
			for (const session of sessions.toReversed()) {
				if (!samePerson()) return { ok: true };
				await end(session);
			}
			if (samePerson()) await leave();
			return { ok: true };
		} catch (cause) {
			void query.refetch();
			return { ok: false, message: toUserMessage(cause, m.settings_action_failed()) };
		}
	}

	function line(session: AuthSessionSummary): string {
		return dotted([
			session.ip_address || m.settings_unknown_ip(),
			m.settings_token_last_used({ date: formatActivityTime(session.last_used_at) })
		]);
	}
</script>

<SettingSection
	title={m.settings_active_sessions()}
	description={m.postmovo_settings_sessions()}
	testId="sessions"
>
	{#if query.error && !query.data}
		<SettingRow label={toUserMessage(query.error, m.settings_action_failed())}>
			<Button variant="outline" onclick={() => query.refetch()}>{m.common_retry()}</Button>
		</SettingRow>
	{/if}
	{#each sessions as session (session.id)}
		{@const Device = isHandheld(session.user_agent) ? Smartphone : Monitor}
		<SettingRow label={deviceName(session.user_agent)} description={line(session)} testId="session">
			{#snippet lead()}<Device class="size-4 shrink-0" aria-hidden="true" />{/snippet}
			{#snippet badge()}
				{#if session.current}<Badge variant="secondary">{m.postmovo_settings_this_device()}</Badge
					>{/if}
			{/snippet}
			<Button
				variant="outline"
				aria-label={`${m.common_sign_out()}: ${deviceName(session.user_agent)}`}
				onclick={() => {
					ending = session;
					endOpen = true;
				}}>{m.common_sign_out()}</Button
			>
		</SettingRow>
	{/each}
	{#if sessions.length > 1}
		<SettingRow
			label={m.postmovo_settings_everywhere()}
			description={m.postmovo_settings_everywhere_body()}
		>
			<Button
				variant="outline"
				class="text-destructive"
				onclick={() => (everywhereOpen = true)}
				data-testid="sign-out-everywhere">{m.postmovo_settings_everywhere()}</Button
			>
		</SettingRow>
	{/if}
</SettingSection>

<DestructiveConfirmDialog
	bind:open={endOpen}
	title={m.settings_sign_out_session_title()}
	description={ending?.current
		? m.settings_sign_out_session_body()
		: m.settings_revoke_session_body()}
	confirmLabel={m.common_sign_out()}
	onConfirm={endOne}
/>
<DestructiveConfirmDialog
	bind:open={everywhereOpen}
	title={m.postmovo_settings_everywhere()}
	description={m.postmovo_settings_everywhere_body()}
	confirmLabel={m.postmovo_settings_everywhere()}
	onConfirm={endAll}
/>
