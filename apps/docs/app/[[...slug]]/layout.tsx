import { DocsLayout } from "fumadocs-ui/layouts/notebook";
import { source } from "@/lib/source";
import { BrandMark } from "@/components/brand-mark";
import { PostmovoName } from "@/components/postmovo-name";
import { SidebarBanner, SidebarFooter } from "@/components/section-nav";
import { SidebarKeyboard } from "@/components/sidebar-keyboard";

export default function Layout({ children }: { children: React.ReactNode }) {
  const tree = source.getPageTree();
  // The home page is a hub above the sections; the sidebar lists sections only.
  const docsTree = {
    ...tree,
    children: tree.children.filter((node) => !(node.type === "page" && node.url === "/")),
  };
  return (
    // PostMovo: the notebook layout, as on Postiz's docs. The sidebar runs the full height with
    // the name, search and links; the sections are tabs above the page.
    <DocsLayout
      tree={docsTree}
      tabMode="navbar"
      nav={{
        mode: "auto",
        title: (
          <span className="docs-brand">
            <BrandMark size={26} />
            <PostmovoName />
            <span className="docs-brand-label">Docs</span>
          </span>
        ),
      }}
      themeSwitch={{ enabled: false }}
      sidebar={{
        collapsible: false,
        defaultOpenLevel: 0,
        banner: <SidebarBanner />,
        footer: <SidebarFooter />,
      }}
    >
      <SidebarKeyboard />
      {children}
    </DocsLayout>
  );
}
