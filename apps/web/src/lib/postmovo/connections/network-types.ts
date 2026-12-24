// What each network is for, so a long list of networks can be narrowed down.
import { m } from '#lib/paraglide/messages.js';

export const networkTypes = ['social', 'video', 'chat', 'writing'] as const;
export type NetworkType = (typeof networkTypes)[number];

const types = new Map<string, NetworkType>([
	['youtube', 'video'],
	['tiktok', 'video'],
	['peertube', 'video'],
	['discord', 'chat'],
	['telegram', 'chat'],
	['slack', 'chat'],
	['lemmy', 'chat'],
	['piefed', 'chat'],
	['whop', 'chat'],
	['twitch', 'chat'],
	['kick', 'chat'],
	['wordpress', 'writing'],
	['devto', 'writing'],
	['hashnode', 'writing'],
	['listmonk', 'writing']
]);

export function networkType(platform: string): NetworkType {
	return types.get(platform) ?? 'social';
}

export function networkTypeLabel(type: NetworkType): string {
	switch (type) {
		case 'video':
			return m.common_video();
		case 'chat':
			return m.postmovo_connections_type_chat();
		case 'writing':
			return m.postmovo_connections_type_writing();
		case 'social':
			return m.postmovo_connections_type_social();
	}
}
