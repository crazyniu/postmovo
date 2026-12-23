import { m } from '#lib/paraglide/messages.js';
import type { OrganizationQueryAPI } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { queryGET } from './transport';

type QueryTransport = Pick<typeof client, 'GET'>;

export function createOrganizationQueryAPI(transport: QueryTransport): OrganizationQueryAPI {
	return {
		async listOrganizations(signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_organizations(),
				request: (requestSignal) => transport.GET('/organizations', { signal: requestSignal })
			});
			return data ?? [];
		},
		async getOrganizationTeam(organizationId, signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_organization_team(),
				request: (requestSignal) =>
					transport.GET('/organizations/{id}/team', {
						params: { path: { id: organizationId } },
						signal: requestSignal
					})
			});
			return data;
		},
		async getOwnershipTransfer(organizationId, signal) {
			const { data } = await queryGET({
				signal,
				fallback: m.load_failed_organization_team(),
				request: (requestSignal) =>
					transport.GET('/organizations/{id}/ownership-transfer', {
						params: { path: { id: organizationId } },
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

export const organizationQueryAPI = createOrganizationQueryAPI(client);
