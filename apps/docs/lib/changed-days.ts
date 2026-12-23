import { execFileSync } from "node:child_process";

/**
 * The day each page's file last changed, from the Git history. Generated pages have no file in
 * Git and carry no date; a copy without history has none at all.
 */
function readChangedDays(): Map<string, string> {
  const days = new Map<string, string>();
  try {
    const log = execFileSync(
      "git",
      ["log", "--format=@%cs", "--name-only", "--relative", "--", "content/docs"],
      { encoding: "utf8", maxBuffer: 64 * 1024 * 1024 },
    );
    let day = "";
    for (const line of log.split("\n")) {
      if (line.startsWith("@")) day = line.slice(1);
      else if (line && !days.has(line)) days.set(line, day);
    }
  } catch {
    // The dates are a hint for search engines, never a reason to fail the build.
  }
  return days;
}

let known: Map<string, string> | undefined;

/** The day a content file (`guides/ideas.mdx`) last changed, when Git knows it. */
export function changedDay(page: string) {
  known ??= readChangedDays();
  return known.get(`content/docs/${page}`);
}
