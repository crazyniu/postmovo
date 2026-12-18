import { describe, expect, it } from "vitest";
import { isHiddenAreaRoute, optionalAreas, suggestedChannelPlatforms } from "./shell.ts";

describe("PostMovo sidebar areas", () => {
  it("keeps limited areas in the admin box and moves released ones to the main list", () => {
    const { released, adminOnly } = optionalAreas(["studio", "grow", "sso"]);
    expect(adminOnly.map((area) => area.href)).toEqual(["/studio", "/grow"]);
    expect(released.map((area) => area.href)).toEqual([
      "/workflows",
      "/inbox/messages",
      "/analytics/links",
      "/media",
      "/themes",
    ]);
  });

  it("suggests networks the workspace has not connected", () => {
    expect(suggestedChannelPlatforms(["x", "linkedin"])).toEqual([
      "bluesky",
      "facebook",
      "instagram",
      "tiktok",
    ]);
  });

  it("recognises pages of hidden areas only", () => {
    expect(isHiddenAreaRoute("/video-editor/abc", ["studio"])).toBe(true);
    expect(isHiddenAreaRoute("/inbox/messages", ["messages"])).toBe(true);
    expect(isHiddenAreaRoute("/inbox/engagement", ["messages"])).toBe(false);
    expect(isHiddenAreaRoute("/mediakit", ["media_library"])).toBe(false);
    expect(isHiddenAreaRoute("/studio", [])).toBe(false);
  });
});
