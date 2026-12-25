import assert from "node:assert/strict";
import { globSync, readFileSync } from "node:fs";
import test from "node:test";

import {
  isHiddenDocsHref,
  isHiddenDocsPage,
  postmovoDocsMarkdown,
  postmovoDocsSearchDescription,
  postmovoDocsSearchTitle,
  postmovoDocsText,
} from "../packages/social-images/src/postmovo-docs.js";
import { postmovoPublicOpenAPI } from "../packages/social-images/src/postmovo-openapi.js";

test("prose carries PostMovo's name and identifiers keep upstream's", () => {
  assert.equal(
    postmovoDocsText(
      "An OpenPost account. OpenPost's queue, OpenPostError, @getopenpost/OpenPost.",
    ),
    "A PostMovo account. PostMovo's queue, OpenPostError, @getopenpost/OpenPost.",
  );
  assert.equal(postmovoDocsText("On OpenPost Hosted, pick a plan."), "On PostMovo, pick a plan.");
  assert.equal(
    postmovoDocsText("An OpenPost account, Hosted or self-hosted"),
    "A PostMovo account",
  );
});

test("code, link targets and addresses are left byte for byte", () => {
  const source = [
    "Run `openpost auth login` to sign in to OpenPost.",
    "",
    "```sh",
    "# OpenPost CLI",
    "npm install -g @getopenpost/cli",
    "```",
    "",
    '<Card href="/automate/cli" icon="OpenPost" title="OpenPost CLI" />',
    "See [OpenPost releases](https://github.com/getopenpost/OpenPost/releases).",
  ].join("\n");
  assert.equal(
    postmovoDocsMarkdown(source),
    [
      "Run `openpost auth login` to sign in to PostMovo.",
      "",
      "```sh",
      "# OpenPost CLI",
      "npm install -g @getopenpost/cli",
      "```",
      "",
      '<Card href="/automate/cli" icon="OpenPost" title="PostMovo CLI" />',
      "See [PostMovo releases](https://github.com/getopenpost/OpenPost/releases).",
    ].join("\n"),
  );
});

test("links to pages that are left out lose their target or their line", () => {
  const source = [
    "- [Quickstart](/guides/quickstart)",
    "- [Use OpenPost on your phone](/guides/mobile-app)",
    "",
    "See [provider setup](/self-hosting/integrations#x) first.",
    "",
    "<Cards>",
    "  <Card",
    '    href="/self-hosting"',
    '    title="Self-host"',
    "  />",
    '  <Card href="/guides/accounts" title="Accounts" />',
    "</Cards>",
  ].join("\n");
  assert.equal(
    postmovoDocsMarkdown(source),
    [
      "- [Quickstart](/guides/quickstart)",
      "",
      "See provider setup first.",
      "",
      "<Cards>",
      '  <Card href="/guides/accounts" title="Accounts" />',
      "</Cards>",
    ].join("\n"),
  );
});

test("a table row that only leads to pages that are left out is dropped", () => {
  const source = [
    "| Choice | Result |",
    "| --- | --- |",
    "| **Upload** | A file from [Media](/guides/media-library) |",
    "| **Design an image** | A new [Image Editor](/image-editor) design |",
    "| **Plain** | No link at all |",
  ].join("\n");
  assert.equal(
    postmovoDocsMarkdown(source),
    [
      "| Choice | Result |",
      "| --- | --- |",
      "| **Upload** | A file from [Media](/guides/media-library) |",
      "| **Plain** | No link at all |",
    ].join("\n"),
  );
});

test("only the unpublished sections are hidden", () => {
  assert.equal(isHiddenDocsPage("workflows/index.mdx"), true);
  assert.equal(isHiddenDocsPage("guides/studio.mdx"), true);
  assert.equal(isHiddenDocsPage("mcp/mcp-guide/video-editing.mdx"), true);
  assert.equal(isHiddenDocsPage("mcp/mcp-guide/index.mdx"), false);
  assert.equal(isHiddenDocsPage("automate/n8n/index.mdx"), false);
  assert.equal(isHiddenDocsPage("self-hosting/integrations/x.mdx"), true);
  assert.equal(isHiddenDocsPage("self-hosting/meta.json"), true);
  assert.equal(isHiddenDocsPage("guides/mobile-app.mdx"), true);
  assert.equal(isHiddenDocsPage("guides/meta.json"), false);
  assert.equal(isHiddenDocsPage("index.mdx"), false);
  assert.equal(isHiddenDocsHref("/self-hosting/ai#image-generation-with-fal"), true);
  assert.equal(isHiddenDocsHref("https://postmovo.com/docs/self-hosting"), true);
  assert.equal(isHiddenDocsHref("/guides/mobile"), false);
  assert.equal(isHiddenDocsHref("https://example.com/self-hosting"), false);
});

test("an example and its API page tell each other apart in search results", () => {
  const titles = ["/examples/create-tag", "/api-reference/tags/create-tag", "/automate/tags"].map(
    (route) => postmovoDocsSearchTitle(route, "Create a tag"),
  );
  assert.deepEqual(titles, [
    "Create a tag: API example",
    "Create a tag (API)",
    "Tag posts and ideas with the API",
  ]);
  assert.equal(postmovoDocsSearchTitle("/guides/team", "Invite people"), "Invite people");
});

test("an API description is cut after a whole sentence and a short one gets more words", () => {
  const route = "/api-reference/webhooks/create-webhook";
  const first = "Adds an endpoint that receives signed events.";
  assert.equal(
    postmovoDocsSearchDescription(route, `${first} ${"The secret is returned once. ".repeat(6)}`),
    `${first} ${"The secret is returned once. ".repeat(3).trim()}`,
  );
  assert.equal(
    postmovoDocsSearchDescription(route, "Sends a delivery again."),
    "Sends a delivery again. Parameters, request body, responses and code examples for the PostMovo REST API.",
  );
  // A guide's own description is written by hand and stays as it is.
  assert.equal(postmovoDocsSearchDescription("/guides/team", "Short."), "Short.");
});

test("a guide names only calls that the API reference describes", () => {
  const spec = JSON.parse(readFileSync("apps/web/openapi.json", "utf8"));
  const described = Object.entries(postmovoPublicOpenAPI(spec).paths).map(([route, item]) => ({
    route: new RegExp(`^${route.replaceAll(/\{[^}]+\}/gu, "[^/]+")}$`, "u"),
    methods: Object.keys(item).map((method) => method.toUpperCase()),
  }));
  const isDescribed = (path, method) =>
    path === "/openapi.json" ||
    described.some(
      ({ route, methods }) => route.test(path) && (!method || methods.includes(method)),
    );

  const missing = [];
  for (const file of globSync("apps/docs/content/docs/**/*.mdx")) {
    if (file.includes("/api-reference/")) continue;
    const text = readFileSync(file, "utf8");
    const named = text.matchAll(/\b(GET|POST|PUT|PATCH|DELETE) (?:\/v1)?(\/[\w{}<>/-]*[\w}>])/gu);
    const called = text.matchAll(/https:\/\/api\.postmovo\.com\/v1(\/[\w{}<>$./-]*[\w}>])/gu);
    for (const [, method, path] of named) {
      if (!isDescribed(path, method)) missing.push(`${file}: ${method} ${path}`);
    }
    for (const [, path] of called) {
      if (!isDescribed(path)) missing.push(`${file}: ${path}`);
    }
  }
  assert.deepEqual(missing, []);
});
