"use client";
import { useSearchContext } from "fumadocs-ui/contexts/search";
import { useEffect, useState } from "react";
import { ArrowUpRight, KeyRound, LayoutDashboard, Search, Sparkles } from "lucide-react";
import { AnalyticsChoices } from "@/components/telemetry";

const quickLinks = [
  { href: "https://app.postmovo.com", label: "Open PostMovo", icon: LayoutDashboard },
  {
    href: "https://app.postmovo.com/settings?tab=developer",
    label: "Get an API key",
    icon: KeyRound,
  },
  { href: "https://postmovo.com", label: "postmovo.com", icon: Sparkles },
];

/** The top of the sidebar: search, then the links readers want from any page. */
export function SidebarBanner() {
  const { setOpenSearch } = useSearchContext();
  const [shortcut, setShortcut] = useState("⌘K");
  useEffect(() => {
    if (!/Mac|iPhone|iPad/u.test(navigator.platform)) setShortcut("Ctrl K");
  }, []);
  return (
    <div className="docs-sidebar-banner">
      <button
        type="button"
        className="docs-search"
        aria-label="Search documentation"
        onClick={() => setOpenSearch(true)}
      >
        <Search size={16} aria-hidden="true" />
        <span>Search...</span>
        <kbd aria-hidden="true">{shortcut}</kbd>
      </button>
      <nav className="docs-quick-links" aria-label="PostMovo links">
        {quickLinks.map(({ href, label, icon: Icon }) => (
          <a key={href} href={href}>
            <Icon size={16} aria-hidden="true" />
            {label}
          </a>
        ))}
      </nav>
    </div>
  );
}

/** The bottom of the sidebar: start an account, and the cookie choices. */
export function SidebarFooter() {
  return (
    <div className="docs-sidebar-footer">
      <a href="https://app.postmovo.com/register">
        Start for $0
        <ArrowUpRight size={15} aria-hidden="true" />
      </a>
      <AnalyticsChoices />
    </div>
  );
}
