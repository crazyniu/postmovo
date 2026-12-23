import assert from "node:assert/strict";
import test from "node:test";

import { syncCatalog } from "./paddle-catalog.mjs";

const appURL = "https://app.example.com";
const rates = (first) => ({
  yearly_months: 10,
  plans: {
    essentials: [
      { through: 10, monthly: first },
      { through: 25, monthly: 4 },
    ],
    team: [{ through: 10, monthly: 12 }],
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

test("creates the catalog once and keeps it on the next run", async () => {
  const { stored, call } = fakePaddle();
  const first = await syncCatalog({ call, rates: rates(6), appURL });
  assert.deepEqual(first.done, { products: 2, prices: 6, replaced: 0, webhook: true, token: true });
  assert.equal(first.clientToken, "live_browser");
  assert.equal(first.webhookSecret, "pdl_ntfset_secret");
  assert.equal(
    stored["notification-settings"][0].destination,
    "https://app.example.com/api/v1/plans/paddle/webhook",
  );

  const yearly = stored.prices.find(
    (price) => price.custom_data.postmovo_price === "essentials:yearly:1",
  );
  assert.equal(yearly.unit_price.amount, "4000");
  assert.deepEqual(yearly.billing_cycle, { interval: "year", frequency: 1 });
  assert.deepEqual(yearly.quantity, { minimum: 1, maximum: 15 });

  const second = await syncCatalog({ call, rates: rates(6), appURL });
  assert.deepEqual(second.done, {
    products: 0,
    prices: 0,
    replaced: 0,
    webhook: false,
    token: false,
  });
});

test("replaces only the prices whose rate changed", async () => {
  const { stored, call } = fakePaddle();
  await syncCatalog({ call, rates: rates(6), appURL });
  const { done } = await syncCatalog({ call, rates: rates(7), appURL });
  assert.equal(done.prices, 2);
  assert.equal(done.replaced, 2);
  const active = stored.prices.filter(
    (price) =>
      price.status !== "archived" && price.custom_data.postmovo_price === "essentials:monthly:0",
  );
  assert.deepEqual(
    active.map((price) => price.unit_price.amount),
    ["700"],
  );
});
