import type { components } from "@openpost/api-contract";
import type { QueryFunctionContext } from "@tanstack/query-core";
import { openPostQueryPolicy, queryStaleTime } from "./policies";

export type Organization = components["schemas"]["OrganizationResponse"];
export type OrganizationTeam = components["schemas"]["OrganizationTeamOutputBody"];
export type PendingOwnershipTransfer = components["schemas"]["PendingOwnershipTransferResponse"];

export interface OrganizationQueryAPI {
  listOrganizations(signal: AbortSignal): Promise<Organization[]>;
  getOrganizationTeam(organizationId: string, signal: AbortSignal): Promise<OrganizationTeam>;
  getOwnershipTransfer(
    organizationId: string,
    signal: AbortSignal,
  ): Promise<PendingOwnershipTransfer>;
}

export const organizationQueryKeys = {
  all: () => ["openpost", "v1", "organizations"] as const,
  detailRoot: (organizationId: string) =>
    ["openpost", "v1", "organization", organizationId] as const,
  team: (organizationId: string) =>
    [...organizationQueryKeys.detailRoot(organizationId), "team"] as const,
  ownershipTransfer: (organizationId: string) =>
    [...organizationQueryKeys.detailRoot(organizationId), "ownership-transfer"] as const,
};

export function isOrganizationDetailQueryKey(queryKey: readonly unknown[]): boolean {
  return queryKey[0] === "openpost" && queryKey[1] === "v1" && queryKey[2] === "organization";
}

export function organizationsQueryOptions(api: Pick<OrganizationQueryAPI, "listOrganizations">) {
  const queryKey = organizationQueryKeys.all();
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) => api.listOrganizations(signal),
  };
}

export function organizationTeamQueryOptions(
  api: Pick<OrganizationQueryAPI, "getOrganizationTeam">,
  organizationId: string,
) {
  const queryKey = organizationQueryKeys.team(organizationId);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    enabled: Boolean(organizationId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getOrganizationTeam(organizationId, signal),
  };
}

export function ownershipTransferQueryOptions(
  api: Pick<OrganizationQueryAPI, "getOwnershipTransfer">,
  organizationId: string,
) {
  const queryKey = organizationQueryKeys.ownershipTransfer(organizationId);
  return {
    ...openPostQueryPolicy(queryStaleTime),
    queryKey,
    enabled: Boolean(organizationId),
    queryFn: ({ signal }: QueryFunctionContext<typeof queryKey>) =>
      api.getOwnershipTransfer(organizationId, signal),
  };
}
