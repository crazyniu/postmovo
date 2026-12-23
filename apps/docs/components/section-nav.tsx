"use client";
import Link from "fumadocs-core/link";
import { useSearchContext } from "fumadocs-ui/contexts/search";
import { useNotebookLayout } from "fumadocs-ui/layouts/notebook";
import { isLayoutTabActive } from "fumadocs-ui/layouts/shared";
import { KeyRound, Menu, Search } from "lucide-react";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { AnalyticsChoices } from "@/components/telemetry";

const websiteUrl = "https://postmovo.com";
const appUrl = "https://app.postmovo.com";

/** Sections whose readers call the API and need a key at hand. */
const developerRoutes = ["/automate", "/api-reference", "/examples"];

/** The way out of the docs, the same on every page: the website, then the app. */
function SiteButtons() {
  return (
    <>
      <a className="docs-button docs-button--website" href={websiteUrl}>
        Website
      </a>
      <a className="docs-button docs-button--primary" href={appUrl}>
        Open app
      </a>
    </>
  );
}

/**
 * The bar above the page: the sections on the left, the website and the app on the right. Phones
 * get the logo, search and the menu button instead of the sections.
 */
export function DocsHeader() {
  const {
    slots,
    props: { tabs },
  } = useNotebookLayout();
  const pathname = usePathname();
  const active = tabs.findLast((tab) => isLayoutTabActive(tab, pathname));
  const needsKey = developerRoutes.some(
    (route) => pathname === route || pathname.startsWith(`${route}/`),
  );
  return (
    <header
      id="nd-subnav"
      className="docs-header sticky top-(--fd-docs-row-1) z-10 [grid-area:header] layout:[--fd-header-height:--spacing(15)]"
    >
      {slots.navTitle ? <slots.navTitle className="docs-header-brand" /> : null}
      <nav className="docs-header-tabs" aria-label="Documentation sections">
        {tabs.map((tab) => (
          <Link key={tab.url} href={tab.url} aria-current={tab === active ? "true" : undefined}>
            {tab.title}
          </Link>
        ))}
      </nav>
      <div className="docs-header-actions">
        {needsKey ? (
          <a className="docs-header-link" href={`${appUrl}/settings?tab=developer`}>
            <KeyRound size={15} aria-hidden="true" />
            API keys
          </a>
        ) : null}
        <SiteButtons />
      </div>
      <div className="docs-header-phone">
        {slots.searchTrigger ? <slots.searchTrigger.sm hideIfDisabled /> : null}
        {slots.sidebar ? (
          <slots.sidebar.trigger>
            <Menu aria-hidden="true" />
          </slots.sidebar.trigger>
        ) : null}
      </div>
    </header>
  );
}

/** The top of the sidebar: search, the first thing to reach for. */
export function SidebarBanner() {
  const { setOpenSearch } = useSearchContext();
  const [shortcut, setShortcut] = useState("⌘K");
  useEffect(() => {
    if (!/Mac|iPhone|iPad/u.test(navigator.platform)) setShortcut("Ctrl K");
  }, []);
  return (
    <button
      type="button"
      className="docs-search"
      aria-label="Search documentation"
      onClick={() => setOpenSearch(true)}
    >
      <Search size={16} aria-hidden="true" />
      <span>Search docs</span>
      <kbd aria-hidden="true">{shortcut}</kbd>
    </button>
  );
}

/** The bottom of the phone menu. Wider screens show the same buttons in the bar above the page. */
export function SidebarFooter() {
  return (
    <div className="docs-drawer-links">
      <SiteButtons />
    </div>
  );
}

const siteLinks = [
  { href: websiteUrl, label: "Website" },
  { href: `${websiteUrl}/pricing`, label: "Pricing" },
  { href: `${websiteUrl}/blog`, label: "Blog" },
  { href: `${websiteUrl}/contact`, label: "Support" },
  { href: `${websiteUrl}/privacy`, label: "Privacy" },
  { href: `${websiteUrl}/terms`, label: "Terms" },
];

/** The last line of every page: the website's pages and the cookie choices. */
export function SiteLinks() {
  return (
    <div className="docs-site-links">
      <nav aria-label="Website">
        {siteLinks.map(({ href, label }) => (
          <a key={href} href={href}>
            {label}
          </a>
        ))}
      </nav>
      <AnalyticsChoices />
    </div>
  );
}
