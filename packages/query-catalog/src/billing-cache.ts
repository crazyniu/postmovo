import { isBillingStatusQueryKey } from "./billing";
import type { QueryCachePlan } from "./cache-plan";
import { isAccountFeaturesQueryKey } from "./features";
import { organizationQueryKeys } from "./organizations";
import { isWorkspaceSetupQueryKey } from "./workspace-settings";

export function billingMutationCachePlan(organizationId: string): QueryCachePlan {
  return {
    invalidate: [
      { predicate: (query) => isAccountFeaturesQueryKey(query.queryKey) },
      { predicate: (query) => isBillingStatusQueryKey(query.queryKey) },
      { predicate: (query) => isWorkspaceSetupQueryKey(query.queryKey) },
      ...(organizationId ? [{ queryKey: organizationQueryKeys.auditRoot(organizationId) }] : []),
    ],
  };
}
