import { QueryClient } from '@tanstack/query-core';
import { describe, expect, it } from 'vitest';
import { authQueryKeys, workspaceSettingsQueryKeys } from '@openpost/query-catalog';
import { invalidateEmailChangeDependencies, invalidatePasswordChangeDependencies } from './auth';

describe('auth query API', () => {
	it('refreshes security status and revoked sessions after a password change', async () => {
		const client = new QueryClient();
		const securityKey = authQueryKeys.security();
		const sessionsKey = authQueryKeys.sessions();
		// Unrelated cached reads must stay fresh.
		const configurationKey = authQueryKeys.configuration();
		for (const queryKey of [securityKey, sessionsKey, configurationKey]) {
			client.setQueryData(queryKey, 'cached');
		}

		await invalidatePasswordChangeDependencies(client);

		expect(client.getQueryState(securityKey)?.isInvalidated).toBe(true);
		expect(client.getQueryState(sessionsKey)?.isInvalidated).toBe(true);
		expect(client.getQueryState(configurationKey)?.isInvalidated).not.toBe(true);
	});

	it('refreshes every email projection after a confirmed email change', async () => {
		const client = new QueryClient();
		const sessionsKey = authQueryKeys.sessions();
		const teamOneKey = workspaceSettingsQueryKeys.team('workspace-1');
		const teamTwoKey = workspaceSettingsQueryKeys.team('workspace-2');
		// Scopes outside the change keep serving cached views.
		const untouchedTeamKey = workspaceSettingsQueryKeys.team('workspace-9');
		for (const queryKey of [sessionsKey, teamOneKey, teamTwoKey, untouchedTeamKey]) {
			client.setQueryData(queryKey, 'cached');
		}

		await invalidateEmailChangeDependencies(client, ['workspace-1', 'workspace-1', 'workspace-2']);

		for (const queryKey of [sessionsKey, teamOneKey, teamTwoKey]) {
			expect(client.getQueryState(queryKey)?.isInvalidated).toBe(true);
		}
		expect(client.getQueryState(untouchedTeamKey)?.isInvalidated).not.toBe(true);
	});
});
