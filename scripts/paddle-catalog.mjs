#!/usr/bin/env node
// Sets a Paddle account up for selling PostMovo's plans: a product for each
// plan and for the pack of X posts with a link, their prices, the webhook and
// the browser token. Safe to run again: it keeps what matches, replaces a price
// that changed and archives the prices of what is no longer sold.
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
const packagesFile = path.join(root, "apps/server/internal/services/postmovoplans/packages.json");
const API = {
  sandbox: "https://sandbox-api.paddle.com",
  production: "https://api.paddle.com",
};
// The server reads the subscription again on every event of it, so all of them do
// the same. A completed payment adds a pack.
const EVENTS = [
  "subscription.activated",
  "subscription.canceled",
  "subscription.created",
  "subscription.past_due",
  "subscription.paused",
  "subscription.resumed",
  "subscription.trialing",
  "subscription.updated",
  "transaction.completed",
];

const PRODUCTS = {
  essentials: {
    name: "PostMovo Essentials",
    description: (channels) =>
      `Plan, schedule and publish posts to ${channels} channels of your own, for one person.`,
  },
  team: {
    name: "PostMovo Team",
    description: (channels) =>
      `Plan, schedule and publish posts to ${channels} channels, with team members and approvals.`,
  },
  agency: {
    name: "PostMovo Agency",
    description: (channels) =>
      `Plan, schedule and publish posts to ${channels} channels, with team members and approvals.`,
  },
};

// The pack that adds X posts with a link to any plan.
const X_LINKS = "x_links";

/** The products as the server's own package list describes them. */
function catalogProducts({ packages }) {
  const plans = Object.entries(packages).map(([plan, { channels }]) => ({
    plan,
    body: {
      name: PRODUCTS[plan].name,
      description: PRODUCTS[plan].description(channels),
      custom_data: { postmovo_plan: plan },
    },
  }));
  const pack = {
    plan: X_LINKS,
    body: {
      name: "PostMovo X posts with a link",
      description: "Posts on X that contain a link, added to a plan. They do not expire.",
      custom_data: { postmovo_plan: X_LINKS },
    },
  };
  return [...plans, pack];
}

/** Every price the server asks Paddle for. */
function catalogPrices(catalog) {
  const { price, posts } = catalog.x_link_pack;
  const pack = {
    key: X_LINKS,
    plan: X_LINKS,
    body: {
      name: `${posts} posts`,
      description: `${posts} X posts with a link, paid once`,
      unit_price: { amount: String(price * 100), currency_code: "USD" },
      billing_cycle: null,
      trial_period: null,
      quantity: { minimum: 1, maximum: 1 },
      tax_mode: "external",
      custom_data: { postmovo_price: X_LINKS },
    },
  };
  return [...planPrices(catalog), pack];
}

/** Each plan by the month and by the year, with the free trial and without. */
function planPrices({ yearly_months: yearlyMonths, trial_days: trialDays, packages }) {
  return Object.entries(packages).flatMap(([plan, { monthly }]) =>
    ["monthly", "yearly"].flatMap((cycle) =>
      [false, true].map((trial) => {
        const key = [plan, cycle, ...(trial ? ["trial"] : [])].join(":");
        const yearly = cycle === "yearly";
        return {
          key,
          plan,
          body: {
            name: yearly ? "Yearly" : "Monthly",
            description: `${PRODUCTS[plan].name}, billed ${cycle}${trial ? `, ${trialDays} days free` : ""}`,
            unit_price: {
              amount: String(monthly * (yearly ? yearlyMonths : 1) * 100),
              currency_code: "USD",
            },
            billing_cycle: { interval: yearly ? "year" : "month", frequency: 1 },
            trial_period: trial
              ? { interval: "day", frequency: trialDays, requires_payment_method: true }
              : null,
            quantity: { minimum: 1, maximum: 1 },
            tax_mode: "external",
            custom_data: { postmovo_price: key },
          },
        };
      }),
    ),
  );
}

function samePrice(existing, body) {
  return (
    existing.name === body.name &&
    existing.unit_price.amount === body.unit_price.amount &&
    existing.unit_price.currency_code === body.unit_price.currency_code &&
    existing.billing_cycle?.interval === body.billing_cycle?.interval &&
    existing.billing_cycle?.frequency === body.billing_cycle?.frequency &&
    existing.trial_period?.interval === body.trial_period?.interval &&
    existing.trial_period?.frequency === body.trial_period?.frequency &&
    existing.trial_period?.requires_payment_method === body.trial_period?.requires_payment_method &&
    existing.quantity.minimum === body.quantity.minimum &&
    existing.quantity.maximum === body.quantity.maximum &&
    existing.tax_mode === body.tax_mode
  );
}

/** Brings the account in line with the package list. `call(method, path, body)` returns Paddle's `data`. */
export async function syncCatalog({ call, catalog, appURL }) {
  const done = { products: 0, prices: 0, replaced: 0, webhook: false, token: false };
  const products = {};
  const existingProducts = await call("GET", "/products?status=active&per_page=200");
  for (const { plan, body } of catalogProducts(catalog)) {
    let found = existingProducts.find((entry) => entry.custom_data?.postmovo_plan === plan);
    if (!found) {
      found = await call("POST", "/products", { ...body, tax_category: "saas" });
      done.products++;
    } else if (found.name !== body.name || found.description !== body.description) {
      await call("PATCH", `/products/${found.id}`, {
        name: body.name,
        description: body.description,
      });
    }
    products[plan] = found.id;
  }

  // Archived prices keep billing the subscriptions that already have them.
  const retired = new Map(
    (await call("GET", "/prices?status=active&per_page=200"))
      .filter((price) => price.custom_data?.postmovo_price)
      .map((price) => [price.id, price]),
  );
  for (const { key, plan, body } of catalogPrices(catalog)) {
    const kept = [...retired.values()].find(
      (price) => price.custom_data.postmovo_price === key && samePrice(price, body),
    );
    if (kept) {
      retired.delete(kept.id);
      continue;
    }
    await call("POST", "/prices", { ...body, product_id: products[plan] });
    done.prices++;
  }
  for (const id of retired.keys()) {
    await call("PATCH", `/prices/${id}`, { status: "archived" });
    done.replaced++;
  }

  const destination = `${appURL}/api/v1/plans/paddle/webhook`;
  const webhooks = await call("GET", "/notification-settings?per_page=200");
  let webhook = webhooks.find((entry) => entry.destination === destination && entry.active);
  if (!webhook) {
    webhook = await call("POST", "/notification-settings", {
      description: "PostMovo plans",
      type: "url",
      destination,
      subscribed_events: EVENTS,
      api_version: 1,
    });
    done.webhook = true;
  } else if (
    EVENTS.some((event) => !webhook.subscribed_events.some(({ name }) => name === event))
  ) {
    await call("PATCH", `/notification-settings/${webhook.id}`, { subscribed_events: EVENTS });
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
    // The lists here never pass one page: 4 products, 13 prices, a handful of settings.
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
    catalog: JSON.parse(await readFile(packagesFile, "utf8")),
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
