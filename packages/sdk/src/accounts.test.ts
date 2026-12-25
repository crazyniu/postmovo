import { expect, expectTypeOf, it, vi } from "vitest";
import { PostMovo, type DestinationOption } from "./index";

it("returns typed TikTok privacy choices for automation", async () => {
  const fetch = vi.fn(
    async (url: string | URL | Request, _init?: RequestInit) =>
      new Response(
        JSON.stringify(
          String(url).includes("/destination-options")
            ? { options: { tiktok_privacy_levels: [{ value: "SELF_ONLY", label: "Only me" }] } }
            : {},
        ),
        { headers: { "Content-Type": "application/json" } },
      ),
  );
  const client = new PostMovo({ baseUrl: "https://example.test", token: "tok", fetch });
  const groups = await client.accounts.destinationOptions("acc/tiktok");
  expect(fetch.mock.calls[0]?.[0]).toBe(
    "https://example.test/api/v1/accounts/acc%2Ftiktok/destination-options",
  );
  expect(groups.tiktok_privacy_levels?.map((choice) => choice.value)).toEqual(["SELF_ONLY"]);
  expect(groups.tiktok_privacy_levels?.[0]?.label).toBe("Only me");
  expectTypeOf<DestinationOption["value"]>().toEqualTypeOf<string>();
  expectTypeOf<DestinationOption["label"]>().toEqualTypeOf<string>();
  const choice = groups.tiktok_privacy_levels?.[0];
  if (!choice) throw new Error("missing TikTok privacy option");
  await client.posts.upsertVariants("post1", 2, [
    { social_account_id: "acc/tiktok", settings: { privacy_level: choice.value } },
    { social_account_id: "acc-slack", settings: { unfurl_links: false } },
    { social_account_id: "acc-discord", settings: { tts: true, crosspost: true } },
  ]);
  expect(JSON.parse(String(fetch.mock.calls[1]?.[1]?.body))).toMatchObject({
    renditions: [
      { settings: { privacy_level: "SELF_ONLY" } },
      { settings: { unfurl_links: false } },
      { settings: { tts: true, crosspost: true } },
    ],
  });
});

it("returns an empty array for nullable choice groups permitted by the API contract", async () => {
  const fetch = vi.fn(
    async () =>
      new Response(
        JSON.stringify({
          options: {
            youtube_playlists: null,
            youtube_categories: [{ value: "22", label: "People & Blogs" }],
          },
        }),
        {
          headers: { "Content-Type": "application/json" },
        },
      ),
  );
  const client = new PostMovo({ baseUrl: "https://example.test", token: "tok", fetch });
  const groups = await client.accounts.destinationOptions("acc-yt");
  expect(groups.youtube_playlists).toEqual([]);
  expect(groups.youtube_categories).toEqual([{ value: "22", label: "People & Blogs" }]);
});
