// PostMovo fork: wording shared by the Billing page and the plan dialog.
import { m } from "#lib/paraglide/messages.js";
import type { BillingCycle } from "./plans.ts";

/** "1 channel", "3 channels". */
export function channelCount(count: number): string {
  return count === 1 ? m.postmovo_plan_channel_one() : m.theme_preview_channels({ count });
}

/** "3 channels · billed monthly", or the yearly total when billed yearly. */
export function planBillingLine(channels: number, cycle: BillingCycle, total: number): string {
  if (cycle === "yearly") {
    return channels === 1
      ? m.postmovo_plan_line_yearly_one({ total })
      : m.postmovo_plan_line_yearly({ count: channels, total });
  }
  return channels === 1
    ? m.postmovo_plan_line_monthly_one()
    : m.postmovo_plan_line_monthly({ count: channels });
}

/** Whether the typed billing email differs from the stored one, ignoring outer spaces. */
export function billingEmailChanged(typed: string, stored: string): boolean {
  return typed.trim() !== stored.trim();
}
