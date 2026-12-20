import { describe, expect, it } from "vitest";
import { FREE_CHANNEL_LIMIT, paidPlans, planPrice, planStanding } from "./plans.ts";

const essentials = paidPlans.find((plan) => plan.id === "essentials")!;
const team = paidPlans.find((plan) => plan.id === "team")!;

describe("planPrice", () => {
  it("charges per channel, and ten months for a year", () => {
    expect(planPrice(essentials, 5, "monthly")).toBe(30);
    expect(planPrice(essentials, 5, "yearly")).toBe(300);
    expect(planPrice(team, 1, "yearly")).toBe(120);
  });

  it("charges less for each channel past ten, twenty-five and fifty", () => {
    expect(planPrice(essentials, 10, "monthly")).toBe(60);
    expect(planPrice(essentials, 11, "monthly")).toBe(64);
    expect(planPrice(essentials, 25, "monthly")).toBe(120);
    expect(planPrice(essentials, 50, "monthly")).toBe(195);
    expect(planPrice(essentials, 51, "monthly")).toBe(196);
    expect(planPrice(team, 25, "monthly")).toBe(180);
    expect(planPrice(team, 50, "monthly")).toBe(255);
    expect(planPrice(team, 52, "monthly")).toBe(259);
  });

  it("never prices fewer than one channel", () => {
    expect(planPrice(essentials, 0, "monthly")).toBe(6);
  });
});

describe("planStanding", () => {
  it("treats no subscription as the free plan", () => {
    expect(planStanding(undefined)).toEqual({
      name: undefined,
      channelLimit: FREE_CHANNEL_LIMIT,
      paid: false,
    });
  });

  it("uses an active subscription and its channel limit", () => {
    expect(
      planStanding({ plan_id: "team", status: "active", limits: { social_accounts: 12 } }),
    ).toEqual({ name: "Team", channelLimit: 12, paid: true });
  });

  it("falls back to free once a subscription is canceled", () => {
    expect(planStanding({ plan_id: "team", status: "canceled" }).paid).toBe(false);
  });
});
