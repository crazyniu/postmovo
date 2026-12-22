"use client";
import { RootProvider } from "fumadocs-ui/provider/next";
import { lazy } from "react";
import { Telemetry } from "./telemetry";

const Search = lazy(() => import("./search"));

export function Providers({ children }: { children: React.ReactNode }) {
  return (
    <RootProvider
      search={{ SearchDialog: Search, preload: false }}
      // PostMovo: the docs share the website's dark look.
      theme={{ forcedTheme: "dark", defaultTheme: "dark", enableSystem: false }}
    >
      <Telemetry />
      {children}
    </RootProvider>
  );
}
