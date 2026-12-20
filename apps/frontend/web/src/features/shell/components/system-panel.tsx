import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useId } from "react";

import { useShell } from "../hooks/use-shell";
import type { NavItem } from "../model/navigation";
import { titleCase } from "../model/title-case";
import { NavLink } from "./nav-link";

/** One section of the panel: a system's titled group, or a section of Beranda, which may have no title. */
type PanelGroup = { id: string; label: (() => string) | null; items: readonly NavItem[] };

type SystemPanelProps = {
  title: string;
  groups: readonly PanelGroup[];
  currentRoute: string;
  onNavigate?: () => void;
};

/**
 * The chosen system's pages, each module a titled section with every page listed (nothing folds away), with the work
 * waiting behind a page counted beside it. Until the navigation loads it shows a skeleton with no module items, and
 * on a failed load a retry (spec 0006 UX-001).
 */
export function SystemPanel({ title, groups, currentRoute, onNavigate }: SystemPanelProps) {
  const { loading, failed, retry, counts } = useShell();
  const panelId = useId();
  return (
    <div className="flex min-w-0 flex-1 flex-col pr-3 pl-2">
      <div className="flex h-header shrink-0 items-center px-2.5">
        <h2 className="truncate text-base font-semibold tracking-snug">{titleCase(title)}</h2>
      </div>
      {failed ? (
        <div role="alert" className="flex flex-col items-start gap-3 px-2.5 text-sm">
          <p className="text-muted-foreground">{m.shell_nav_failed()}</p>
          <Button onClick={retry}>{m.shell_nav_retry()}</Button>
        </div>
      ) : loading ? (
        <SkeletonGroup label={m.shell_nav_loading()} className="flex flex-col gap-2 px-2.5">
          {[0, 1, 2, 3].map((i) => (
            <Skeleton key={i} className="h-7" />
          ))}
        </SkeletonGroup>
      ) : (
        <nav
          aria-label={title}
          className="-mx-1 scrollbar-none flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto px-1 pb-2"
        >
          {groups.map((group) => (
            <section
              key={group.id}
              aria-labelledby={group.label ? `${panelId}-${group.id}` : undefined}
              className="flex flex-col"
            >
              {group.label && (
                <h3
                  id={`${panelId}-${group.id}`}
                  className="mb-0.5 flex h-6 items-center gap-2 px-2.5 text-xs font-medium text-faint-foreground"
                >
                  <span className="min-w-0 flex-1 truncate">{titleCase(group.label())}</span>
                </h3>
              )}
              <ul className="flex flex-col gap-0.5">
                {group.items.map((item) => (
                  <li key={item.route}>
                    <NavLink
                      item={item}
                      active={item.route === currentRoute}
                      count={counts[item.route]}
                      onNavigate={onNavigate}
                    />
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </nav>
      )}
    </div>
  );
}
