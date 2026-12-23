import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

const pages = [
  { path: "/", label: m.console_nav_activation },
  { path: "/regional-checks", label: m.console_nav_regional },
  { path: "/plans", label: m.prepaid_plans },
  { path: "/credits", label: m.prepaid_credits },
  { path: "/reconciliation-runs", label: m.console_nav_runs },
];

/** The frame every console page shares: one menu that says where you are, the page, and the release at the foot. */
export function ConsoleShell({ path, children }: { path: string; children: ReactNode }) {
  const current = pages.some((page) => page.path === path) ? path : "/";
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="sticky top-0 z-10 border-b bg-card">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 px-4 sm:px-6 lg:px-8">
          <p className="flex h-12 items-center gap-2 text-sm font-semibold">
            <img src="/favicon.svg" alt="" className="size-5" />
            {m.console_title()}
          </p>
          <nav
            aria-label={m.console_title()}
            className="-mx-4 flex min-w-0 overflow-x-auto px-3 max-sm:w-screen sm:mx-0 sm:px-0"
          >
            {pages.map((page) => (
              <a
                key={page.path}
                href={page.path}
                // On a phone the menu scrolls sideways; the current page must be the part on screen.
                ref={
                  page.path === current
                    ? (tab) => tab?.scrollIntoView({ block: "nearest", inline: "center" })
                    : undefined
                }
                aria-current={page.path === current ? "page" : undefined}
                className={cn(
                  "flex h-11 shrink-0 items-center border-b-2 border-transparent px-3 text-sm whitespace-nowrap text-muted-foreground outline-none hover:text-foreground focus-visible:shadow-focus sm:h-12",
                  page.path === current && "border-primary font-semibold text-foreground",
                )}
              >
                {page.label()}
              </a>
            ))}
          </nav>
        </div>
      </header>
      <main className="mx-auto grid w-full max-w-6xl gap-5 p-4 wrap-anywhere sm:p-6 lg:p-8">
        {children}
      </main>
      <footer className="mx-auto mt-auto w-full max-w-6xl px-4 pb-4 text-xs text-muted-foreground sm:px-6 lg:px-8">
        {m.app_version({ version: import.meta.env.VITE_APP_VERSION })}
      </footer>
    </div>
  );
}
