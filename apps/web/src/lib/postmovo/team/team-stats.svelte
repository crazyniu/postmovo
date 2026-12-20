<script lang="ts">
	// PostMovo fork: Buffer's team summary: how many people the workspace has,
	// and how many hold each role.
	import { m } from '#lib/paraglide/messages.js';
	import { roleCounts, type TeamRole } from './team-stats.ts';

	let { members }: { members: readonly { role: string; status: string }[] } = $props();

	const counts = $derived(roleCounts(members));
	const roles: { id: TeamRole; label: () => string }[] = [
		{ id: 'admin', label: () => m.settings_role_admin() },
		{ id: 'editor', label: () => m.settings_role_editor() },
		{ id: 'approver', label: () => m.settings_role_approver() },
		{ id: 'viewer', label: () => m.settings_role_viewer() }
	];
</script>

<dl class="mb-6 grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5" data-testid="team-stats">
	<div class="rounded-xl bg-muted/60 px-4 py-3">
		<dt class="text-sm text-muted-foreground">{m.postmovo_team_members()}</dt>
		<dd class="mt-0.5 text-2xl font-semibold tabular-nums">{counts.total}</dd>
	</div>
	{#each roles as role (role.id)}
		<div class="rounded-xl bg-muted/60 px-4 py-3">
			<dt class="text-sm text-muted-foreground">{role.label()}</dt>
			<dd class="mt-0.5 text-2xl font-semibold tabular-nums">{counts[role.id]}</dd>
		</div>
	{/each}
</dl>
