import assert from "node:assert/strict";
import { mkdtemp, readFile, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import {
  generateAgentSurface,
  renderOriginVaryHeaders,
} from "../../scripts/generate-agent-surfaces.mjs";

async function fixtureDirectory() {
  return mkdtemp(path.join(os.tmpdir(), "openpost-agent-surface-"));
}

function headerRuleHas(contents, pathname, header) {
  const lines = contents.split("\n");
  for (let ruleIndex = 0; ruleIndex < lines.length; ruleIndex += 1) {
    const [prefix, suffix, ...rest] = lines[ruleIndex].split("*");
    if (rest.length > 0) continue;
    const matches =
      suffix === undefined
        ? lines[ruleIndex] === pathname
        : pathname.startsWith(prefix) &&
          pathname.endsWith(suffix) &&
          pathname.length >= prefix.length + suffix.length;
    if (!matches) continue;
    for (let index = ruleIndex + 1; index < lines.length && /^\s/u.test(lines[index]); index += 1) {
      if (lines[index].trim() === header) return true;
    }
  }
  return false;
}

test("origin Vary headers cover only canonical HTML and explicit Markdown within Pages limits", () => {
  const base = [
    "/",
    '  Link: </.well-known/api-catalog>; rel="api-catalog"',
    "  Vary: Accept",
    "/*.md",
    "  Content-Type: text/markdown; charset=utf-8",
    "  X-Robots-Tag: noindex",
    "  Vary: Accept",
    "/llms.txt",
    "  Content-Type: text/plain; charset=utf-8",
    "",
  ].join("\n");
  const pages = [
    { canonical: "https://postmovo.com/" },
    { canonical: "https://postmovo.com/features" },
  ];
  const rendered = renderOriginVaryHeaders(base, pages);

  assert.ok(headerRuleHas(rendered, "/index.md", "Content-Type: text/markdown; charset=utf-8"));
  assert.ok(headerRuleHas(rendered, "/index.md", "Vary: Accept"));
  assert.ok(headerRuleHas(rendered, "/index.md", "X-Robots-Tag: noindex"));
  assert.match(rendered, /(?:^|\n)\/\n  Link: [^\n]+\n  Vary: Accept\n/u);
  assert.match(rendered, /<\/\.well-known\/api-catalog>; rel="api-catalog"/u);
  assert.equal((rendered.match(/^\/$/gmu) ?? []).length, 1);
  assert.match(rendered, /\n\/features\n  Vary: Accept\n/u);
  assert.doesNotMatch(rendered, /\/assets|\/unknown/u);
  assert.equal(renderOriginVaryHeaders(rendered, pages), rendered);

  assert.throws(
    () =>
      renderOriginVaryHeaders(
        base,
        Array.from({ length: 99 }, (_, index) => ({
          canonical: `https://postmovo.com/page-${index}`,
        })),
      ),
    /uses 102 rules; Free limit is 100/u,
  );
});

test("origin Vary headers compact dense route namespaces before the Pages limit", () => {
  const base = [
    "/",
    "  Vary: Accept",
    "/*.md",
    "  Content-Type: text/markdown; charset=utf-8",
    "  Vary: Accept",
    "/llms.txt",
    "  Content-Type: text/plain; charset=utf-8",
    "",
  ].join("\n");
  const pages = [
    { canonical: "https://postmovo.com/docs/" },
    ...Array.from({ length: 100 }, (_, index) => ({
      canonical: `https://postmovo.com/docs/usage/page-${index}`,
    })),
  ];

  const rendered = renderOriginVaryHeaders(base, pages);

  assert.match(rendered, /(?:^|\n)\/docs\/\*\n  Vary: Accept\n/u);
  assert.doesNotMatch(rendered, /\/docs\/usage\/page-0\n/u);
  for (const page of pages) {
    assert.equal(headerRuleHas(rendered, new URL(page.canonical).pathname, "Vary: Accept"), true);
  }
  assert.equal(headerRuleHas(rendered, "/assets/app.js", "Vary: Accept"), false);
});

const marketingHTML = `<!doctype html>
<html><head>
<title>PostMovo - Social publishing</title>
<meta name="description" content="Create, adapt, and publish from one workspace.">
<link rel="canonical" href="https://postmovo.com">
<link rel="alternate" type="text/markdown" href="https://postmovo.com/index.md">
<link rel="alternate" type="text/plain" href="https://postmovo.com/llms.txt">
</head><body><nav>Navigation noise</nav><main>
<h1>Publish everywhere</h1><p>Prepare one idea for every destination.</p>
<a href="/features">See the features</a><script>privateState = true</script>
</main></body></html>`;

test("marketing production projection emits deterministic homepage Markdown and discovery", async () => {
  const directory = await fixtureDirectory();
  const htmlPath = path.join(directory, "index.html");
  await writeFile(
    htmlPath,
    marketingHTML.replace(
      "</main>",
      '<a href="/"><h2>Read this page</h2><p>A linked card keeps its heading and description.</p><span>Open guide</span></a></main>',
    ),
  );

  const projection = {
    surface: "marketing",
    outputDirectory: directory,
    corpus: { title: "PostMovo product", surface: "marketing" },
    pages: [
      {
        sourcePath: htmlPath,
        outputPath: "index.md",
        route: {
          title: "PostMovo - Social publishing",
          description: "Create, adapt, and publish from one workspace.",
          canonical: "https://postmovo.com",
          agentDiscovery: { membership: "primary" },
        },
      },
    ],
    knownCanonicalURLs: ["https://postmovo.com/", "https://postmovo.com/features"],
    discovery: {
      title: "PostMovo",
      description: "Create, adapt, and publish from one workspace.",
      whenToUse: ["Use PostMovo for destination-specific publishing."],
      whenNotToUse: ["Do not use PostMovo as a social network."],
      links: [
        {
          title: "PostMovo overview",
          description: "See the product workflow.",
          url: "https://postmovo.com/index.md",
        },
      ],
    },
  };

  await generateAgentSurface(projection);
  const firstMarkdown = await readFile(path.join(directory, "index.md"), "utf8");
  const firstDiscovery = await readFile(path.join(directory, "llms.txt"), "utf8");
  const corpus = await readFile(path.join(directory, "llms-full.txt"), "utf8");
  assert.match(corpus, /Prepare one idea for every destination\./u);
  assert.match(firstMarkdown, /^## \[Read this page\]\(https:\/\/postmovo\.com\/\)$/mu);
  assert.match(corpus, /\[Read this page\]\(https:\/\/postmovo\.com\/index\.md\)/u);
  assert.match(corpus, /A linked card keeps its heading and description\./u);
  assert.doesNotMatch(corpus, /Navigation noise|privateState/u);
  const sitemap = await readFile(path.join(directory, "sitemap.md"), "utf8");
  assert.match(sitemap, /\[PostMovo - Social publishing\]\(https:\/\/postmovo\.com\/index\.md\)/u);
  assert.match(sitemap, /Canonical: https:\/\/postmovo\.com/u);
  await generateAgentSurface(projection);

  assert.equal(await readFile(path.join(directory, "index.md"), "utf8"), firstMarkdown);
  assert.equal(await readFile(path.join(directory, "llms.txt"), "utf8"), firstDiscovery);
  assert.match(firstMarkdown, /^<!-- Generated from the canonical PostMovo public page/m);
  assert.match(firstMarkdown, /^Title: PostMovo - Social publishing$/m);
  assert.match(firstMarkdown, /^Description: Create, adapt, and publish from one workspace\.$/m);
  assert.match(firstMarkdown, /^Canonical: https:\/\/postmovo\.com\/$/m);
  assert.match(firstMarkdown, /^Source: \[https:\/\/postmovo\.com\/\]/m);
  assert.equal((firstMarkdown.match(/^# /gm) ?? []).length, 1);
  assert.match(firstMarkdown, /^# Publish everywhere$/m);
  assert.match(firstMarkdown, /\[See the features\]\(https:\/\/postmovo\.com\/features\)/);
  assert.doesNotMatch(firstMarkdown, /Navigation noise|privateState/);
  assert.match(firstDiscovery, /^# PostMovo$/m);
  assert.match(firstDiscovery, /^## When to use PostMovo$/m);
  assert.match(firstDiscovery, /Use PostMovo for destination-specific publishing\./u);
  assert.match(firstDiscovery, /^## When PostMovo is not a fit$/m);
  assert.match(firstDiscovery, /Do not use PostMovo as a social network\./u);
  assert.match(firstDiscovery, /\[PostMovo overview\]\(https:\/\/postmovo\.com\/index\.md\)/);
});

test("marketing projection enforces the individual representation size ceiling", async () => {
  const directory = await fixtureDirectory();
  const htmlPath = path.join(directory, "index.html");
  await writeFile(
    htmlPath,
    marketingHTML.replace("Prepare one idea for every destination.", "A".repeat(256 * 1024)),
  );

  await assert.rejects(
    generateAgentSurface({
      surface: "marketing",
      outputDirectory: directory,
      pages: [{ sourcePath: htmlPath, outputPath: "index.md" }],
      discovery: { title: "PostMovo", description: "Overview.", links: [] },
    }),
    /https:\/\/postmovo\.com\/: representation exceeds 256 KiB/u,
  );
});

test("documentation size exceptions require reviewed canonical metadata", async () => {
  const directory = await fixtureDirectory();
  const sourcePath = path.join(directory, "large.md.source");
  await writeFile(sourcePath, `# Large guide\n\n${"A".repeat(256 * 1024)}\n`);
  const page = {
    sourcePath,
    outputPath: "large.md",
    canonical: "https://postmovo.com/docs/self-hosting/large-guide",
    title: "Large guide",
    description: "A deliberately large reviewed guide.",
  };
  const projection = {
    surface: "documentation",
    outputDirectory: directory,
    pages: [page],
    discovery: {
      title: "Documentation",
      description: "PostMovo documentation.",
      links: [],
    },
  };

  await assert.rejects(
    generateAgentSurface(projection),
    /large-guide: representation exceeds 256 KiB without a reviewed exception/u,
  );
  await assert.rejects(
    generateAgentSurface({
      ...projection,
      pages: [
        {
          ...page,
          catalog: {
            agentRepresentation: {
              membership: "ordinary",
              sizeException: { reviewed: false },
            },
          },
        },
      ],
    }),
    /large-guide: representation exceeds 256 KiB without a reviewed exception/u,
  );
  await generateAgentSurface({
    ...projection,
    pages: [
      {
        ...page,
        catalog: {
          agentRepresentation: {
            membership: "ordinary",
            sizeException: {
              reviewed: true,
              reason: "The guide is one maintained semantic unit.",
            },
          },
        },
      },
    ],
  });
  assert.ok(Buffer.byteLength(await readFile(path.join(directory, "large.md"))) > 256 * 1024);
});

test("marketing projection rejects rendered metadata that drifts from its canonical route", async () => {
  const directory = await fixtureDirectory();
  const htmlPath = path.join(directory, "index.html");
  await writeFile(htmlPath, marketingHTML);

  await assert.rejects(
    generateAgentSurface({
      surface: "marketing",
      outputDirectory: directory,
      pages: [
        {
          sourcePath: htmlPath,
          outputPath: "index.md",
          route: {
            path: "/",
            title: "Canonical PostMovo title",
            description: "Canonical PostMovo description.",
            canonical: "https://postmovo.com/",
          },
        },
      ],
      discovery: { title: "PostMovo", description: "Overview.", links: [] },
    }),
    /https:\/\/postmovo\.com\/: rendered title does not match canonical route metadata/u,
  );
});

test("marketing projection preserves tables and informative images with absolute URLs", async () => {
  const directory = await fixtureDirectory();
  const htmlPath = path.join(directory, "index.html");
  await writeFile(
    htmlPath,
    marketingHTML.replace(
      "<script>privateState = true</script>",
      `<table><thead><tr><th>Plan</th><th>Price</th></tr></thead>
<tbody><tr><td>Starter</td><td>$15</td></tr></tbody></table>
<ul>
  <li>One workspace</li>
  <li>Three accounts</li>
</ul>
<picture>
  <source srcset="/proof-dark.png" media="(prefers-color-scheme: dark)">
  <img src="/proof.png" alt="PostMovo publishing result">
</picture>
<img src="/decoration.svg" alt="">
<script>privateState = true</script>`,
    ),
  );

  await generateAgentSurface({
    surface: "marketing",
    outputDirectory: directory,
    pages: [{ sourcePath: htmlPath, outputPath: "index.md" }],
    discovery: { title: "PostMovo", description: "Overview.", links: [] },
  });
  const markdown = await readFile(path.join(directory, "index.md"), "utf8");
  assert.match(markdown, /\| Plan \| Price \|\n\| --- \| --- \|\n\| Starter \| \$15 \|/u);
  assert.match(markdown, /- One workspace\n- Three accounts/u);
  assert.match(markdown, /!\[PostMovo publishing result\]\(https:\/\/postmovo\.com\/proof\.png\)/u);
  assert.doesNotMatch(markdown, /decoration\.svg/u);
});

test("documentation projection keeps one canonical heading for an ordinary source page", async () => {
  const directory = await fixtureDirectory();
  const sourcePath = path.join(directory, "accounts.md");
  await writeFile(
    sourcePath,
    "# Accounts\n\nConnect each destination account to the current workspace. [Open settings](https://app.postmovo.com/settings).\n\n```md\n# Keep this shell comment.\n[Literal example](/kept-relative)\n```\n",
  );
  await generateAgentSurface({
    surface: "documentation",
    outputDirectory: directory,
    pages: [
      {
        sourcePath,
        outputPath: "accounts.md",
        canonical: "https://postmovo.com/docs/usage/accounts",
        title: "Accounts",
        description: "Connect social accounts to PostMovo.",
      },
    ],
    discovery: {
      title: "PostMovo Documentation",
      description: "PostMovo product and operating documentation.",
      links: [],
    },
  });
  const markdown = await readFile(path.join(directory, "accounts.md"), "utf8");
  assert.equal((markdown.match(/^# Accounts$/gmu) ?? []).length, 1);
  assert.match(markdown, /^# Accounts$/mu);
  assert.match(markdown, /^# Keep this shell comment\.$/mu);
  assert.match(markdown, /\[Literal example\]\(\/kept-relative\)/u);
  assert.match(markdown, /Open settings/u);
  assert.doesNotMatch(markdown, /app\.postmovo\.com/u);
});

test("documentation projection normalizes raw HTML constructs", async () => {
  const directory = await fixtureDirectory();
  const sourcePath = path.join(directory, "providers.md.source");
  await writeFile(
    sourcePath,
    `# Providers

<section><p>Keep the <strong>provider outcome</strong> visible.</p><ul><li>Ready</li><li>Blocked</li></ul></section>

OPENPOST_INLINE_CODE_0_ remains ordinary maintained prose.
`,
  );
  const projection = {
    surface: "documentation",
    outputDirectory: directory,
    pages: [
      {
        sourcePath,
        outputPath: "providers.md",
        canonical: "https://postmovo.com/docs/providers/",
        title: "Providers",
        description: "Review provider requirements and outcomes.",
      },
    ],
    discovery: {
      title: "Documentation",
      description: "Provider documentation.",
      links: [],
    },
  };

  await generateAgentSurface(projection);
  const markdown = await readFile(path.join(directory, "providers.md"), "utf8");
  assert.match(markdown, /OPENPOST_INLINE_CODE_0_ remains ordinary maintained prose\./u);
  assert.match(markdown, /Keep the \*\*provider outcome\*\* visible\./u);
  assert.match(markdown, /- Ready\n- Blocked/u);
  assert.doesNotMatch(markdown, /:::|<section|<strong|<ul|<li/u);

  await writeFile(
    sourcePath,
    "# Providers\n\n<ProviderStatus>Approval is required.</ProviderStatus>\n",
  );
  await assert.rejects(
    generateAgentSurface(projection),
    /providers\.md\.source: unsupported meaning-bearing <providerstatus>/u,
  );

  await writeFile(sourcePath, "# Providers\n\n::: tabs\nProvider A\n:::\n");
  await assert.rejects(
    generateAgentSurface(projection),
    /providers\.md\.source: unsupported legacy documentation directive/u,
  );
});

test("documentation screenshots retain instructions and attribution in Markdown downloads", async () => {
  const directory = await fixtureDirectory();
  const sourcePath = path.join(directory, "integration.mdx");
  await writeFile(
    sourcePath,
    `# Connect a network

import { SetupScreenshot } from "@/components/setup-screenshot";

<SetupScreenshot
  src="/integrations/callback.png"
  darkSrc="/integrations/callback-dark.png"
  alt="Callback URL field"
  width={960}
  height={540}
  caption="Enter your PostMovo callback URL."
  sourceUrl="https://docs.postiz.com/providers/threads"
  edited
/>
`,
  );
  await generateAgentSurface({
    surface: "documentation",
    outputDirectory: directory,
    pages: [
      {
        sourcePath,
        outputPath: "integration.md",
        canonical: "https://postmovo.com/docs/integration",
        title: "Connect a network",
        description: "Configure your provider app.",
      },
    ],
    discovery: { title: "Documentation", description: "Setup guides.", links: [] },
  });
  const markdown = await readFile(path.join(directory, "integration.md"), "utf8");
  assert.match(
    markdown,
    /!\[Callback URL field\]\(https:\/\/postmovo\.com\/docs\/integrations\/callback\.png\)/u,
  );
  assert.match(markdown, /Enter your PostMovo callback URL\./u);
  assert.match(
    markdown,
    /\[Screenshot from Postiz's guide\]\(https:\/\/docs\.postiz\.com\/providers\/threads\)/u,
  );
  assert.match(markdown, /Example values edited with AI\. Portal layouts may change\./u);
  assert.doesNotMatch(markdown, /SetupScreenshot|import \{|callback-dark/u);
});

test("documentation components keep their meaning in Markdown downloads", async () => {
  const directory = await fixtureDirectory();
  const sourcePath = path.join(directory, "task.mdx");
  await writeFile(
    sourcePath,
    `# Schedule a post

<BeforeYouStart>
- A connected account
</BeforeYouStart>

<Steps>
<Step title="Write the post">
Press <Kbd>⌘ Enter</Kbd> to save.
</Step>
<Step title="Pick a time">

\`\`\`sh
openpost schedule
\`\`\`

</Step>
</Steps>

<Callout type="warning">
  Deleting a post cannot be undone. Check [Find and
  manage posts](/guides/posts) first.
</Callout>

<AgentPrompt title="Set it up with your agent">

\`\`\`text
Read https://postmovo.com/docs/guides/scheduling.md, then schedule my draft.
\`\`\`

</AgentPrompt>

<Screenshot src="/docs/assets/screenshots/calendar-light.webp" darkSrc="/docs/assets/screenshots/calendar-dark.webp" alt="Calendar with a scheduled post" caption="Scheduled posts show in Calendar." />

<WhatsNext>
  <Card href="/guides/posts" title="Find and manage posts" description="Check delivery." />
</WhatsNext>
`,
  );
  await generateAgentSurface({
    surface: "documentation",
    outputDirectory: directory,
    pages: [
      {
        sourcePath,
        outputPath: "task.md",
        canonical: "https://postmovo.com/docs/guides/scheduling",
        title: "Schedule a post",
        description: "Pick a time.",
      },
    ],
    discovery: { title: "Documentation", description: "Guides.", links: [] },
  });
  const markdown = await readFile(path.join(directory, "task.md"), "utf8");
  assert.match(markdown, /\*\*Before you start:\*\*\s+- A connected account/u);
  assert.match(markdown, /\*\*Step 1: Write the post\*\*\s+Press `⌘ Enter` to save\./u);
  assert.match(markdown, /\*\*Step 2: Pick a time\*\*\s+```sh\nopenpost schedule\n```/u);
  assert.match(markdown, /\*\*Warning:\*\*\s+Deleting a post cannot be undone\./u);
  assert.match(
    markdown,
    /\*\*Set it up with your agent:\*\*\s+```text\nRead https:\/\/postmovo\.com\/docs\/guides\/scheduling\.md, then schedule my draft\.\n```/u,
  );
  assert.match(
    markdown,
    /\[Find and manage posts\]\(https:\/\/postmovo\.com\/docs\/guides\/posts\) first\./u,
  );
  assert.match(
    markdown,
    /!\[Calendar with a scheduled post\]\(https:\/\/postmovo\.com\/docs\/assets\/screenshots\/calendar-light\.webp\)\s+Scheduled posts show in Calendar\./u,
  );
  assert.match(
    markdown,
    /## What's next\s+- \[Find and manage posts\]\(https:\/\/postmovo\.com\/docs\/guides\/posts\): Check delivery\./u,
  );
  assert.doesNotMatch(markdown, /<\/?[A-Z]/u);
});

test("documentation full corpus groups selected pages with provenance and no repeated wrappers", async () => {
  const directory = await fixtureDirectory();
  const includedSource = path.join(directory, "accounts.md.source");
  const excludedSource = path.join(directory, "notices.md.source");
  await writeFile(
    includedSource,
    "# Accounts\n\nConnect a destination. See [Review](https://postmovo.com/docs/usage/accounts#review) or [watch a video](https://youtu.be/example).\n\n![Dashboard](https://postmovo.com/docs/assets/screenshots/main-dark.png)\n\n## Review\n\nCheck access.\n",
  );
  await writeFile(excludedSource, "# Notices\n\nLegal notice body must stay separate.\n");
  const page = (overrides) => ({
    outputPath: path.basename(overrides.page),
    canonical: `https://postmovo.com/docs/${overrides.page.replace(/\.md$/u, "")}`,
    title: overrides.title,
    description: `${overrides.title} documentation.`,
    ...overrides,
  });

  await generateAgentSurface({
    surface: "documentation",
    outputDirectory: directory,
    pages: [
      page({
        page: "usage/accounts.md",
        sourcePath: includedSource,
        title: "Accounts",
        catalog: {
          agentCorpus: { membership: "included", section: "user-guide" },
        },
      }),
      page({
        page: "development/notices.md",
        sourcePath: excludedSource,
        title: "Notices",
        catalog: {
          agentCorpus: {
            membership: "excluded",
            reason: "Legal text stays separate.",
          },
        },
      }),
    ],
    corpus: { title: "PostMovo Documentation Full Corpus" },
    discovery: {
      title: "Documentation",
      description: "PostMovo documentation.",
      links: [],
    },
  });

  const corpus = await readFile(path.join(directory, "llms-full.txt"), "utf8");
  assert.match(corpus, /^# PostMovo Documentation Full Corpus$/m);
  assert.match(corpus, /PostMovo convenience artifact/u);
  assert.match(corpus, /not part of the llms\.txt v2 proposal/u);
  assert.match(corpus, /^## User guide$/m);
  assert.match(corpus, /^### Accounts$/m);
  assert.match(
    corpus,
    /^Source: \[https:\/\/postmovo\.com\/docs\/accounts\.md\]\(https:\/\/postmovo\.com\/docs\/accounts\.md\)$/m,
  );
  assert.match(
    corpus,
    /See \[Review\]\(https:\/\/postmovo\.com\/docs\/accounts\.md#review\) or watch a video\./u,
  );
  assert.match(
    corpus,
    /!\[Dashboard\]\(https:\/\/postmovo\.com\/docs\/assets\/screenshots\/main-dark\.png\)/u,
  );
  assert.doesNotMatch(corpus, /youtu\.be/u);
  assert.match(corpus, /^#### Review$/m);
  assert.doesNotMatch(
    corpus,
    /Notices|Legal notice body|Generated from|^Title:|^Description:|^Canonical:/m,
  );
});

test("documentation full corpus warns above 1 MiB and fails above 2 MiB", async () => {
  const directory = await fixtureDirectory();
  const pages = [];
  for (let index = 0; index < 10; index += 1) {
    const sourcePath = path.join(directory, `large-${index}.md.source`);
    await writeFile(sourcePath, `# Large ${index}\n\n${String(index).repeat(225 * 1024)}\n`);
    pages.push({
      sourcePath,
      outputPath: `large-${index}.md`,
      canonical: `https://postmovo.com/docs/self-hosting/large-${index}`,
      title: `Large ${index}`,
      description: `Large documentation page ${index}.`,
      catalog: {
        agentCorpus: { membership: "included", section: "self-hosting" },
      },
    });
  }
  const warnings = [];
  const projection = {
    surface: "documentation",
    outputDirectory: directory,
    pages: pages.slice(0, 5),
    corpus: { title: "PostMovo Documentation Full Corpus" },
    warn: (message) => warnings.push(message),
    discovery: {
      title: "Documentation",
      description: "PostMovo documentation.",
      links: [],
    },
  };

  await generateAgentSurface(projection);
  assert.equal(warnings.length, 1);
  assert.match(warnings[0], /exceeds 1 MiB/u);
  assert.ok(
    Buffer.byteLength(await readFile(path.join(directory, "llms-full.txt"))) < 2 * 1024 * 1024,
  );

  await assert.rejects(
    generateAgentSurface({ ...projection, pages }),
    /llms-full\.txt reaches or exceeds 2 MiB/u,
  );

  const exactDirectory = await fixtureDirectory();
  const exactSource = path.join(exactDirectory, "exact.md.source");
  await writeFile(exactSource, "# Exact boundary\n\nA\n");
  const exactProjection = {
    surface: "documentation",
    outputDirectory: exactDirectory,
    pages: [
      {
        sourcePath: exactSource,
        outputPath: "exact.md",
        canonical: "https://postmovo.com/docs/self-hosting/exact-boundary",
        title: "Exact boundary",
        description: "Exact corpus boundary fixture.",
        catalog: {
          agentRepresentation: {
            membership: "ordinary",
            sizeException: { reviewed: true, reason: "Boundary fixture." },
          },
          agentCorpus: { membership: "included", section: "self-hosting" },
        },
      },
    ],
    corpus: { title: "PostMovo Documentation Full Corpus" },
    discovery: {
      title: "Documentation",
      description: "PostMovo documentation.",
      links: [],
    },
  };
  await generateAgentSurface(exactProjection);
  const oneByteCorpusSize = Buffer.byteLength(
    await readFile(path.join(exactDirectory, "llms-full.txt")),
  );
  const paddingBytes = 2 * 1024 * 1024 - oneByteCorpusSize;
  await writeFile(exactSource, `# Exact boundary\n\nA${"A".repeat(paddingBytes)}\n`);
  await assert.rejects(
    generateAgentSurface(exactProjection),
    /llms-full\.txt reaches or exceeds 2 MiB/u,
  );
});

test("projection validation rejects unsafe or incomplete production contracts", async () => {
  const directory = await fixtureDirectory();
  const htmlPath = path.join(directory, "index.html");
  await writeFile(htmlPath, marketingHTML);
  const base = {
    surface: "marketing",
    outputDirectory: directory,
    pages: [{ sourcePath: htmlPath, outputPath: "index.md" }],
    knownCanonicalURLs: ["https://postmovo.com/", "https://postmovo.com/features"],
    discovery: {
      title: "PostMovo",
      description: "Public product information.",
      links: [
        {
          title: "PostMovo overview",
          description: "Public product information.",
          url: "https://postmovo.com/index.md",
        },
      ],
    },
  };

  await assert.rejects(
    generateAgentSurface({ ...base, pages: [...base.pages, ...base.pages] }),
    /duplicate output path: index\.md/,
  );
  const docsSource = path.join(directory, "duplicate-source.md");
  await writeFile(docsSource, "# Public guide\n\nOne maintained page.\n");
  await assert.rejects(
    generateAgentSurface({
      surface: "documentation",
      outputDirectory: directory,
      pages: ["first.md", "second.md"].map((outputPath) => ({
        sourcePath: docsSource,
        outputPath,
        canonical: "https://postmovo.com/docs/guide",
        title: "Public guide",
        description: "One maintained page.",
      })),
      discovery: {
        title: "Documentation",
        description: "Public documentation.",
        links: [],
      },
    }),
    /duplicate canonical route: https:\/\/postmovo\.com\/docs\/guide/u,
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      discovery: {
        ...base.discovery,
        links: [
          {
            ...base.discovery.links[0],
            url: "https://postmovo.com/missing.md",
          },
        ],
      },
    }),
    /discovery link has no generated artifact/,
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      discovery: {
        ...base.discovery,
        links: [
          {
            ...base.discovery.links[0],
            url: "https://postmovo.com/docs/does-not-exist.md",
          },
        ],
      },
    }),
    /discovery link has no generated artifact/,
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      pages: [
        {
          sourcePath: path.join(directory, "absent.html"),
          outputPath: "index.md",
        },
      ],
    }),
    /missing canonical source/,
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      discovery: {
        ...base.discovery,
        links: [
          {
            ...base.discovery.links[0],
            url: "https://app.postmovo.com/publications.md",
          },
        ],
      },
    }),
    /private application route/,
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      discovery: {
        ...base.discovery,
        links: [
          {
            ...base.discovery.links[0],
            url: "https://app.postmovo.com/workspaces",
          },
        ],
      },
    }),
    /private application route/,
  );

  await writeFile(
    docsSource,
    "# Public guide\n\nUseful public instructions. data-sveltekit-fetched={workspace: privateState}\n",
  );
  await assert.rejects(
    generateAgentSurface({
      surface: "documentation",
      outputDirectory: directory,
      pages: [
        {
          sourcePath: docsSource,
          outputPath: "guide.md",
          canonical: "https://postmovo.com/docs/guide",
          title: "Public guide",
          description: "Useful public instructions.",
        },
      ],
      discovery: {
        title: "Documentation",
        description: "Public documentation.",
        links: [],
      },
    }),
    /https:\/\/postmovo\.com\/docs\/guide: generated representation contains serialized application state/u,
  );

  await writeFile(
    htmlPath,
    marketingHTML.replace(
      '<a href="/features">See the features</a>',
      '<a href="/missing">Missing page</a>',
    ),
  );
  await assert.rejects(
    generateAgentSurface(base),
    /https:\/\/postmovo\.com\/: broken internal link.*\/missing/u,
  );

  await writeFile(
    htmlPath,
    marketingHTML.replace(
      '<a href="/features">See the features</a>',
      '<a href="https://postmovo.com/docs/does-not-exist">Missing docs page</a>',
    ),
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      knownCanonicalURLs: [...base.knownCanonicalURLs, "https://postmovo.com/docs/usage/"],
    }),
    /https:\/\/postmovo\.com\/: broken internal link.*postmovo\.com\/docs\/does-not-exist/u,
  );

  await writeFile(
    htmlPath,
    marketingHTML.replace(
      '<a href="/features">See the features</a>',
      '<a href="#missing-section">Missing section</a>',
    ),
  );
  await assert.rejects(
    generateAgentSurface(base),
    /https:\/\/postmovo\.com\/: broken internal fragment #missing-section/u,
  );

  const featuresPath = path.join(directory, "features.html");
  await writeFile(featuresPath, '<main><h1 id="present">Features</h1></main>');
  await writeFile(
    htmlPath,
    marketingHTML.replace(
      '<a href="/features">See the features</a>',
      '<a href="/features#missing-section">Missing feature section</a>',
    ),
  );
  await assert.rejects(
    generateAgentSurface({
      ...base,
      fragmentSources: [
        {
          canonical: "https://postmovo.com/features",
          sourcePath: featuresPath,
        },
      ],
    }),
    /https:\/\/postmovo\.com\/: broken internal fragment #missing-section/u,
  );

  await writeFile(
    htmlPath,
    marketingHTML.replace(
      '<a href="/features">See the features</a>',
      "<canvas>Important chart</canvas>",
    ),
  );
  await assert.rejects(
    generateAgentSurface(base),
    /https:\/\/postmovo\.com\/: unsupported meaning-bearing <canvas>/u,
  );
});
