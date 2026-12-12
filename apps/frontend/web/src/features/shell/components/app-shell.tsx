import { m } from "@cendekia/i18n/messages";
import type { ReactNode } from "react";

import { ShellProvider } from "../hooks/use-shell";
import { RouteGate } from "./route-gate";
import { ShellSidebar } from "./shell-sidebar";
import { SiteHeader } from "./site-header";

const mainId = "main-content";

/**
 * The tray shell (DESIGN.md "Layout"): the rail and the active system's sidebar sit flat on the canvas from 1024 px
 * (a sheet below it), the header above, and the page in one rounded panel that scrolls on its own.
 */
export function AppShell({ children }: { children: ReactNode }) {
  return (
    <ShellProvider>
      <div className="flex h-dvh overflow-hidden bg-canvas text-foreground">
        <button
          type="button"
          onClick={() => document.getElementById(mainId)?.focus()}
          className="sr-only rounded-md bg-card px-3 py-2 text-sm font-medium shadow-pop focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50"
        >
          {m.shell_skip_to_content()}
        </button>
        <ShellSidebar className="hidden lg:flex" />
        <div className="flex min-w-0 flex-1 flex-col">
          <SiteHeader />
          <div className="flex min-h-0 flex-1 sm:pr-2 sm:pb-2">
            <main
              id={mainId}
              tabIndex={-1}
              className="flex min-w-0 flex-1 flex-col overflow-y-auto overscroll-contain bg-page shadow-panel outline-none sm:rounded-2xl"
            >
              <div className="flex flex-1 flex-col p-4 sm:p-6">
                <RouteGate>{children}</RouteGate>
              </div>
            </main>
          </div>
        </div>
      </div>
    </ShellProvider>
  );
}
