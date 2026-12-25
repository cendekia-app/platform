import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Sheet, SheetContent, SheetTitle, SheetTrigger } from "@cendekia/ui/components/sheet";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { readChoice, saveChoice } from "@cendekia/ui/lib/stored-choice";
import { useTheme } from "@cendekia/ui/lib/use-theme";
import { Bars3Icon, ChevronRightIcon, MoonIcon, SunIcon } from "@heroicons/react/20/solid";
import { useHotkey } from "@tanstack/react-hotkeys";
import { Link, Outlet, useParams, useRouterState } from "@tanstack/react-router";
import { useEffect, useRef, useState } from "react";

import { useDirectory } from "~/lib/directory";

import { entryOf } from "../navigation";
import { ConsoleSearch } from "./console-search";
import { ConsoleSidebar } from "./console-sidebar";

const mainId = "main-content";
const sidebarKey = "cendekia-console-sidebar";

function useCollapsed() {
  const [collapsed, setCollapsed] = useState(
    () => readChoice(sidebarKey, ["collapsed", "open"]) === "collapsed",
  );
  useEffect(() => saveChoice(sidebarKey, collapsed ? "collapsed" : "open"), [collapsed]);
  const toggle = () => setCollapsed((value) => !value);
  useHotkey("Mod+B", toggle);
  return { collapsed, toggle };
}

/**
 * The console's frame, the school app's tray shell (DESIGN.md "Layout"): the menu flat on the canvas, a bar on top,
 * and the page in one rounded panel that scrolls on its own. Below 1024 px the menu opens as a drawer.
 */
export function ConsoleShell() {
  const { collapsed, toggle } = useCollapsed();
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const main = useRef<HTMLElement>(null);
  const shown = useRef(pathname);
  useEffect(() => {
    // After a page change, keyboard and screen reader users start at the new page, and it starts at its top.
    if (shown.current === pathname) return;
    shown.current = pathname;
    main.current?.scrollTo({ top: 0 });
    main.current?.focus({ preventScroll: true });
  }, [pathname]);
  return (
    <div className="relative flex h-dvh overflow-hidden bg-canvas text-foreground">
      <button
        type="button"
        onClick={() => main.current?.focus()}
        className="sr-only z-50 rounded-md bg-card px-3 py-2 text-sm font-medium shadow-pop focus:not-sr-only focus:fixed focus:top-3 focus:left-3"
      >
        {m.shell_skip_to_content()}
      </button>
      <ConsoleSidebar className="hidden lg:flex" collapsed={collapsed} />
      <div className="flex min-w-0 flex-1 flex-col">
        <Header collapsed={collapsed} toggle={toggle} pathname={pathname} />
        <div className="flex min-h-0 flex-1 sm:px-2 sm:pb-2 lg:pl-0">
          <div className="flex min-w-0 flex-1 bg-page shadow-panel sm:rounded-2xl">
            <main
              id={mainId}
              ref={main}
              tabIndex={-1}
              className="relative flex min-w-0 flex-1 flex-col overflow-y-auto overscroll-contain bg-page p-4 outline-none sm:rounded-2xl sm:p-6"
            >
              <Outlet />
            </main>
          </div>
        </div>
      </div>
    </div>
  );
}

function Header({
  collapsed,
  toggle,
  pathname,
}: {
  collapsed: boolean;
  toggle: () => void;
  pathname: string;
}) {
  const { theme, toggle: switchTheme } = useTheme();
  const fold = collapsed ? m.shell_expand_sidebar() : m.shell_collapse_sidebar();
  const dark = theme === "dark";
  return (
    <header className="flex h-header shrink-0 items-center gap-2 px-3 sm:pr-4 lg:pl-2">
      <MobileMenu />
      <Tooltip content={fold} side="bottom">
        <Button
          variant="ghost"
          size="icon"
          className="hidden lg:inline-flex"
          onClick={toggle}
          aria-label={fold}
          aria-keyshortcuts="Control+B Meta+B"
        >
          <svg viewBox="0 0 20 20" fill="none" stroke="currentColor" strokeWidth={1.5} aria-hidden>
            <rect x="2.75" y="3.75" width="14.5" height="12.5" rx="2.5" />
            <path d="M7.75 3.75v12.5" />
          </svg>
        </Button>
      </Tooltip>
      <span className="hidden h-5 w-px bg-border lg:block" aria-hidden />
      <Breadcrumb pathname={pathname} />
      <div className="ml-auto flex shrink-0 items-center gap-0.5">
        <ConsoleSearch />
        <Tooltip content={dark ? m.shell_theme_light() : m.shell_theme_dark()} side="bottom">
          <Button
            variant="ghost"
            size="icon"
            onClick={switchTheme}
            aria-label={dark ? m.shell_to_light() : m.shell_to_dark()}
          >
            {dark ? <SunIcon /> : <MoonIcon />}
          </Button>
        </Tooltip>
      </div>
    </header>
  );
}

function Breadcrumb({ pathname }: { pathname: string }) {
  const entry = entryOf(pathname);
  const { foundationId } = useParams({ strict: false });
  const { nameOf } = useDirectory();
  if (!entry) return null;
  const page = entry.item.label();
  return (
    <nav aria-label={m.console_breadcrumb()} className="min-w-0 px-1.5 text-sm">
      <ol className="flex min-w-0 items-center gap-1.5">
        {foundationId ? (
          <>
            <li className="shrink-0 text-muted-foreground max-sm:hidden">
              <Link
                to={entry.item.path}
                className="rounded-xs outline-none hover:text-foreground focus-visible:shadow-focus"
              >
                {page}
              </Link>
            </li>
            <ChevronRightIcon
              className="size-4 shrink-0 text-faint-foreground max-sm:hidden"
              aria-hidden
            />
            <li className="truncate font-medium" aria-current="page">
              {nameOf(foundationId)}
            </li>
          </>
        ) : (
          <li className="truncate font-medium" aria-current="page">
            {page}
          </li>
        )}
      </ol>
    </nav>
  );
}

function MobileMenu() {
  const [open, setOpen] = useState(false);
  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button variant="ghost" size="icon" className="lg:hidden" aria-label={m.shell_open_menu()}>
          <Bars3Icon />
        </Button>
      </SheetTrigger>
      <SheetContent
        side="start"
        aria-describedby={undefined}
        className="inset-y-0 right-auto left-0 max-h-none w-sidebar max-w-full rounded-none bg-canvas data-[state=closed]:slide-out-to-bottom-0! data-[state=closed]:slide-out-to-left-full data-[state=open]:slide-in-from-bottom-0! data-[state=open]:slide-in-from-left-full md:inset-y-0 md:left-0 md:w-sidebar"
      >
        <SheetTitle className="sr-only">{m.shell_menu()}</SheetTitle>
        <ConsoleSidebar className="w-full" onNavigate={() => setOpen(false)} />
      </SheetContent>
    </Sheet>
  );
}
