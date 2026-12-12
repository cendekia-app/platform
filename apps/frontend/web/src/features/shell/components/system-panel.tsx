import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Link } from "@tanstack/react-router";

import { type ShellRoute, useShell } from "../hooks/use-shell";
import type { RoutedNavItem, RoutedNavSystem } from "../model/routed-navigation";

type SystemPanelProps = {
  system: RoutedNavSystem<ShellRoute> | undefined;
  onNavigate?: () => void;
};

/**
 * The pages of one system, each module a titled group with every page listed (nothing folds away). Until the
 * navigation loads it shows a skeleton with no module items, and on a failed load a retry (spec 0006 UX-001).
 */
export function SystemPanel({ system, onNavigate }: SystemPanelProps) {
  const { loading, failed, retry } = useShell();
  return (
    <div className="flex min-w-0 flex-1 flex-col pr-3 pl-2">
      <div className="flex h-header shrink-0 items-center px-2.5">
        {system && (
          <h2 className="truncate text-md font-semibold tracking-snug">{system.label()}</h2>
        )}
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
        system && (
          <nav
            aria-label={system.label()}
            className="-mx-1 flex min-h-0 flex-1 flex-col gap-5 overflow-y-auto px-1 pb-2"
          >
            {system.groups.map((group) => (
              <section key={group.id} aria-labelledby={`nav-${group.id}`}>
                <h3
                  id={`nav-${group.id}`}
                  className="mb-0.5 flex h-6 items-center truncate px-2.5 text-xs font-medium text-faint-foreground"
                >
                  {group.label()}
                </h3>
                <ul className="flex flex-col gap-0.5">
                  {group.items.map((item) => (
                    <li key={item.route}>
                      <NavLink item={item} onNavigate={onNavigate} />
                    </li>
                  ))}
                </ul>
              </section>
            ))}
          </nav>
        )
      )}
    </div>
  );
}

function NavLink({
  item,
  onNavigate,
}: {
  item: RoutedNavItem<ShellRoute>;
  onNavigate?: () => void;
}) {
  const Glyph = item.icon;
  return (
    <Link
      to={item.route}
      search
      onClick={onNavigate}
      className="group flex h-9 items-center gap-2.5 rounded-md px-2.5 text-sm text-muted-foreground transition-control outline-none hover:bg-canvas-hover hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring aria-[current=page]:bg-card aria-[current=page]:font-medium aria-[current=page]:text-foreground aria-[current=page]:shadow-raised"
    >
      <Glyph
        aria-hidden
        className="size-4.5 shrink-0 text-faint-foreground group-hover:text-muted-foreground group-aria-[current=page]:text-primary"
      />
      <span className="truncate">{item.label()}</span>
    </Link>
  );
}
