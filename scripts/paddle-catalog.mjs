#!/usr/bin/env node
// Sets a Paddle account up for selling PostMovo's plans: the two products,
// their prices per channel rate, the webhook and the browser token. Safe to run
// again: it keeps what matches and replaces a price whose rate changed.
//
//   OPENPOST_PADDLE_API_KEY=... OPENPOST_PADDLE_ENVIRONMENT=sandbox \
//     node scripts/paddle-catalog.mjs --app https://app.postmovo.com --out <file outside the repository>
//
// The output file receives the server's OPENPOST_PADDLE_* settings as JSON.
// Nothing secret is printed.
import { chmod, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const ratesFile = path.join(root, "apps/server/internal/services/postmovobilling/rates.json");
const API = {
  sandbox: "https://sandbox-api.paddle.com",
  production: "https://api.paddle.com",
};
// The server reads the subscription again on every event, so all of them do the same.
export const SUBSCRIPTION_EVENTS = [
  "activated",
  "canceled",
  "created",
  "past_due",
  "paused",
  "resumed",
  "trialing",
  "updated",
].map((event) => `subscription.${event}`);

const PRODUCTS = {
  essentials: {
    name: "PostMovo Essentials",
    description: "Plan, schedule and publish posts to your own channels. Priced per channel.",
  },
  team: {
    name: "PostMovo Team",
    description: "Essentials with team members, access levels and approvals. Priced per channel.",
  },
};

/** Every price the server asks Paddle for, from the server's own rates. */
export function catalogPrices({ yearly_months: yearlyMonths, plans }) {
  return Object.entries(plans).flatMap(([plan, rates]) =>
    rates.flatMap((rate, tier) => {
      const first = (rates[tier - 1]?.through ?? 0) + 1;
      return ["monthly", "yearly"].map((cycle) => ({
        key: `${plan}:${cycle}:${tier}`,
        plan,
        body: {
          name: `Channels ${first}-${rate.through}, ${cycle}`,
          description: `${PRODUCTS[plan].name}: channels ${first}-${rate.through}, ${cycle}`,
          unit_price: {
            amount: String(rate.monthly * (cycle === "yearly" ? yearlyMonths : 1) * 100),
            currency_code: "USD",
          },
          billing_cycle: { interval: cycle === "yearly" ? "year" : "month", frequency: 1 },
          quantity: { minimum: 1, maximum: rate.through - first + 1 },
          tax_mode: "external",
          custom_data: { postmovo_price: `${plan}:${cycle}:${tier}` },
        },
      }));
    }),
  );
}

function samePrice(existing, body) {
  return (
    existing.unit_price.amount === body.unit_price.amount &&
    existing.unit_price.currency_code === body.unit_price.currency_code &&
    existing.billing_cycle?.interval === body.billing_cycle.interval &&
    existing.billing_cycle?.frequency === body.billing_cycle.frequency &&
    existing.quantity.minimum === body.quantity.minimum &&
    existing.quantity.maximum === body.quantity.maximum &&
    existing.tax_mode === body.tax_mode
  );
}

/** Brings the account in line with the rates. `call(method, path, body)` returns Paddle's `data`. */
export async function syncCatalog({ call, rates, appURL }) {
  const done = { products: 0, prices: 0, replaced: 0, webhook: false, token: false };
  const products = {};
  const existingProducts = await call("GET", "/products?status=active&per_page=200");
  for (const [plan, product] of Object.entries(PRODUCTS)) {
    let found = existingProducts.find((entry) => entry.custom_data?.postmovo_plan === plan);
    if (!found) {
      found = await call("POST", "/products", {
        ...product,
        tax_category: "saas",
        custom_data: { postmovo_plan: plan },
      });
      done.products++;
    }
    products[plan] = found.id;
  }

  const existingPrices = await call("GET", "/prices?status=active&per_page=200");
  for (const { key, plan, body } of catalogPrices(rates)) {
    const current = existingPrices.filter((price) => price.custom_data?.postmovo_price === key);
    const kept = current.find((price) => samePrice(price, body));
    if (!kept) {
      await call("POST", "/prices", { ...body, product_id: products[plan] });
      done.prices++;
    }
    // Archived prices keep billing the subscriptions that already have them.
    for (const price of current) {
      if (price === kept) continue;
      await call("PATCH", `/prices/${price.id}`, { status: "archived" });
      done.replaced++;
    }
  }

  const destination = `${appURL}/api/v1/plans/paddle/webhook`;
  const webhooks = await call("GET", "/notification-settings?per_page=200");
  let webhook = webhooks.find((entry) => entry.destination === destination && entry.active);
  if (!webhook) {
    webhook = await call("POST", "/notification-settings", {
      description: "PostMovo plans",
      type: "url",
      destination,
      subscribed_events: SUBSCRIPTION_EVENTS,
      api_version: 1,
    });
    done.webhook = true;
  }

  const tokenName = "PostMovo checkout";
  const tokens = await call("GET", "/client-tokens?status=active&per_page=200");
  let token = tokens.find((entry) => entry.name === tokenName);
  if (!token) {
    token = await call("POST", "/client-tokens", { name: tokenName, description: appURL });
    done.token = true;
  }
  return { done, clientToken: token.token, webhookSecret: webhook.endpoint_secret_key };
}

export function paddleCaller(base, apiKey, request = fetch) {
  return async (method, route, body) => {
    const response = await request(base + route, {
      method,
      headers: {
        authorization: `Bearer ${apiKey}`,
        "paddle-version": "1",
        ...(body ? { "content-type": "application/json" } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
      signal: AbortSignal.timeout(20_000),
    });
    const answer = await response.json().catch(() => ({}));
    if (!response.ok) {
      const { code = "unknown", detail = "" } = answer.error ?? {};
      throw new Error(
        `Paddle refused ${method} ${route.split("?")[0]}: ${response.status} ${code} ${detail}`,
      );
    }
    // The lists here never pass one page: 2 products, 16 prices, a handful of settings.
    if (answer.meta?.pagination?.has_more) throw new Error(`${route} has more than one page`);
    return answer.data;
  };
}

function option(name) {
  const index = process.argv.indexOf(`--${name}`);
  return index === -1 ? "" : (process.argv[index + 1] ?? "");
}

async function main() {
  const { OPENPOST_PADDLE_API_KEY: apiKey, OPENPOST_PADDLE_ENVIRONMENT: environment } = process.env;
  const appURL = option("app").replace(/\/$/, "");
  const out = option("out") && path.resolve(option("out"));
  if (!apiKey || !API[environment] || !appURL.startsWith("https://") || !out) {
    throw new Error(
      "Set OPENPOST_PADDLE_API_KEY and OPENPOST_PADDLE_ENVIRONMENT (sandbox or production), and pass --app https://… and --out <file>.",
    );
  }
  if (!path.relative(root, out).startsWith("..")) {
    throw new Error("--out holds secrets, so it must be outside the repository.");
  }
  const { done, clientToken, webhookSecret } = await syncCatalog({
    call: paddleCaller(API[environment], apiKey),
    rates: JSON.parse(await readFile(ratesFile, "utf8")),
    appURL,
  });
  const settings = {
    OPENPOST_PADDLE_API_KEY: apiKey,
    OPENPOST_PADDLE_ENVIRONMENT: environment,
    OPENPOST_PADDLE_CLIENT_TOKEN: clientToken,
    OPENPOST_PADDLE_WEBHOOK_SECRET: webhookSecret,
  };
  await writeFile(out, `${JSON.stringify(settings, null, 2)}\n`, { mode: 0o600 });
  await chmod(out, 0o600);
  console.log(
    `${environment}: ${done.products} products and ${done.prices} prices created, ${done.replaced} old prices archived, webhook ${done.webhook ? "created" : "kept"}, browser token ${done.token ? "created" : "kept"}. Settings written to ${out}.`,
  );
  console.log(`Set the default payment link to ${appURL}/subscribe in Checkout settings.`);
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  await main().catch((error) => {
    console.error(error.message);
    process.exitCode = 1;
  });
}
