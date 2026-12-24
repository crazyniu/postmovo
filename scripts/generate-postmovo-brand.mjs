// Writes every PostMovo logo file from the one drawing below: the paper plane on its purple tile,
// and the wordmark from `packages/ui/src/lib/postmovo-wordmark.ts`. Change the drawing here, run
// `bun scripts/generate-postmovo-brand.mjs`, then `bun scripts/sync-static-ui.mjs` and
// `bun apps/marketing/scripts/sync-static-404.mjs` for the pages that carry a copy.
import { writeFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import sharp from "sharp";
import {
  POSTMOVO_PURPLE,
  POSTMOVO_PURPLE_ON_DARK,
  postmovoWordmark,
} from "../packages/ui/src/lib/postmovo-wordmark.ts";

const root = fileURLToPath(new URL("../", import.meta.url));

const plane = `<path fill="#fff" d="M149 156 453 226 217 260Z"/>
  <path fill="#d6c6ff" d="M217 260 453 226 168 375Z"/>
  <path fill="none" stroke="#f0abfc" stroke-width="17" stroke-linecap="round" stroke-dasharray="22 28" d="M194 263C140 275 93 325 71 387"/>`;

/** The tile: rounded for pages and tabs, square where the system cuts the corners itself. */
const tile = ({ radius = 116, scale = 1 } = {}) => {
  const inset = 256 * (1 - scale);
  const art =
    scale === 1
      ? plane
      : `<g transform="translate(${inset} ${inset}) scale(${scale})">${plane}</g>`;
  return `<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512" viewBox="0 0 512 512">
  <rect width="512" height="512"${radius ? ` rx="${radius}"` : ""} fill="${POSTMOVO_PURPLE}"/>
  ${art}
</svg>
`;
};

/** Only the plane, for a coloured or photographic ground. */
const mark = `<svg xmlns="http://www.w3.org/2000/svg" width="512" height="512" viewBox="0 0 512 512">
  <path fill="${POSTMOVO_PURPLE}" d="M149 156 453 226 217 260Z"/>
  <path fill="#4a1da8" d="M217 260 453 226 168 375Z"/>
  <path fill="none" stroke="#d65cfb" stroke-width="17" stroke-linecap="round" stroke-dasharray="22 28" d="M194 263C140 275 93 325 71 387"/>
</svg>
`;

/** The sender picture some mail apps show (BIMI), which accepts only the SVG Tiny PS profile. */
const mailAvatar = `<svg xmlns="http://www.w3.org/2000/svg" version="1.2" baseProfile="tiny-ps" viewBox="0 0 512 512">
  <title>PostMovo</title>
  <rect width="512" height="512" fill="${POSTMOVO_PURPLE}"/>
  <g transform="translate(51.2 51.2) scale(0.8)">${plane}</g>
</svg>
`;

const wordmark = (post, movo) => {
  const { viewBox, width, height } = postmovoWordmark;
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="${viewBox}">
  <title>PostMovo</title>
  <path fill="${post}" d="${postmovoWordmark.post}"/>
  <path fill="${movo}" d="${postmovoWordmark.movo}"/>
</svg>
`;
};

const write = (path, content) => writeFile(`${root}${path}`, content);
const png = (svg, size) =>
  sharp(Buffer.from(svg), { density: 72 * Math.max(1, size / 256) })
    .resize(size, size)
    .png({ compressionLevel: 9 });
const opaque = (svg, size) => png(svg, size).flatten({ background: POSTMOVO_PURPLE });

/** An .ico that holds PNG pictures, which every current browser reads. */
async function ico(svg, sizes) {
  const images = await Promise.all(sizes.map((size) => png(svg, size).toBuffer()));
  const header = Buffer.alloc(6 + images.length * 16);
  header.writeUInt16LE(1, 2);
  header.writeUInt16LE(images.length, 4);
  let offset = header.length;
  for (const [index, image] of images.entries()) {
    const entry = 6 + index * 16;
    header.writeUInt8(sizes[index], entry);
    header.writeUInt8(sizes[index], entry + 1);
    header.writeUInt16LE(1, entry + 4);
    header.writeUInt16LE(32, entry + 6);
    header.writeUInt32LE(image.length, entry + 8);
    header.writeUInt32LE(offset, entry + 12);
    offset += image.length;
  }
  return Buffer.concat([header, ...images]);
}

const rounded = tile();
const square = tile({ radius: 0 });
// Android cuts a maskable icon to a circle of 80%, so the plane is drawn smaller there.
const maskable = tile({ radius: 0, scale: 0.8 });

/** The plane of the phone app's launch screen: 120 wide in the middle of 288. */
const launchPlane = `<svg xmlns="http://www.w3.org/2000/svg" width="288" height="288" viewBox="0 0 288 288">
  <g transform="translate(29.92 42.16) scale(.39474)"><path fill="#fff" d="M149 156 453 226 217 260Z"/><path fill="#d6c6ff" d="M217 260 453 226 168 375Z"/></g>
</svg>
`;
const android = "apps/mobile/android/app/src/main/res";
const ios = "apps/mobile/ios/Runner/Assets.xcassets";

await Promise.all([
  // Android 8 and later draw the icon from ic_plane.xml; these are for older phones.
  ...Object.entries({ mdpi: 48, hdpi: 72, xhdpi: 96, xxhdpi: 144, xxxhdpi: 192 }).map(
    async ([density, size]) =>
      write(`${android}/mipmap-${density}/ic_launcher.png`, await png(rounded, size).toBuffer()),
  ),
  write(`${ios}/AppIcon.appiconset/icon.png`, await opaque(square, 1024).toBuffer()),
  ...[1, 2, 3].map(async (scale) =>
    write(
      `${ios}/LaunchImage.imageset/plane@${scale}x.png`,
      await png(launchPlane, 288 * scale).toBuffer(),
    ),
  ),
  ...[
    "assets/brand/icon.svg",
    "assets/brand/logo.svg",
    "assets/brand/logo-dark.svg",
    "apps/marketing/static/icon.svg",
    "packages/n8n-nodes-openpost/credentials/postmovo.svg",
    "packages/n8n-nodes-openpost/icons/postmovo.svg",
    "packages/n8n-nodes-openpost/nodes/PostMovo/postmovo.svg",
    "packages/n8n-nodes-openpost/nodes/PostMovo/postmovo.dark.svg",
    "packages/n8n-nodes-openpost/nodes/PostMovo/v1/postmovo.svg",
    "packages/n8n-nodes-openpost/nodes/PostMovo/v1/postmovo.dark.svg",
  ].map((path) => write(path, rounded)),
  write("assets/brand/postmovo/wordmark.svg", wordmark("#15101f", POSTMOVO_PURPLE)),
  write("assets/brand/postmovo/wordmark-dark.svg", wordmark("#ffffff", POSTMOVO_PURPLE_ON_DARK)),
  write("assets/brand/postmovo-mark.png", await png(rounded, 256).toBuffer()),
  write("assets/brand/postmovo/icon-512.png", await opaque(square, 512).toBuffer()),
  write("assets/brand/postmovo/mark-512.png", await png(mark, 512).toBuffer()),
  write("assets/brand/pwa-192.png", await opaque(square, 192).toBuffer()),
  write("assets/brand/pwa-512.png", await opaque(square, 512).toBuffer()),
  write("assets/brand/pwa-maskable-512.png", await opaque(maskable, 512).toBuffer()),
  write("assets/brand/apple-touch-icon.png", await opaque(square, 180).toBuffer()),
  write("apps/marketing/static/apple-touch-icon.png", await opaque(square, 180).toBuffer()),
  write("apps/marketing/static/bimi.svg", mailAvatar),
  write("apps/marketing/static/favicon.ico", await ico(rounded, [16, 32, 48])),
]);
