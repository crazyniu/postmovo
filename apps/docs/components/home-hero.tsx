import Link from "next/link";

/** The documentation hub's opening: the title, what the docs cover, and where to start. */
export function HomeHero({ title, description }: { title: string; description?: string }) {
  return (
    <header className="docs-home-hero">
      <h1>{title}</h1>
      {description && <p className="docs-home-lead">{description}</p>}
      <div className="docs-home-actions">
        <Link
          className="docs-button docs-button--primary docs-button--large"
          href="/guides/quickstart"
        >
          Schedule your first post
        </Link>
        <a className="docs-button docs-button--large" href="https://app.postmovo.com/register">
          Start for $0
        </a>
      </div>
    </header>
  );
}
