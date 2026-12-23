import {
  POSTMOVO_PURPLE,
  POSTMOVO_PURPLE_ON_DARK,
  postmovoWordmark,
} from "@openpost/ui/postmovo-wordmark";

/** The name as PostMovo draws it, as tall as the capitals of the text around it. */
export function PostmovoName() {
  const { viewBox, post, movo } = postmovoWordmark;
  return (
    <svg viewBox={viewBox} role="img" aria-label="PostMovo" className="h-[0.74em] w-auto shrink-0">
      <path fill="currentColor" d={post} />
      <path fill={POSTMOVO_PURPLE} className="dark:hidden" d={movo} />
      <path fill={POSTMOVO_PURPLE_ON_DARK} className="hidden dark:block" d={movo} />
    </svg>
  );
}
