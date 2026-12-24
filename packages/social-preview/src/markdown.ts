import type { Root } from "mdast";
import { fromMarkdown } from "mdast-util-from-markdown";
import { gfmStrikethroughFromMarkdown } from "mdast-util-gfm-strikethrough";
import { gfmTableFromMarkdown } from "mdast-util-gfm-table";
import { gfmStrikethrough } from "micromark-extension-gfm-strikethrough";
import { gfmTable } from "micromark-extension-gfm-table";
import type { PreviewPlatformKey } from "./model";

// A PeerTube description knows bold, italic, links and lists, and shows every other mark as it is.
const unknownToPeerTube = {
  disable: {
    null: [
      "blockQuote",
      "characterEscape",
      "codeFenced",
      "codeIndented",
      "codeText",
      "definition",
      "headingAtx",
      "labelStartImage",
      "setextUnderline",
      "thematicBreak",
    ],
  },
};

/** Reads Markdown as the network does, so a mark that stays visible there stays visible in the preview. */
export function parseMarkdown(text: string, platform?: PreviewPlatformKey): Root {
  if (platform === "peertube") return fromMarkdown(text, { extensions: [unknownToPeerTube] });
  return fromMarkdown(text, {
    extensions: [gfmStrikethrough(), gfmTable()],
    mdastExtensions: [gfmStrikethroughFromMarkdown(), gfmTableFromMarkdown()],
  });
}
