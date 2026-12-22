import type { Metadata } from "next";
import { Providers } from "@/components/providers";
import "@fontsource-variable/dm-sans";
import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/manrope";
import "./global.css";
import "./postmovo-theme.css";
import { docsPath, docsSiteUrl, docsSocialImageUrlForRoute } from "@openpost/social-images";
import { docsDitherTextures } from "@/lib/dither-textures";
import type { CSSProperties } from "react";

const docsSocialImagePath = docsSocialImageUrlForRoute("/");

export const metadata: Metadata = {
  metadataBase: new URL(docsSiteUrl),
  title: { template: "%s | PostMovo Docs", default: "PostMovo Docs" },
  description:
    "Connect your accounts, publish your first post, and keep your content moving with PostMovo.",
  icons: { icon: docsPath("/assets/brand/icon.svg") },
  openGraph: {
    siteName: "PostMovo Docs",
    type: "website",
    images: [
      {
        url: docsSocialImagePath,
        width: 1200,
        height: 630,
        type: "image/png",
        alt: "PostMovo documentation social preview.",
      },
    ],
  },
  twitter: {
    card: "summary_large_image",
    images: [
      {
        url: docsSocialImagePath,
        width: 1200,
        height: 630,
        alt: "PostMovo documentation social preview.",
      },
    ],
  },
  other: {
    "integration-screenshot-sources": docsPath("/assets/screenshots/integrations/SOURCES.txt"),
    "integration-screenshot-license": docsPath(
      "/assets/screenshots/integrations/POSTIZ-LICENSE.txt",
    ),
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body style={docsDitherTextures as CSSProperties}>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
