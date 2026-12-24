import assert from "node:assert/strict";
import test from "node:test";

import { syncCatalog } from "./paddle-catalog.mjs";

const appURL = "https://app.example.com";
const catalog = (essentials) => ({
  yearly_months: 10,
  trial_days: 14,
  packages: {
    essentials: { monthly: essentials, channels: 5 },
    team: { monthly: 39, channels: 15 },
  },
});

function fakePaddle() {
  const stored = { products: [], prices: [], "notification-settings": [], "client-tokens": [] };
  const call = async (method, route, body) => {
    const [, kind, id] = route.split("?")[0].split("/");
    if (method === "GET") return stored[kind].filter((entry) => entry.status !== "archived");
    if (method === "PATCH") {
      return Object.assign(
        stored[kind].find((entry) => entry.id === id),
        body,
      );
    }
    const entry = { ...body, id: `${kind}_${stored[kind].length + 1}`, active: true };
    if (kind === "client-tokens") entry.token = "live_browser";
    if (kind === "notification-settings") entry.endpoint_secret_key = "pdl_ntfset_secret";
    stored[kind].push(entry);
    return entry;
  };
  return { stored, call };
}

const active = (stored) => stored.prices.filter((price) => price.status !== "archived");

test("creates the catalog once and keeps it on the next run", async () => {
  const { stored, call } = fakePaddle();
  const first = await syncCatalog({ call, catalog: catalog(19), appURL });
  assert.deepEqual(first.done, { products: 2, prices: 8, replaced: 0, webhook: true, token: true });
  assert.equal(first.clientToken, "live_browser");
  assert.equal(first.webhookSecret, "pdl_ntfset_secret");
  assert.equal(
    stored["notification-settings"][0].destination,
    "https://app.example.com/api/v1/plans/paddle/webhook",
  );
  assert.match(stored.products[0].description, /5 channels/);

  const priced = Object.fromEntries(
    stored.prices.map((price) => [price.custom_data.postmovo_price, price]),
  );
  assert.equal(priced["essentials:monthly"].unit_price.amount, "1900");
  assert.equal(priced["essentials:monthly"].trial_period, null);
  assert.equal(priced["team:yearly:trial"].unit_price.amount, "39000");
  assert.deepEqual(priced["team:yearly:trial"].billing_cycle, { interval: "year", frequency: 1 });
  assert.deepEqual(priced["team:yearly:trial"].trial_period, {
    interval: "day",
    frequency: 14,
    requires_payment_method: true,
  });

  const second = await syncCatalog({ call, catalog: catalog(19), appURL });
  assert.deepEqual(second.done, {
    products: 0,
    prices: 0,
    replaced: 0,
    webhook: false,
    token: false,
  });
});

test("replaces only the prices that changed", async () => {
  const { stored, call } = fakePaddle();
  await syncCatalog({ call, catalog: catalog(19), appURL });
  const { done } = await syncCatalog({ call, catalog: catalog(24), appURL });
  assert.equal(done.prices, 4);
  assert.equal(done.replaced, 4);
  assert.deepEqual(
    active(stored)
      .filter((price) => price.custom_data.postmovo_price === "essentials:monthly")
      .map((price) => price.unit_price.amount),
    ["2400"],
  );
});

test("archives the prices of a plan that is no longer sold and leaves other products alone", async () => {
  const { stored, call } = fakePaddle();
  stored.prices.push(
    { id: "old", custom_data: { postmovo_price: "team:monthly:0" } },
    { id: "foreign", custom_data: null },
  );
  const { done } = await syncCatalog({ call, catalog: catalog(19), appURL });
  assert.equal(done.replaced, 1);
  assert.equal(stored.prices.find((price) => price.id === "old").status, "archived");
  assert.equal(stored.prices.find((price) => price.id === "foreign").status, undefined);
});
