import { DocsLayout } from "fumadocs-ui/layouts/notebook";
import { getLayoutTabs } from "fumadocs-ui/layouts/shared";
import { source } from "@/lib/source";
import { BrandMark } from "@/components/brand-mark";
import { PostmovoName } from "@/components/postmovo-name";
import { DocsHeader, SidebarBanner, SidebarFooter } from "@/components/section-nav";
import { SidebarKeyboard } from "@/components/sidebar-keyboard";
import { withHomeInGuides } from "@/lib/postmovo-sidebar";

export default function Layout({ children }: { children: React.ReactNode }) {
  const tree = withHomeInGuides(source.getPageTree());
  const tabs = getLayoutTabs(tree).map((tab) =>
    tab.url === "/" ? { ...tab, url: "/guides" } : tab,
  );
  return (
    // PostMovo: the notebook layout. The sidebar holds the logo, search and the pages of one
    // section; the bar above the page holds the sections, the website and the app.
    <DocsLayout
      tree={tree}
      tabs={tabs}
      tabMode="navbar"
      slots={{ header: DocsHeader }}
      nav={{
        mode: "auto",
        title: (
          <span className="docs-brand">
            <BrandMark size={24} />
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
