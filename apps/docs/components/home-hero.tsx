/** The documentation hub's opening: the title and what the docs cover. */
export function HomeHero({ title, description }: { title: string; description?: string }) {
  return (
    <header className="docs-home-hero">
      <h1>{title}</h1>
      {description && <p className="docs-home-lead">{description}</p>}
    </header>
  );
}
