import { expect, expectTypeOf, it, vi } from "vitest";
import { PostMovo, type ProviderInfo, type ProviderReadiness } from "./index";

const facts = {
  configuration: "configured",
  local_test: "passed",
  live_certification: "verified",
  approval: "approved",
  authorization: "authorized",
  control: "enabled",
  policy: "allowed",
};
const decision = {
  state: "ready",
  executable: true,
  connectable: true,
  publishable: true,
  discoverable: true,
  observable: true,
  analytics_ready: true,
  advertisable: true,
  facts,
};

it("exposes readiness and provider catalog wire fields to typed SDK callers", async () => {
  const fetch = vi.fn(
    async (url: string | URL | Request) =>
      new Response(
        JSON.stringify(
          String(url).includes("/provider-readiness")
            ? {
                providers: [
                  {
                    provider: "discord",
                    state: "ready",
                    connectable: true,
                    advertisable: true,
                    configured_app_state: "configured",
                    connected_accounts: 1,
                    facts,
                    profiles: [
                      {
                        social_account_id: "acc-1",
                        output_profile: "discord.text",
                        immediate: decision,
                        scheduled: decision,
                      },
                    ],
                  },
                ],
              }
            : [
                {
                  platform: "discord",
                  display_name: "Discord",
                  auth_mode: "bot",
                  configured: true,
                  readiness: decision,
                },
              ],
        ),
        { headers: { "Content-Type": "application/json" } },
      ),
  );
  const client = new PostMovo({ baseUrl: "https://example.test", token: "tok", fetch });
  const [row] = await client.accounts.readiness("ws-1");
  const [network] = await client.accounts.providers();
  expect(fetch.mock.calls[0]?.[0]).toBe(
    "https://example.test/api/v1/provider-readiness?workspace_id=ws-1",
  );
  expect(row?.provider).toBe("discord");
  expect(row?.state).toBe("ready");
  expect(network?.configured).toBe(true);
  expect(row?.profiles?.[0]?.scheduled.publishable).toBe(true);
  expect(network?.readiness.facts.authorization).toBe("authorized");
  expectTypeOf<ProviderReadiness["provider"]>().toEqualTypeOf<string>();
  expectTypeOf<ProviderReadiness["state"]>().toEqualTypeOf<string>();
  expectTypeOf<ProviderReadiness["connected_accounts"]>().toEqualTypeOf<number>();
  expectTypeOf<ProviderInfo["configured"]>().toEqualTypeOf<boolean>();
  expectTypeOf<ProviderInfo["display_name"]>().toEqualTypeOf<string>();
});

it("returns the advertised empty provider list for a schema-legal null response", async () => {
  const fetch = vi.fn(
    async () => new Response("null", { headers: { "Content-Type": "application/json" } }),
  );
  const client = new PostMovo({ baseUrl: "https://example.test", token: "tok", fetch });
  expect(await client.accounts.providers()).toEqual([]);
});
