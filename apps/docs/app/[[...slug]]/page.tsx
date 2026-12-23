import { OpenAPIPage } from "@/components/api-page";
import type { OpenAPIPageProps } from "fumadocs-openapi/ui";
import {
  docsSiteUrl,
  docsSocialEntries,
  docsSocialImageUrlForRoute,
} from "@openpost/social-images";
import {
  postmovoDocsSearchDescription,
  postmovoDocsSearchTitle,
} from "@openpost/social-images/postmovo-docs";
import { changedDay } from "@/lib/changed-days";
import { source } from "@/lib/source";
import { documentationStructuredData } from "@/lib/structured-data";
import { openapi } from "@/lib/openapi";
import { operationDocument } from "@/lib/api-document";
import { DocsBody, DocsDescription, DocsPage, DocsTitle } from "fumadocs-ui/layouts/notebook/page";
import { TOC, TOCProvider } from "fumadocs-ui/layouts/notebook/page/slots/toc";
import { ContentsPopover } from "@/components/contents-popover";
import {
  DocumentationMarkdownCopyButton as MarkdownCopyButton,
  DocumentationPre,
  DocumentationHeading,
} from "@/components/documentation-copy";
import { PageOptions } from "@/components/page-options";
import { PageFeedback } from "@/components/page-feedback";
import { HomeHero } from "@/components/home-hero";
import { SiteLinks } from "@/components/section-nav";
import { docsComponents } from "@/components/mdx";
import { postmovoPageGroup } from "@/lib/postmovo-sidebar";
import { documentationHelp } from "@/lib/sections";
import defaultMdxComponents from "fumadocs-ui/mdx";
import { notFound } from "next/navigation";
import type { Metadata } from "next";

type Props = { params: Promise<{ slug?: string[] }> };

/** The words search engines and link previews get for a page. */
function searchTexts(page: NonNullable<ReturnType<typeof source.getPage>>) {
  const description =
    docsSocialEntries.find((entry) => entry.route === page.url)?.description ??
    page.data.description;
  return {
    title: postmovoDocsSearchTitle(page.url, page.data.title),
    description: postmovoDocsSearchDescription(page.url, description),
  };
}

export default async function Page({ params }: Props) {
  const { slug } = await params;
  const page = source.getPage(slug);
  if (!page) notFound();
  const MDX = page.data.body;

  const isHome = page.url === "/";
  const help = documentationHelp(page.url);
  const group = isHome ? undefined : postmovoPageGroup(source.getPageTree(), page.url);
  const markdownUrl = `/${page.path.replace(/\.mdx?$/, ".md")}`;
  const structuredData = documentationStructuredData({
    route: page.url,
    ...searchTexts(page),
    changed: changedDay(page.path),
  });
  const closing = (
    <>
      <PageFeedback
        key={page.url}
        title={page.data.title}
        pageUrl={page.url}
        sourcePath={page.data._openapi ? undefined : page.path}
        help={help}
      />
      <SiteLinks />
    </>
  );

  return (
    <DocsPage
      toc={page.data.toc}
      // Only the hub and the operation pages use the full width; every other page reads in one column.
      full={isHome || Boolean(page.data._openapi)}
      // The next page comes first, then the rating and the website's links.
      footer={{ enabled: !isHome, children: closing }}
      breadcrumb={{ enabled: false }}
      tableOfContentPopover={{ enabled: !isHome }}
      slots={{ toc: { provider: TOCProvider, main: TOC, popover: ContentsPopover } }}
      tabIndex={-1}
    >
      <script
        type="application/ld+json"
        // A closing tag inside a text would end the element, so `<` is written as its escape.
        dangerouslySetInnerHTML={{
          __html: JSON.stringify(structuredData).replaceAll("<", "\\u003c"),
        }}
      />
      {isHome ? (
        <HomeHero title={page.data.title} description={page.data.description} />
      ) : (
        <header className="docs-page-heading">
          {group ? <div className="docs-page-group">{group}</div> : null}
          <DocsTitle>{page.data.title}</DocsTitle>
          <DocsDescription>{page.data.description}</DocsDescription>
          {!page.data._openapi && (
            <div className="page-actions">
              <MarkdownCopyButton markdownUrl={markdownUrl}>Copy page</MarkdownCopyButton>
              <PageOptions aria-label="Open page options" markdownUrl={markdownUrl}>
                Ask AI
              </PageOptions>
            </div>
          )}
        </header>
      )}
      <DocsBody>
        <MDX
          components={{
            ...defaultMdxComponents,
            ...docsComponents,
            pre: DocumentationPre,
            h1: (props) => <DocumentationHeading {...props} as="h1" />,
            h2: (props) => <DocumentationHeading {...props} as="h2" />,
            h3: (props) => <DocumentationHeading {...props} as="h3" />,
            h4: (props) => <DocumentationHeading {...props} as="h4" />,
            h5: (props) => <DocumentationHeading {...props} as="h5" />,
            h6: (props) => <DocumentationHeading {...props} as="h6" />,
            OpenAPIPage: async (props: OpenAPIPageProps) => {
              const schema = await openapi.getSchema("openpost");
              return (
                <OpenAPIPage
                  {...props}
                  preloaded={{
                    docs: {
                      openpost: operationDocument(schema.bundled, props.operations ?? []),
                    },
                  }}
                />
              );
            },
          }}
        />
      </DocsBody>
      {isHome ? closing : null}
    </DocsPage>
  );
}
export function generateStaticParams() {
  return source.generateParams();
}
export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const page = source.getPage((await params).slug);
  if (!page) notFound();
  const { title, description } = searchTexts(page);
  const canonical = page.url === "/" ? `${docsSiteUrl}/` : `${docsSiteUrl}${page.url}`;
  const image = docsSocialImageUrlForRoute(page.url);
  return {
    title,
    description,
    alternates: {
      canonical,
      types: {
        "text/plain": [
          { url: "/llms.txt", title: "PostMovo documentation index" },
          { url: "/llms-full.txt", title: "PostMovo documentation" },
        ],
        ...(!page.data._openapi
          ? {
              "text/markdown": [
                { url: `/${page.path.replace(/\.mdx?$/, ".md")}`, title: page.data.title },
                { url: "/sitemap.md", title: "Documentation Markdown sitemap" },
              ],
            }
          : {}),
      },
    },
    openGraph: {
      title,
      description,
      url: canonical,
      siteName: "PostMovo Docs",
      type: "website",
      images: [{ url: image, width: 1200, height: 630, type: "image/png", alt: title }],
    },
    twitter: {
      card: "summary_large_image",
      title,
      description,
      images: [{ url: image, width: 1200, height: 630, alt: title }],
    },
  };
}
