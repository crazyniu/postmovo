// PostMovo fork: Buffer's per-channel plans at Buffer's prices. A plan's price
// is per connected channel and falls with volume; yearly billing charges ten months.
import { hostedPlanDefinition } from "@openpost/plan-catalog";

export const FREE_CHANNEL_LIMIT = 3;
export const YEARLY_MONTHS = 10;

export type PaidPlanID = "essentials" | "team";

/** Channels up to `through` (counted from the first) cost `monthly` each per month. */
export interface VolumeRate {
  through: number;
  monthly: number;
}

export interface PaidPlan {
  id: PaidPlanID;
  /** What each of the first channels costs per month, billed monthly. */
  monthlyPerChannel: number;
  rates: readonly VolumeRate[];
}

export const paidPlans: readonly PaidPlan[] = [
  {
    id: "essentials",
    monthlyPerChannel: 6,
    rates: [
      { through: 10, monthly: 6 },
      { through: 25, monthly: 4 },
      { through: 50, monthly: 3 },
      { through: Infinity, monthly: 1 },
    ],
  },
  {
    id: "team",
    monthlyPerChannel: 12,
    rates: [
      { through: 10, monthly: 12 },
      { through: 25, monthly: 4 },
      { through: 50, monthly: 3 },
      { through: Infinity, monthly: 2 },
    ],
  },
];

export type BillingCycle = "monthly" | "yearly";

/** What the plan costs for a number of channels, per billing period. */
export function planPrice(plan: PaidPlan, channels: number, cycle: BillingCycle): number {
  const count = Math.max(1, Math.floor(channels));
  let monthly = 0;
  let counted = 0;
  for (const rate of plan.rates) {
    const inTier = Math.min(count, rate.through) - counted;
    if (inTier <= 0) break;
    monthly += inTier * rate.monthly;
    counted += inTier;
  }
  return monthly * (cycle === "yearly" ? YEARLY_MONTHS : 1);
}

export interface PlanStanding {
  /** The plan's display name, or undefined for the free plan. */
  name: string | undefined;
  channelLimit: number;
  paid: boolean;
}

interface BillingSnapshot {
  plan_id?: string;
  status?: string;
  limits?: Record<string, number> | null;
}

const activeStatuses = new Set(["active", "trialing", "past_due"]);

/** The organization's plan from its billing snapshot; no subscription is Free. */
export function planStanding(status: BillingSnapshot | undefined): PlanStanding {
  const definition = status?.plan_id ? hostedPlanDefinition(status.plan_id) : undefined;
  if (!definition || !activeStatuses.has(status?.status ?? "")) {
    return { name: undefined, channelLimit: FREE_CHANNEL_LIMIT, paid: false };
  }
  return {
    name: definition.name,
    channelLimit: status?.limits?.social_accounts ?? definition.limits.social_accounts,
    paid: true,
  };
}

/** Hosted billing exists only on the cloud edition, which the server marks in the page. */
export function hostedBillingAvailable(): boolean {
  return (
    typeof document !== "undefined" &&
    document.querySelector('meta[name="openpost-edition"]')?.getAttribute("content") === "cloud"
  );
}
