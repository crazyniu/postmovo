import type { Metadata } from "next";
import { Providers } from "@/components/providers";
import "@fontsource-variable/dm-sans";
import "@fontsource-variable/geist";
import "@fontsource-variable/geist-mono";
import "@fontsource-variable/manrope";
import "./global.css";
import "./postmovo-theme.css";
import { docsPath, docsSiteUrl, docsSocialImageUrlForRoute } from "@openpost/social-images";

const docsSocialImagePath = docsSocialImageUrlForRoute("/");

export const metadata: Metadata = {
  metadataBase: new URL(docsSiteUrl),
  title: { template: "%s | PostMovo Docs", default: "PostMovo Docs" },
  description:
    "Connect your accounts, publish your first post, and keep your content moving with PostMovo.",
  // Browsers keep a tab icon for days by its address: raise `v` whenever the drawing changes.
  icons: {
    icon: docsPath("/assets/brand/icon.svg?v=2"),
    apple: docsPath("/assets/brand/apple-touch-icon.png?v=2"),
  },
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
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" suppressHydrationWarning>
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
