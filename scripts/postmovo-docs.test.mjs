import assert from "node:assert/strict";
import test from "node:test";

import {
  isHiddenDocsHref,
  isHiddenDocsPage,
  postmovoDocsMarkdown,
  postmovoDocsText,
} from "../packages/social-images/src/postmovo-docs.js";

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

test("the labels n8n shows stay as its package wrote them", () => {
  assert.equal(
    postmovoDocsText("Add an OpenPost node, then post to OpenPost."),
    "Add an OpenPost node, then post to PostMovo.",
  );
  assert.equal(
    postmovoDocsText("an **OpenPost API** credential", "automate/n8n/index.mdx"),
    "an **OpenPost API** credential",
  );
  assert.equal(
    postmovoDocsText("Call the OpenPost API.", "automate/api/index.mdx"),
    "Call the PostMovo API.",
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
