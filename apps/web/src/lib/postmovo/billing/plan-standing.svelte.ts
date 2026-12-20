// PostMovo fork: the organization's plan and channel usage, shared by the
// account menu, the channel usage card and Plans and billing.
import { createQuery } from "@tanstack/svelte-query";
import { billingStatusQueryOptions, workspaceAccountsQueryOptions } from "@openpost/query-catalog";
import { queryAPI } from "#lib/query/api.ts";
import { billingQueryAPI } from "#lib/query/billing.ts";
import { hostedBillingAvailable, planStanding } from "./plans.ts";

export function createPlanStanding(workspaceId: () => string) {
  const hosted = hostedBillingAvailable();
  const status = createQuery(() => ({
    ...billingStatusQueryOptions(billingQueryAPI, workspaceId()),
    enabled: hosted && Boolean(workspaceId()),
  }));
  const accounts = createQuery(() => ({
    ...workspaceAccountsQueryOptions(queryAPI, workspaceId()),
    enabled: Boolean(workspaceId()),
  }));
  const standing = $derived(planStanding(status.data));
  return {
    get standing() {
      return standing;
    },
    /** Connected channels: the subscription's count when billing reports one. */
    get usedChannels(): number | undefined {
      return status.data?.usage?.social_accounts ?? accounts.data?.length;
    },
    get canManageBilling(): boolean {
      return status.data?.can_manage_billing ?? true;
    },
  };
}
