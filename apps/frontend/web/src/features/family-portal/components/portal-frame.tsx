import { m } from "@cendekia/i18n/messages";
import { BrandMark } from "@cendekia/ui/components/brand-mark";
import { Button } from "@cendekia/ui/components/button";
import { SignOutIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import { env } from "~/lib/env";
import { portalHome } from "~/lib/portal-paths";

/**
 * The guardian's frame: phone first, without the staff rail, scopes or search. Leaving goes through /signed-out, which
 * drops every loaded answer, so the next person on a shared phone finds nothing.
 */
export function PortalFrame({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-dvh flex-col bg-canvas text-foreground">
      <header className="sticky top-0 z-10 border-b bg-canvas">
        <div className="mx-auto flex h-14 w-full max-w-3xl items-center justify-between gap-3 px-4">
          <a href={portalHome} className="flex min-h-11 items-center gap-2 font-semibold">
            <BrandMark className="h-4.5 text-primary" />
            {m.my_children()}
          </a>
          <div className="flex items-center gap-1">
            {env.VITE_CLERK_PUBLISHABLE_KEY && (
              <Button variant="ghost" onClick={() => window.location.assign("/signed-out")}>
                <SignOutIcon aria-hidden />
                {m.entry_exit()}
              </Button>
            )}
          </div>
        </div>
      </header>
      <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col px-4 py-4 sm:py-6">
        {children}
      </main>
    </div>
  );
}
