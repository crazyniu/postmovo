"use client";

import { docsPath, docsSiteUrl } from "@openpost/social-images";
import { captureTelemetryEvent } from "@openpost/telemetry";
import { ThumbsDown, ThumbsUp } from "lucide-react";
import { useState } from "react";

// PostMovo: reports go to support by email. Upstream opened a GitHub issue and linked the page's
// source; PostMovo's repository is private until launch.
const supportEmail = "support@postmovo.com";

/** A prefilled email about the page. */
function docsIssueUrl(title: string, pageUrl: string) {
  const subject = encodeURIComponent(`Docs: ${title}`);
  const body = encodeURIComponent(`Page: ${docsSiteUrl}${pageUrl === "/" ? "" : pageUrl}\n\n`);
  return `mailto:${supportEmail}?subject=${subject}&body=${body}`;
}

/**
 * The end of every page: a one-click rating, a prefilled problem report and the
 * section's help page.
 */
export function PageFeedback({
  title,
  pageUrl,
  help,
}: {
  title: string;
  pageUrl: string;
  /** Authored MDX path. Omitted for generated pages, which have no editable source. */
  sourcePath?: string;
  help: { href: string; label: string };
}) {
  const [rating, setRating] = useState<"yes" | "no" | null>(null);
  const issueUrl = docsIssueUrl(title, pageUrl);

  function rate(value: "yes" | "no") {
    if (rating) return;
    setRating(value);
    captureTelemetryEvent("docs page rated", { helpful: value === "yes", page: pageUrl });
  }

  return (
    <footer className="docs-page-help">
      <div className="docs-feedback" role="group" aria-label="Page feedback">
        {rating === null ? (
          <>
            <span className="docs-feedback-question">Was this page helpful?</span>
            <button type="button" className="docs-feedback-button" onClick={() => rate("yes")}>
              <ThumbsUp size={15} aria-hidden="true" />
              Yes
            </button>
            <button type="button" className="docs-feedback-button" onClick={() => rate("no")}>
              <ThumbsDown size={15} aria-hidden="true" />
              No
            </button>
          </>
        ) : null}
        <p className="docs-feedback-thanks" role="status">
          {rating === "yes" && "Thanks for your feedback."}
          {rating === "no" && <a href={issueUrl}>Tell us what was missing</a>}
        </p>
      </div>
      <nav className="docs-page-links" aria-label="Page help">
        <a href={issueUrl}>Report a docs issue</a>
        <a href={docsPath(help.href)}>{help.label}</a>
      </nav>
    </footer>
  );
}
