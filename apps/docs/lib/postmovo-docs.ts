// PostMovo's reading of upstream's MDX, applied while the docs build. The rules themselves
// (the name, the pages left out) live in `@openpost/social-images/postmovo-docs`, shared with
// the page catalogue and the Markdown copies for agents.
import {
  isHiddenDocsHref,
  isHiddenDocsPage,
  postmovoDocsMarkdown,
  postmovoDocsText,
} from "@openpost/social-images/postmovo-docs";

type Attribute = { type: string; name?: string; value?: unknown };
type Node = {
  type: string;
  value?: unknown;
  url?: string;
  alt?: string | null;
  title?: string | null;
  attributes?: Attribute[];
  children?: Node[];
};

// JSX attributes that hold prose. Every other attribute is an address or an identifier.
const proseAttributes = new Set(["title", "description", "caption", "alt", "action", "label"]);
const contentRoot = "content/docs/";

function pageOf(file: { path?: string }) {
  const path = String(file.path ?? "").replaceAll("\\", "/");
  const index = path.lastIndexOf(contentRoot);
  return index < 0 ? "" : path.slice(index + contentRoot.length);
}

function isElement(node: Node) {
  return node.type === "mdxJsxFlowElement" || node.type === "mdxJsxTextElement";
}

function isCode(node: Node) {
  return (
    node.type === "code" ||
    node.type === "inlineCode" ||
    node.type === "yaml" ||
    node.type === "mdxjsEsm" ||
    node.type === "mdxFlowExpression" ||
    node.type === "mdxTextExpression"
  );
}

function hasContent(node: Node) {
  return (node.children ?? []).some(
    (child) => child.type !== "text" || String(child.value ?? "").trim() !== "",
  );
}

function elementHref(node: Node) {
  return node.attributes?.find(
    (attribute) => attribute.type === "mdxJsxAttribute" && attribute.name === "href",
  )?.value;
}

/** A list item whose whole content is one link to a page that is left out. */
function isHiddenListItem(node: Node) {
  if (node.type !== "listItem") return false;
  const [paragraph, ...rest] = (node.children ?? []).filter(
    (child) => child.type !== "text" || String(child.value ?? "").trim() !== "",
  );
  if (rest.length > 0 || paragraph?.type !== "paragraph") return false;
  const [link, ...others] = (paragraph.children ?? []).filter(
    (child) => child.type !== "text" || String(child.value ?? "").trim() !== "",
  );
  return others.length === 0 && link?.type === "link" && isHiddenDocsHref(link.url);
}

function links(node: Node): Node[] {
  return (node.children ?? []).flatMap((child) =>
    child.type === "link" ? [child] : isCode(child) ? [] : links(child),
  );
}

/** A table row whose links all lead to pages that are left out. */
function isHiddenTableRow(node: Node) {
  if (node.type !== "tableRow") return false;
  const targets = links(node);
  return targets.length > 0 && targets.every((link) => isHiddenDocsHref(link.url));
}

/** `pages` of a `meta.json` without hidden pages, and without a separator left over nothing. */
function publishedPages(pages: unknown[], folder: string) {
  const kept = pages.filter((item) => {
    if (typeof item !== "string") return true;
    if (isHiddenDocsHref(item.match(/\]\(([^)]+)\)$/u)?.[1])) return false;
    if (/^[\w-]+$/u.test(item)) return !isHiddenDocsHref(`${folder}/${item}`);
    return true;
  });
  const isSeparator = (item: unknown) => typeof item === "string" && /^---.*---$/u.test(item);
  return kept.filter(
    (item, index) =>
      !isSeparator(item) || (index + 1 < kept.length && !isSeparator(kept[index + 1])),
  );
}

function rewrite(parent: Node, page: string) {
  if (!parent.children) return;
  const children: Node[] = [];
  for (const child of parent.children) {
    if (isCode(child)) {
      children.push(child);
      continue;
    }
    if (isElement(child)) {
      // A card or tile that only leads to a page that is left out.
      if (isHiddenDocsHref(elementHref(child))) continue;
      for (const attribute of child.attributes ?? []) {
        if (
          attribute.type === "mdxJsxAttribute" &&
          typeof attribute.value === "string" &&
          proseAttributes.has(attribute.name ?? "")
        ) {
          attribute.value = postmovoDocsText(attribute.value, page);
        }
      }
    }
    if (isHiddenListItem(child) || isHiddenTableRow(child)) continue;
    if (child.type === "text" && typeof child.value === "string") {
      child.value = postmovoDocsText(child.value, page);
    }
    if (child.type === "image") {
      child.alt = postmovoDocsText(child.alt, page);
      child.title = postmovoDocsText(child.title, page);
    }
    const hadContent = hasContent(child);
    rewrite(child, page);
    // A link to a page that is left out keeps its words and loses its target.
    if (child.type === "link" && isHiddenDocsHref(child.url)) {
      children.push(...(child.children ?? []));
      continue;
    }
    // A list or a group of cards with nothing left in it goes too.
    if (hadContent && !hasContent(child) && (child.type === "list" || isElement(child))) continue;
    children.push(child);
  }
  parent.children = children;
}

/**
 * Remark plugin: PostMovo's name in prose and prose attributes, and no links to pages that are
 * left out (a list item, card or table row that only leads to one is dropped). It runs after heading ids are assigned, so anchors keep upstream's ids and links
 * from the app, redirects and other pages still land. Code is never touched.
 */
export function remarkPostmovoDocs() {
  return (tree: Node, file: { path?: string }) => {
    const page = pageOf(file);
    if (page && isHiddenDocsPage(page)) return;
    rewrite(tree, page);
  };
}

type SourceFile = { type: string; path: string; data: unknown };
type SearchText = {
  headings?: { content: string }[];
  contents?: { content: string }[];
};

/** The content source without the pages that are left out, titled in PostMovo's name. */
export function postmovoDocsSource<Source extends { files: SourceFile[] }>(source: Source): Source {
  const files = source.files.filter((file) => !isHiddenDocsPage(file.path));
  for (const file of files) {
    const data = file.data as { title?: string; description?: string; pages?: unknown };
    if (typeof data.title === "string") data.title = postmovoDocsText(data.title, file.path);
    if (typeof data.description === "string") {
      data.description = postmovoDocsText(data.description, file.path);
    }
    // Fumadocs slices the search text from the authored source, which the remark plugin does not
    // change, so the index is rewritten here.
    const search = (file.data as { structuredData?: SearchText }).structuredData;
    if (file.type === "page" && search && Array.isArray(search.contents)) {
      const rewritten = <Item extends { content: string }>(item: Item): Item => ({
        ...item,
        content: postmovoDocsMarkdown(item.content, file.path),
      });
      (file.data as { structuredData?: SearchText }).structuredData = {
        ...search,
        headings: search.headings?.map(rewritten),
        contents: search.contents.map(rewritten),
      };
    }
    if (file.type === "meta" && Array.isArray(data.pages)) {
      const folder = `/${file.path.replace(/\/?meta\.json$/u, "")}`.replace(/\/$/u, "");
      data.pages = publishedPages(data.pages, folder).map((item) =>
        typeof item === "string"
          ? item.replace(
              /\[([^\]]*)\]\((?=[^)]*\)$)/u,
              (_, label) => `[${postmovoDocsText(label, file.path)}](`,
            )
          : item,
      );
    }
  }
  return { ...source, files };
}
