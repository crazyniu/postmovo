import { expect, it } from "vitest";
import { render } from "vitest-browser-svelte";
import SocialPreview from "./SocialPreview.svelte";
import { createPreviewModel } from "./model";

it.each([280, 320, 400])("keeps the dated X preview inside its header at %i px", async (width) => {
  const host = document.createElement("div");
  host.style.width = width + "px";
  document.body.append(host);
  try {
    const screen = render(SocialPreview, {
      target: host,
      props: {
        model: createPreviewModel({
          platform: "x",
          identity: {
            displayName: "A very long display name with many letters",
            handle: "longhandlelonghandlelonghandle",
          },
          createdAtLabel: "Jan 8, 2027, 12:00 PM",
          segments: [{ id: "one", text: "Hello" }],
        }),
      },
    });
    await expect.element(screen.getByLabelText("X post preview")).toBeVisible();
    const time = host.querySelector(".name-line .author-time") as HTMLElement;
    const more = host.querySelector(".more")!;
    expect(time.getBoundingClientRect().right).toBeLessThanOrEqual(
      more.getBoundingClientRect().left + 1,
    );
    expect(time.scrollWidth).toBeLessThanOrEqual(time.clientWidth + 1);
  } finally {
    host.remove();
  }
});

it("caps a long localized time in a very narrow verified X preview", async () => {
  const host = document.createElement("div");
  host.style.width = "220px";
  document.body.append(host);
  try {
    const screen = render(SocialPreview, {
      target: host,
      props: {
        model: createPreviewModel({
          platform: "x",
          identity: {
            displayName: "A very long display name",
            handle: "averylonghandle",
            verified: true,
          },
          createdAtLabel: "8 de janeiro de 2027, 12:00",
          segments: [{ id: "one", text: "Hello" }],
        }),
      },
    });
    await expect.element(screen.getByLabelText("X post preview")).toBeVisible();
    const time = host.querySelector(".name-line .author-time") as HTMLElement;
    const more = host.querySelector(".more")!;
    const badge = host.querySelector(".verified-badge")!;
    expect(time.getBoundingClientRect().right).toBeLessThanOrEqual(
      more.getBoundingClientRect().left + 1,
    );
    expect(badge.getBoundingClientRect().width).toBeGreaterThan(0);
    expect(badge.getBoundingClientRect().right).toBeLessThanOrEqual(
      time.getBoundingClientRect().left + 1,
    );
  } finally {
    host.remove();
  }
});

it("cuts a long handle before a name that fits", async () => {
  const host = document.createElement("div");
  host.style.width = "320px";
  document.body.append(host);
  try {
    const screen = render(SocialPreview, {
      target: host,
      props: {
        model: createPreviewModel({
          platform: "x",
          identity: {
            displayName: "Maple Coffee",
            handle: "maplecoffeeroastersofficialaccount",
          },
          segments: [{ id: "one", text: "Hello" }],
        }),
      },
    });
    await expect.element(screen.getByLabelText("X post preview")).toBeVisible();
    const name = host.querySelector(".name-line strong") as HTMLElement;
    const handle = host.querySelector(".name-line span") as HTMLElement;
    expect(handle.scrollWidth).toBeGreaterThan(handle.clientWidth);
    expect(name.scrollWidth).toBeLessThanOrEqual(name.clientWidth);
  } finally {
    host.remove();
  }
});
