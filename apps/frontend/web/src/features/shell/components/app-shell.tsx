import { configureApi } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { HouseIcon, PiggyBankIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useEffect } from "react";

import { useActiveUnit } from "~/hooks";

const nav = [
  { to: "/", label: () => m.nav_home(), icon: HouseIcon },
  { to: "/finance/savings", label: () => m.nav_savings(), icon: PiggyBankIcon },
] as const;

/**
 * App frame: a sidebar on wide screens and a bottom bar on phones.
 * Later the menu is built from active modules (license) and role permissions (access).
 */
export function AppShell({ children }: { children: ReactNode }) {
  const [unit] = useActiveUnit();
  useEffect(() => configureApi({ getUnitId: () => unit }), [unit]);

  return (
    <div className="min-h-dvh md:grid md:grid-cols-[240px_1fr]">
      <aside className="hidden border-r bg-card p-4 md:block">
        <p className="mb-6 px-2 text-lg font-semibold">{m.app_name()}</p>
        <NavLinks />
      </aside>
      <main className="mx-auto w-full max-w-5xl p-4 pb-24 md:p-8">{children}</main>
      <nav className="fixed inset-x-0 bottom-0 border-t bg-card p-2 md:hidden">
        <NavLinks horizontal />
      </nav>
    </div>
  );
}

function NavLinks({ horizontal = false }: { horizontal?: boolean }) {
  return (
    <ul className={horizontal ? "flex justify-around" : "flex flex-col gap-1"}>
      {nav.map(({ to, label, icon: Icon }) => (
        <li key={to}>
          <Link
            to={to}
            className="flex items-center gap-3 rounded-md px-3 py-2 text-sm text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
            activeProps={{ className: "bg-muted text-foreground font-medium" }}
            activeOptions={{ exact: to === "/" }}
          >
            <Icon className="size-5" aria-hidden />
            {label()}
          </Link>
        </li>
      ))}
    </ul>
  );
}
