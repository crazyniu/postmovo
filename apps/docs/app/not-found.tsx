import Link from "next/link";
import { BrandMark } from "@/components/brand-mark";
import { PostmovoName } from "@/components/postmovo-name";
import { docsPath } from "@openpost/social-images";
import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Page not found",
  robots: { index: false, follow: false },
};

export default function NotFound() {
  return (
    <main className="op-recovery op-recovery--illustrated">
      <Link href="/" className="op-recovery-brand">
        <BrandMark />
        <PostmovoName />
        <span className="docs-brand-label">Docs</span>
      </Link>
      <div className="op-recovery-body">
        <img
          className="op-recovery-art"
          src={docsPath("/assets/brand/not-found.svg")}
          alt="404"
          width={672}
          height={352}
          // Every page carries the not-found boundary; a low priority keeps
          // this art from being preloaded on pages that never show it.
          fetchPriority="low"
        />
        <h1>Page not found</h1>
        <p className="op-recovery-copy">The link may be old or mistyped.</p>
        <div className="op-recovery-actions">
          <Link href="/" data-static-action>
            Back to docs
          </Link>
          <Link href="/guides/quickstart" className="op-recovery-link">
            Quickstart
          </Link>
        </div>
      </div>
    </main>
  );
}
