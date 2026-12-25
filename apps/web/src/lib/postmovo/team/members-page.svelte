<script lang="ts">
	// Who works in this workspace, and who was asked to. Admins invite people and
	// change what they may do; everyone else reads the list.
	import { get } from 'svelte/store';
	import { createQuery } from '@tanstack/svelte-query';
	import {
		developerQueryKeys,
		OpenPostQueryError,
		workspaceSettingsQueryKeys,
		workspaceTeamQueryOptions
	} from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { client } from '#lib/api/client.ts';
	import AppSelect from '#lib/components/app-select.svelte';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryClient } from '#lib/query/client.ts';
	import { runScopedMutation, throwIfProblem } from '#lib/query/run-mutation.ts';
	import {
		removeWorkspaceQueriesAfterAccessLoss,
		workspaceSettingsQueryAPI
	} from '#lib/query/workspace-settings.ts';
	import type { TeamMember, WorkspaceInvitation } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import DataTable from '../kit/data-table.svelte';
	import FilterMenu from '../kit/filter-menu.svelte';
	import { openNewFromAddress } from '../kit/open-new.svelte.ts';
	import type { PickOption } from '../kit/options.ts';
	import PageNote from '../kit/page-note.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import InviteDialog from './invite-dialog.svelte';
	import MemberLine from './member-line.svelte';
	import { memberSecurityQueryOptions } from './member-security.ts';
	import {
		filterTeam,
		invitationState,
		inviteLinkNote,
		isLastAdmin,
		isTeamRole,
		roleDescription,
		roleLabel,
		teamRoles,
		teamRows,
		type TeamFilter,
		type TeamRole,
		type TeamRow
	} from './members.ts';
	import TeamPlanNotice from './team-plan-notice.svelte';
	import { followLinkWorkspace } from '../link-workspace.svelte.ts';

	followLinkWorkspace();

	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const userId = $derived($auth.user?.id ?? '');
	const query = createQuery(() => ({
		...workspaceTeamQueryOptions(workspaceSettingsQueryAPI, workspaceId),
		enabled: Boolean(workspaceId)
	}));
	// Someone who lost the workspace no longer sees who is in it.
	const refused = $derived(
		query.error instanceof OpenPostQueryError &&
			(query.error.status === 401 || query.error.status === 403)
	);
	const team = $derived(refused ? undefined : query.data);
	const members = $derived(team?.members ?? []);
	const canManage = $derived(team?.can_manage === true);
	const security = createQuery(() => memberSecurityQueryOptions(workspaceId, canManage));

	const plan = createPlanStanding(() => workspaceId);
	const planPending = $derived(!plan.loaded && !plan.failed);
	// The plan's notice keeps Invite back until the plan has room for a team.
	let teamLocked = $state(true);
	const canInvite = $derived(canManage && !teamLocked);

	const rows = $derived(teamRows({ members, invitations: team?.invitations ?? [] }));
	const filter = $state<TeamFilter>({ search: '', role: '', statuses: [] });
	const shown = $derived(filterTeam(rows, filter));
	const alone = $derived(rows.length === 1 && canInvite);
	const reviewOnly = $derived(workspaceCtx.savedSettings.approver_review_only === true);

	let busy = $state(false);
	/** One change to the team, for the workspace and the person it began with. */
	async function change(
		context: string,
		run: (workspace: string) => Promise<void>
	): Promise<DestructiveActionOutcome> {
		const workspace = workspaceId;
		busy = true;
		const result = await runScopedMutation({
			context,
			isCurrent: () => workspaceId === workspace,
			run: () => run(workspace)
		});
		busy = false;
		// Leaving the workspace, or a newer one on screen, ends the change too.
		return result.ok || !result.current ? { ok: true } : { ok: false, message: result.message };
	}
	async function reload(workspace: string) {
		await Promise.all([
			queryClient.invalidateQueries({ queryKey: developerQueryKeys.mcpActivityRoot() }),
			queryClient.invalidateQueries({ queryKey: workspaceSettingsQueryKeys.team(workspace) })
		]);
	}
	/** The person changed themselves: their rights everywhere in the app follow. */
	async function reloadOwnAccess(workspace: string, lost: boolean) {
		const projection = auth.captureUserProjection(userId);
		if (lost) removeWorkspaceQueriesAfterAccessLoss(queryClient, workspace);
		if (!projection) return;
		const bootstrap = await workspaceCtx.loadWorkspaces();
		if (get(auth).user?.id === projection.userID) auth.projectBootstrap(bootstrap, projection);
	}

	function updateMember(
		member: TeamMember,
		update: { role?: TeamRole; status?: 'active' | 'inactive' }
	): Promise<DestructiveActionOutcome> {
		const self = member.user_id === userId;
		return change(m.settings_member_update_failed(), async (workspace) => {
			throwIfProblem(
				await client.PATCH('/workspaces/{id}/members/{user_id}', {
					params: { path: { id: workspace, user_id: member.user_id } },
					body: update
				}),
				m.settings_member_update_failed()
			);
			showToast(
				update.role
					? m.settings_member_role_updated()
					: update.status === 'active'
						? m.settings_member_reactivated()
						: m.settings_member_deactivated(),
				'success'
			);
			if (self) await reloadOwnAccess(workspace, update.status === 'inactive');
			if (!self || update.status !== 'inactive') await reload(workspace);
		});
	}
	function removeMember(member: TeamMember): Promise<DestructiveActionOutcome> {
		return change(m.settings_member_remove_failed(), async (workspace) => {
			throwIfProblem(
				await client.DELETE('/workspaces/{id}/members/{user_id}', {
					params: { path: { id: workspace, user_id: member.user_id } }
				}),
				m.settings_member_remove_failed()
			);
			showToast(m.settings_member_removed(), 'success');
			if (member.user_id === userId) await reloadOwnAccess(workspace, true);
			else await reload(workspace);
		});
	}
	function cancelInvitation(invitation: WorkspaceInvitation): Promise<DestructiveActionOutcome> {
		return change(m.settings_invitation_revoke_failed(), async (workspace) => {
			throwIfProblem(
				await client.DELETE('/workspaces/{id}/invitations/{invitation_id}', {
					params: { path: { id: workspace, invitation_id: invitation.id } }
				}),
				m.settings_invitation_revoke_failed()
			);
			showToast(m.settings_invitation_revoked(), 'success');
			await reload(workspace);
		});
	}
	/** For the controls in a row, which have no place of their own for an error. */
	async function applied(outcome: Promise<DestructiveActionOutcome>) {
		const { ok, message } = await outcome;
		if (!ok && message) showToast(message, 'error');
	}

	let inviteOpen = $state(false);
	let inviteLink = $state.raw<{ url: string; note: string }>();
	function invite() {
		inviteLink = undefined;
		inviteOpen = true;
	}
	openNewFromAddress(() => canInvite, invite);
	/** An invitation's link comes once: the dialog shows it, or closes without one. */
	function showLink(invitation: Pick<WorkspaceInvitation, 'accept_url' | 'email_delivery_status'>) {
		inviteLink = invitation.accept_url
			? { url: invitation.accept_url, note: inviteLinkNote(invitation.email_delivery_status) }
			: undefined;
		inviteOpen = Boolean(inviteLink);
	}
	async function sendInvitation(email: string, role: TeamRole): Promise<string> {
		const outcome = await change(m.settings_invite_failed(), async (workspace) => {
			const result = await client.POST('/workspaces/{id}/invitations', {
				params: { path: { id: workspace } },
				body: { email, role }
			});
			throwIfProblem(result, m.settings_invite_failed());
			if (!result.data) throw new Error(m.settings_invite_failed());
			showToast(m.settings_invite_created(), 'success');
			showLink(result.data);
			await reload(workspace);
		});
		return outcome.message ?? '';
	}
	function resendInvitation(invitation: WorkspaceInvitation) {
		return change(m.settings_invite_failed(), async (workspace) => {
			const result = await client.POST('/workspaces/{id}/invitations/{invitation_id}/resend', {
				params: { path: { id: workspace, invitation_id: invitation.id } }
			});
			throwIfProblem(result, m.settings_invite_failed());
			if (!result.data) throw new Error(m.settings_invite_failed());
			showToast(m.settings_invitation_resent(), 'success');
			showLink(result.data);
			await reload(workspace);
		});
	}

	interface Question {
		title: string;
		body: string;
		confirm: string;
		cancel?: string;
		run: () => Promise<DestructiveActionOutcome>;
	}
	let question = $state.raw<Question>();
	let questionOpen = $state(false);
	function ask(next: Question) {
		question = next;
		questionOpen = true;
	}

	function memberActions(member: TeamMember): MoreAction[] {
		const self = member.user_id === userId;
		const access: MoreAction =
			member.status === 'active'
				? {
						id: 'deactivate',
						label: m.settings_member_deactivate(),
						icon: 'time',
						run: () =>
							ask({
								title: m.settings_member_deactivate_title(),
								body: self
									? m.settings_member_deactivate_self_body()
									: m.settings_member_deactivate_body({ email: member.email }),
								confirm: m.settings_member_deactivate(),
								run: () => updateMember(member, { status: 'inactive' })
							})
					}
				: {
						id: 'reactivate',
						label: m.settings_member_reactivate(),
						icon: 'launch',
						run: () => void applied(updateMember(member, { status: 'active' }))
					};
		return [
			// Whom the plan paused comes back with a larger plan.
			...(member.paused_by_plan ? [] : [access]),
			{
				id: 'remove',
				label: m.common_remove(),
				icon: 'delete',
				destructive: true,
				run: () =>
					ask({
						title: m.settings_member_remove_title(),
						body: self
							? m.settings_member_remove_self_body()
							: m.settings_member_remove_body({ email: member.email }),
						confirm: m.common_remove(),
						run: () => removeMember(member)
					})
			}
		];
	}
	function rowActions(row: TeamRow): MoreAction[] {
		if (busy) return [];
		if (row.kind === 'member')
			return isLastAdmin(members, row.member) ? [] : memberActions(row.member);
		const { invitation } = row;
		return [
			{
				id: 'resend',
				label: m.settings_invitation_resend(),
				icon: 'send',
				run: () => void applied(resendInvitation(invitation))
			},
			{
				id: 'cancel',
				label: m.postmovo_invitation_cancel(),
				icon: 'delete',
				destructive: true,
				run: () =>
					ask({
						title: m.settings_revoke_invitation_title(),
						body: m.settings_revoke_invitation_body(),
						confirm: m.postmovo_invitation_cancel(),
						cancel: m.postmovo_invitation_keep(),
						run: () => cancelInvitation(invitation)
					})
			}
		];
	}

	const roleOptions = $derived<PickOption<'' | TeamRole>[]>([
		{ value: '', label: m.settings_team_all_roles(), count: rows.length },
		...teamRoles.map((role) => ({
			value: role,
			label: roleLabel(role),
			count: rows.filter((row) => row.role === role).length
		}))
	]);
	const memberRoleOptions = $derived(
		teamRoles.map((role) => ({
			value: role,
			label: roleLabel(role),
			hint: roleDescription(role, reviewOnly)
		}))
	);
	const day = (value: string) =>
		new Intl.DateTimeFormat(getLocaleTag(), { dateStyle: 'medium' }).format(new Date(value));
	const detail = (row: TeamRow) =>
		row.kind === 'invitation'
			? m.postmovo_team_invitation_until({ date: day(row.invitation.expires_at) })
			: row.name === row.email
				? ''
				: row.email;

	const columns = $derived<TableColumn<TeamRow>[]>([
		{ id: 'name', label: m.media_sort_name(), cell: nameCell, fill: true, by: (row) => row.name },
		{ id: 'role', label: m.settings_role(), cell: roleCell, by: (row) => row.role },
		...(canManage
			? [{ id: 'security', label: m.settings_security_sign_in(), cell: securityCell }]
			: []),
		{
			id: 'status',
			label: m.common_status(),
			cell: statusCell,
			by: (row) => (row.kind === 'invitation' ? '' : row.status)
		}
	]);
