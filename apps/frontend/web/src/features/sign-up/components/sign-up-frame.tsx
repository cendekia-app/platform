import { m } from "@cendekia/i18n/messages";
import { BrandMark } from "@cendekia/ui/components/brand-mark";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import type { ReactNode } from "react";

import { AppVersion } from "~/components/app-version";

/** The pages of a school that is not a customer yet: room for a form beside its estimate, and the way in for others. */
export function SignUpFrame({
  title,
  description,
  aside,
  children,
}: {
  /** Left out while it is not known yet what the page will say. */
  title?: string;
  description?: string;
  aside?: ReactNode;
  children: ReactNode;
}) {
  return (
    <main className="min-h-dvh bg-canvas px-4 py-5 text-foreground sm:px-6 sm:py-8">
      <div className="mx-auto flex max-w-5xl flex-col gap-6 sm:gap-8">
        <header className="flex items-center gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-primary-layered text-primary-foreground shadow-primary">
            <BrandMark className="h-4.5" />
          </span>
          <span className="grid flex-1">
            <span className="text-base font-semibold tracking-snug">Cendekia</span>
            <span className="text-xs text-muted-foreground">{m.signup_label()}</span>
          </span>
          {aside}
        </header>
        <div className="grid gap-1.5">
          {title ? (
            <h1 className="text-2xl font-semibold tracking-tight text-balance">{title}</h1>
          ) : (
            <Skeleton className="h-8 w-72 max-w-full" />
          )}
          {description && (
            <p className="max-w-prose text-sm text-pretty text-muted-foreground">{description}</p>
          )}
        </div>
        {children}
        <AppVersion />
      </div>
    </main>
  );
}
