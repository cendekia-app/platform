import type { ReactNode } from "react";

import { cn } from "../lib/utils";
import { BrandMark } from "./brand-mark";

/**
 * The page before someone is in: the brand, what this step is, and the one thing to do. `label` names the app under
 * the brand when it is not the school app; `wide` gives a page with a whole form its room.
 */
export function EntryFrame({
  title,
  description,
  label,
  wide,
  footer,
  children,
}: {
  title: ReactNode;
  description?: ReactNode;
  label?: string;
  wide?: boolean;
  footer?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <main className="grid min-h-dvh grid-rows-[1fr_auto] justify-items-center gap-6 bg-canvas px-4 py-6 text-foreground sm:py-10">
      <div className={cn("grid w-full content-center gap-6", wide ? "max-w-2xl" : "max-w-sm")}>
        <div className="flex items-center gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-primary-layered text-primary-foreground shadow-primary">
            <BrandMark className="h-4.5" />
          </span>
          <span className="grid">
            <span className="text-base font-semibold tracking-snug">Cendekia</span>
            {label && <span className="text-xs text-muted-foreground">{label}</span>}
          </span>
        </div>
        <section className="grid min-w-0 gap-5 rounded-2xl bg-card p-5 shadow-panel sm:p-7">
          <div className="grid gap-1.5">
            <h1 className="text-xl font-semibold tracking-tight text-balance">{title}</h1>
            {description && (
              <p className="text-sm text-pretty text-muted-foreground">{description}</p>
            )}
          </div>
          {children}
        </section>
      </div>
      {footer}
    </main>
  );
}