</script>

{#snippet nameCell(row: TeamRow)}
	<MemberLine
		name={row.name}
		detail={detail(row)}
		avatarUrl={row.kind === 'member' ? row.member.avatar_url : undefined}
		you={row.id === userId}
	/>
{/snippet}
{#snippet roleCell(row: TeamRow)}
	{#if canManage && row.kind === 'member' && !isLastAdmin(members, row.member)}
		<AppSelect
			value={row.role}
			options={memberRoleOptions}
			ariaLabel={m.settings_member_role_for({ email: row.email })}
			disabled={busy}
			class="w-32"
			onValueChange={(role) => {
				if (isTeamRole(role) && role !== row.role) void applied(updateMember(row.member, { role }));
			}}
		/>
	{:else}
		<span title={canManage && row.kind === 'member' ? m.settings_member_last_admin() : undefined}
			>{roleLabel(row.role)}</span
		>
	{/if}
{/snippet}
{#snippet securityCell(row: TeamRow)}
	{@const twoFactor = security.data?.get(row.id)}
	{#if twoFactor === undefined}
		–
	{:else}
		<Badge
			variant={twoFactor ? 'success' : 'secondary'}
			title={twoFactor ? m.postmovo_team_2fa_on_hint() : m.postmovo_team_2fa_off_hint()}
			data-testid="team-member-2fa"
			>{twoFactor ? m.postmovo_team_2fa_on() : m.postmovo_team_2fa_off()}</Badge
		>
	{/if}
{/snippet}
{#snippet statusCell(row: TeamRow)}
	{#if row.kind === 'invitation'}
		{@const state = invitationState(row.invitation.status)}
		<Badge variant={state.tone} title={state.hint}>{state.label}</Badge>
	{:else if row.member.paused_by_plan}
		<Badge variant="warning" title={m.postmovo_team_paused_hint()} data-testid="team-member-paused"
			>{m.workflows_paused()}</Badge
		>
	{:else}
		<Badge variant={row.status === 'active' ? 'success' : 'secondary'}
			>{row.status === 'active' ? m.workflows_active() : m.settings_member_status_inactive()}</Badge
		>
	{/if}
{/snippet}

<svelte:head>
	<title>{m.settings_members()} - PostMovo</title>
</svelte:head>

<PageContainer
	title={m.settings_members()}
	themeIconRole="users"
	loading={query.isPending || planPending}
	loadingLayout="list"
>
	{#if team}
		<div data-slot="page-stack">
			<TeamPlanNotice bind:locked={teamLocked} />
			{#if query.error}
				<InlineNotice
					tone="warning"
					message={toUserMessage(query.error, m.settings_team_load_failed())}
				/>
			{/if}
			{#if alone}
				<EmptyState
					themeIconRole="users"
					title={m.postmovo_team_alone()}
					description={m.postmovo_team_alone_body()}
					actionLabel={m.postmovo_team_invite()}
					onAction={invite}
					variant="muted"
					size="lg"
					primary
					testid="team-alone"
					actionTestid="team-invite-open"
				/>
			{:else}
				{#if !canManage}<PageNote>{m.settings_team_read_only()}</PageNote>{/if}
				<Toolbar.Root>
					<Toolbar.Fill>
						<ListSearch
							label={m.settings_team_search()}
							clearLabel={m.posts_clear_search()}
							bind:value={filter.search}
							onclear={() => (filter.search = '')}
						/>
					</Toolbar.Fill>
					<PickMenu
						label={m.settings_team_filter_role()}
						value={filter.role}
						options={roleOptions}
						onpick={(role) => (filter.role = role)}
						testId="team-role-filter"
					/>
					<FilterMenu
						groups={[
							{
								id: 'status',
								label: m.common_status(),
								options: [
									{ value: 'active', label: m.workflows_active() },
									{ value: 'inactive', label: m.settings_member_status_inactive() },
									{ value: 'pending', label: m.common_pending() }
								],
								chosen: filter.statuses,
								onchange: (statuses) => (filter.statuses = statuses)
							}
						]}
						testId="team-filter"
					/>
					{#if canInvite}
						<Button onclick={invite} data-testid="team-invite-open">
							<ThemeIcon role="add" class="size-4" />{m.postmovo_team_invite()}
						</Button>
					{/if}
				</Toolbar.Root>
				<DataTable
					label={m.settings_members()}
					rows={shown}
					{columns}
					rowId={(row) => row.id}
					rowName={(row) => row.name}
					actions={canManage ? rowActions : undefined}
					empty={m.stock_media_empty()}
					testId="team-members"
					rowTestId="team-row"
				/>
			{/if}
		</div>
	{:else if query.error}
		<InlineNotice tone="error" message={toUserMessage(query.error, m.settings_team_load_failed())}>
			{#snippet actions()}
				<Button variant="outline" onclick={() => query.refetch()}>{m.common_retry()}</Button>
			{/snippet}
		</InlineNotice>
	{/if}
</PageContainer>

<InviteDialog
	bind:open={inviteOpen}
	workspaceName={workspaceCtx.currentWorkspace?.name ?? ''}
	{reviewOnly}
	link={inviteLink}
	oninvite={sendInvitation}
/>
<DestructiveConfirmDialog
	bind:open={questionOpen}
	title={question?.title ?? ''}
	description={question?.body ?? ''}
	confirmLabel={question?.confirm}
	cancelLabel={question?.cancel}
	onConfirm={async () => (question ? await question.run() : { ok: false })}
/>
