import { m } from '#lib/paraglide/messages.js';
import type { DeveloperQueryAPI } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { queryGET } from './transport';

type QueryTransport = Pick<typeof client, 'GET'>;

export function createDeveloperQueryAPI(transport: QueryTransport): DeveloperQueryAPI {
	return {
		async listAPITokens(signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.settings_tokens_load_failed(),
				request: (requestSignal) => transport.GET('/api-tokens', { signal: requestSignal })
			});
			return data;
		}
	};
}

export const developerQueryAPI = createDeveloperQueryAPI(client);
