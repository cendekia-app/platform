import { m } from "@cendekia/i18n/messages";
import { BrandMark } from "@cendekia/ui/components/brand-mark";
import { Button } from "@cendekia/ui/components/button";
import { SignOutIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { myChildrenQuery } from "~/api/my-children";
import { env } from "~/lib/env";
import { portalHome } from "~/lib/portal-paths";

import { portalTitle } from "../model/wording";
import { InstallOffer } from "./install-offer";

/**
 * The frame of a guardian or a student: phone first, without the staff rail, scopes or search. Leaving goes through /signed-out, which
 * drops every loaded answer, so the next person on a shared phone finds nothing.
 */
export function PortalFrame({ children }: { children: ReactNode }) {
  const { data } = useQuery(myChildrenQuery);
  return (
    <div className="group/portal flex min-h-dvh flex-col bg-canvas text-foreground">
      <header className="sticky top-0 z-10 border-b bg-canvas">
        <div className="mx-auto flex h-14 w-full max-w-3xl items-center justify-between gap-3 px-4 group-has-[[data-guardian-page]]/portal:max-w-5xl">
          <a href={portalHome} className="flex min-h-11 items-center gap-2 font-semibold">
            <span className="text-primary">
              <BrandMark className="h-4.5" />
            </span>
            {portalTitle(data)}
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
      <main className="mx-auto flex w-full max-w-3xl flex-1 flex-col px-4 py-4 group-has-[[data-guardian-page]]/portal:max-w-5xl sm:py-6">
        {children}
        <InstallOffer show={!!data?.length} />
      </main>
    </div>
  );
}
