import { createHash } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { afterEach, describe, expect, it, vi } from "vitest";
import { assetName, assetTarget } from "./platform";
import {
  downloadUrl,
  explicitBinaryPath,
  parseChecksum,
  releaseTag,
  resolveBinaryPath,
} from "./resolve";

const BINARY = new Uint8Array([7, 7, 7]);
const BINARY_HEX = createHash("sha256").update(BINARY).digest("hex");

function mockFetch(routes: Record<string, Response>): typeof fetch {
  return vi.fn(async (url: string | URL | Request) => {
    const response = routes[String(url)];
    if (!response) return new Response("not found", { status: 404 });
    return response;
  }) as unknown as typeof fetch;
}

describe("resolve", () => {
  afterEach(() => {
    vi.unstubAllEnvs();
  });

  it("prefers the POSTMOVO_CLI_TAG override", () => {
    vi.stubEnv("POSTMOVO_CLI_TAG", "cli-v9.9.9");
    expect(releaseTag()).toBe("cli-v9.9.9");
  });

  it("returns explicit binary paths without touching the network", async () => {
    vi.stubEnv("POSTMOVO_CLI_BIN", "/usr/local/bin/postmovo");
    expect(explicitBinaryPath("postmovo")).toBe("/usr/local/bin/postmovo");
    const fetch = vi.fn();
    expect(await resolveBinaryPath({ fetch: fetch as unknown as typeof fetch })).toBe(
      "/usr/local/bin/postmovo",
    );
    expect(fetch).not.toHaveBeenCalled();
  });

  it("downloads the pinned release, verifies it and reuses the cached binary", async () => {
    const dir = mkdtempSync(path.join(tmpdir(), "postmovo-test-"));
    try {
      const { postmovo } = JSON.parse(
        readFileSync(new URL("../package.json", import.meta.url), "utf8"),
      );
      const tag = postmovo.releaseTag;
      expect(tag).toMatch(/^cli-v\d+\.\d+\.\d+$/);
      const releaseAssets: Record<string, string> = {
        "linux-x64": "postmovo-linux-amd64",
        "linux-arm64": "postmovo-linux-arm64",
        "darwin-arm64": "postmovo-darwin-arm64",
        "darwin-x64": "postmovo-darwin-amd64",
        "win32-x64": "postmovo-windows-amd64.exe",
      };
      const asset = releaseAssets[`${process.platform}-${process.arch}`];
      if (!asset)
        throw new Error(`No release asset fixture for ${process.platform}-${process.arch}`);
      const url = `https://github.com/crazyniu/postmovo/releases/download/${tag}/${asset}`;
      const fetch = mockFetch({
        [url]: new Response(BINARY, { status: 200 }),
        [`${url}.sha256`]: new Response(`${BINARY_HEX}  ${asset}\n`, {
          status: 200,
        }),
      });
      const resolved = await resolveBinaryPath({
        binary: "postmovo",
        cacheDir: dir,
        fetch,
      });
      expect(resolved).toBe(path.join(dir, tag, asset));
      expect([...readFileSync(resolved)]).toEqual([...BINARY]);
      // A cached binary short-circuits the network entirely.
      const cached = await resolveBinaryPath({
        binary: "postmovo",
        cacheDir: dir,
        fetch: mockFetch({}),
      });
      expect(cached).toBe(resolved);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it("fails closed on a checksum mismatch", async () => {
    const dir = mkdtempSync(path.join(tmpdir(), "postmovo-test-"));
    try {
      const tag = "cli-v0.0.9";
      const asset = assetName("postmovo", assetTarget());
      const fetch = mockFetch({
        [downloadUrl(tag, asset)]: new Response(BINARY, { status: 200 }),
        [downloadUrl(tag, `${asset}.sha256`)]: new Response(`${"0".repeat(64)}  ${asset}\n`, {
          status: 200,
        }),
      });
      await expect(
        resolveBinaryPath({ binary: "postmovo", releaseTag: tag, cacheDir: dir, fetch }),
      ).rejects.toThrow(/Checksum mismatch/);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it("fails closed when the release predates checksum assets", async () => {
    const dir = mkdtempSync(path.join(tmpdir(), "postmovo-test-"));
    try {
      const tag = "cli-v0.0.9";
      const asset = assetName("postmovo", assetTarget());
      const fetch = mockFetch({
        [downloadUrl(tag, asset)]: new Response(BINARY, { status: 200 }),
      });
      await expect(
        resolveBinaryPath({ binary: "postmovo", releaseTag: tag, cacheDir: dir, fetch }),
      ).rejects.toThrow(/Checksum verification is required/);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it("parses sha256sum output bound to the asset name", () => {
    const asset = assetName("postmovo", assetTarget());
    expect(parseChecksum(`${BINARY_HEX}  ${asset}\n`, asset)).toBe(BINARY_HEX);
    expect(() => parseChecksum("not a checksum\n", asset)).toThrow(/SHA-256/);
    expect(() => parseChecksum(`${BINARY_HEX}  some-other-binary\n`, asset)).toThrow(/SHA-256/);
  });

  it("rejects release tags outside the release shape", async () => {
    const dir = mkdtempSync(path.join(tmpdir(), "postmovo-test-"));
    try {
      await expect(
        resolveBinaryPath({ binary: "postmovo", releaseTag: "latest", cacheDir: dir }),
      ).rejects.toThrow(/expected a release tag/);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });

  it.each(["missing", "mismatched"])(
    "replaces a cached binary with a %s checksum",
    async (checksum) => {
      const dir = mkdtempSync(path.join(tmpdir(), "postmovo-test-"));
      const { writeFileSync } = await import("node:fs");
      try {
        const tag = "cli-v0.0.9";
        const asset = assetName("postmovo", assetTarget());
        const cached = path.join(dir, tag, asset);
        const { mkdirSync } = await import("node:fs");
        mkdirSync(path.dirname(cached), { recursive: true });
        writeFileSync(cached, new Uint8Array([9, 9, 9]));
        if (checksum === "mismatched") writeFileSync(`${cached}.hex`, `${BINARY_HEX}\n`);
        const fetch = mockFetch({
          [downloadUrl(tag, asset)]: new Response(BINARY, { status: 200 }),
          [downloadUrl(tag, `${asset}.sha256`)]: new Response(`${BINARY_HEX}  ${asset}\n`, {
            status: 200,
          }),
        });
        const resolved = await resolveBinaryPath({
          binary: "postmovo",
          releaseTag: tag,
          cacheDir: dir,
          fetch,
        });
        expect(resolved).toBe(cached);
        expect(fetch).toHaveBeenCalledTimes(2);
        expect([...readFileSync(resolved)]).toEqual([...BINARY]);
        expect(readFileSync(`${resolved}.hex`, "utf8").trim()).toBe(BINARY_HEX);
      } finally {
        rmSync(dir, { recursive: true, force: true });
      }
    },
  );

  it("refuses oversized downloads", async () => {
    const dir = mkdtempSync(path.join(tmpdir(), "postmovo-test-"));
    try {
      const tag = "cli-v0.0.9";
      const asset = assetName("postmovo", assetTarget());
      const fetch = mockFetch({
        [downloadUrl(tag, asset)]: new Response(BINARY, {
          status: 200,
          headers: { "content-length": String(1024 * 1024 * 1024) },
        }),
      });
      await expect(
        resolveBinaryPath({ binary: "postmovo", releaseTag: tag, cacheDir: dir, fetch }),
      ).rejects.toThrow(/exceeds/);
    } finally {
      rmSync(dir, { recursive: true, force: true });
    }
  });
});
