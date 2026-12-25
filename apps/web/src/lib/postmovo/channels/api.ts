// PostMovo fork: reads and writes of one channel's posting schedule.
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { whileSamePerson } from '#lib/query/authorization-boundary.ts';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import { refreshPublishViews } from '../publish/api.ts';

export function channelSlotsQueryOptions(workspaceId: string, channelId: string) {
	return {
		enabled: Boolean(workspaceId && channelId),
		queryKey: ['postmovo', 'channel-slots', workspaceId, channelId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_channel_schedule_load_failed(),
				request: (requestSignal) =>
					client.GET('/posting-schedules', {
						params: { query: { workspace_id: workspaceId, social_account_id: channelId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

/** The workspace's own times, which an account without times uses. */
export function workspaceSlotsQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		queryKey: ['postmovo', 'workspace-slots', workspaceId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_channel_schedule_load_failed(),
				request: (requestSignal) =>
					client.GET('/posting-schedules', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

export function channelSettingsQueryOptions(workspaceId: string, channelId: string) {
	return {
		enabled: Boolean(workspaceId && channelId),
		queryKey: ['postmovo', 'channel-settings', workspaceId, channelId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_channel_schedule_load_failed(),
				request: (requestSignal) =>
					client.GET('/posting-schedules/channel-settings', {
						params: { query: { workspace_id: workspaceId, social_account_id: channelId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

function refresh(workspaceId: string, channelId: string) {
	void queryClient.invalidateQueries({
		queryKey: ['postmovo', 'channel-slots', workspaceId, channelId]
	});
	void queryClient.invalidateQueries({
		queryKey: ['postmovo', 'channel-settings', workspaceId, channelId]
	});
	refreshPublishViews(workspaceId);
}

async function ensure<T extends { error?: unknown; response: Response }>(request: Promise<T>) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
	return result;
}

export async function addSlots(
	workspaceId: string,
	channelId: string,
	days: readonly number[],
	hour: number,
	minute: number
) {
	try {
		for (const day of whileSamePerson(days)) {
			await ensure(
				client.POST('/posting-schedules', {
					body: {
						workspace_id: workspaceId,
						social_account_id: channelId,
						utc_hour: hour,
						utc_minute: minute,
						day_of_week: day,
						local_hour: hour,
						local_minute: minute,
						local_day_of_week: day
					}
				})
			);
		}
	} finally {
		refresh(workspaceId, channelId);
	}
}

export async function removeSlots(workspaceId: string, channelId: string, ids: readonly string[]) {
	try {
		const starts = Array.from({ length: Math.ceil(ids.length / 7) }, (_, batch) => batch * 7);
		for (const start of whileSamePerson(starts)) {
			await ensure(
				client.POST('/posting-schedules/batch-delete', {
					body: { workspace_id: workspaceId, ids: ids.slice(start, start + 7) }
				})
			);
		}
	} finally {
		refresh(workspaceId, channelId);
	}
}

export async function setSlotsActive(
	workspaceId: string,
	channelId: string,
	ids: readonly string[],
	active: boolean
) {
	try {
		for (const id of whileSamePerson(ids)) {
			await ensure(
				client.PATCH('/posting-schedules/{id}', {
					params: { path: { id } },
					body: { is_active: active }
				})
			);
		}
	} finally {
		refresh(workspaceId, channelId);
	}
}

export async function suggestSlots(workspaceId: string, channelId: string) {
	try {
		await ensure(
			client.POST('/posting-schedules/suggest', {
				body: {
					workspace_id: workspaceId,
					social_account_id: channelId,
					posts_per_day: 2,
					replace: true
				}
			})
		);
	} finally {
		refresh(workspaceId, channelId);
	}
}

export async function setChannelTimezone(workspaceId: string, channelId: string, timezone: string) {
	try {
		await ensure(
			client.PATCH('/posting-schedules/channel-settings', {
				body: { workspace_id: workspaceId, social_account_id: channelId, timezone }
			})
		);
	} finally {
		refresh(workspaceId, channelId);
	}
}

function refreshPauses(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: ['postmovo', 'queue-pauses', workspaceId] });
	refreshPublishViews(workspaceId);
}

export async function pauseChannelQueue(workspaceId: string, channelId: string) {
	try {
		const { data } = await ensure(
			client.POST('/accounts/{id}/queue/pause', { params: { path: { id: channelId } } })
		);
		return data;
	} finally {
		refreshPauses(workspaceId);
	}
}

export async function resumeChannelQueue(workspaceId: string, channelId: string) {
	try {
		const { data } = await ensure(
			client.POST('/accounts/{id}/queue/resume', { params: { path: { id: channelId } } })
		);
		return data;
	} finally {
		refreshPauses(workspaceId);
	}
}
