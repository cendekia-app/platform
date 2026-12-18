import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@cendekia/ui/components/sheet";
import { XIcon } from "@phosphor-icons/react";
import { useCallback, useEffect, useRef, useState } from "react";

import { desktopSidebarQuery } from "../model/sidebar-presentation";
import { Bars3Mini } from "./heroicons";
import { ShellSidebar } from "./shell-sidebar";

// Navigation opens left even on phones; other sheets keep their usual bottom entry.
const drawerClass = [
  "inset-y-0 right-auto left-0 max-h-none w-sidebar max-w-full rounded-none bg-canvas shadow-pop",
  // Sheet still emits its full bottom slide below md; zero its Y offset in this drawer only.
  "data-[state=closed]:slide-out-to-bottom-0! data-[state=closed]:slide-out-to-left-full data-[state=open]:slide-in-from-bottom-0! data-[state=open]:slide-in-from-left-full",
  "md:inset-y-0 md:left-0 md:w-sidebar md:data-[state=closed]:slide-out-to-left-full md:data-[state=open]:slide-in-from-left-full",
].join(" ");

const desktopSidebar = "[data-desktop-sidebar]";
const desktopNavigation = `${desktopSidebar}, [data-desktop-sidebar-toggle]`;

function focusDesktopDestination(href: string | null) {
  const links = document.querySelectorAll<HTMLAnchorElement>(`${desktopSidebar} a[href]`);
  const equivalent = href
    ? [...links].find((link) => link.getAttribute("href") === href && link.getClientRects().length)
    : undefined;
  if (equivalent) {
    equivalent.focus({ preventScroll: true });
    if (document.activeElement === equivalent) {
      equivalent.scrollIntoView({ block: "nearest" });
      return;
    }
  }

  const main = document.getElementById("main-content");
  const heading = main?.querySelector<HTMLElement>("h1");
  if (heading) {
    if (!heading.hasAttribute("tabindex")) heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
    if (document.activeElement === heading) {
      heading.scrollIntoView({ block: "nearest" });
      return;
    }
  }
  main?.focus({ preventScroll: true });
}

/** Below 1024 px the sidebar opens on the left and closes when a page is picked. */
export function MobileNav() {
  const [open, setOpen] = useState(false);
  const drawerOpen = useRef(false);
  // Resize callbacks use the latest intent without resubscribing while a drawer opens or closes.
  const setDrawerOpen = useCallback((next: boolean) => {
    drawerOpen.current = next;
    setOpen(next);
  }, []);
  const closeRef = useRef<HTMLButtonElement>(null);
  const openerRef = useRef<HTMLButtonElement>(null);
  const lastDesktopFocus = useRef(false);
  const breakpointClose = useRef<{ href: string | null } | null>(null);

  useEffect(() => {
    const media = window.matchMedia?.(desktopSidebarQuery);
    if (!media) return undefined;
    const trackFocus = (event: FocusEvent) => {
      lastDesktopFocus.current =
        event.target instanceof Element && event.target.closest(desktopNavigation) !== null;
    };
    const clearFocus = () => {
      lastDesktopFocus.current = false;
    };
    const clearOnOutsidePress = (event: PointerEvent) => {
      if (!(event.target instanceof Element && event.target.closest(desktopNavigation)))
        clearFocus();
    };
    let desktop = media.matches;
    const resize = () => {
      if (desktop === media.matches) return;
      desktop = media.matches;
      const active = document.activeElement;
      if (desktop) {
        if (drawerOpen.current) {
          breakpointClose.current = {
            href: active?.closest("a[href]")?.getAttribute("href") ?? null,
          };
          setDrawerOpen(false);
        }
      } else {
        // CSS can already have moved focus to the body when the desktop rail becomes hidden.
        if (
          active?.closest(desktopNavigation) ||
          (active === document.body && lastDesktopFocus.current)
        ) {
          openerRef.current?.focus({ preventScroll: true });
        }
        clearFocus();
      }
    };
    document.addEventListener("focusin", trackFocus);
    document.addEventListener("pointerdown", clearOnOutsidePress, true);
    window.addEventListener("blur", clearFocus);
    media.addEventListener("change", resize);
    return () => {
      document.removeEventListener("focusin", trackFocus);
      document.removeEventListener("pointerdown", clearOnOutsidePress, true);
      window.removeEventListener("blur", clearFocus);
      media.removeEventListener("change", resize);
    };
  }, [setDrawerOpen]);

  const restoreBreakpointFocus = (event: Event) => {
    const target = breakpointClose.current;
    if (!target) return;
    breakpointClose.current = null;
    event.preventDefault();
    // Radix runs this after removing the trap. Never override focus the reader already moved.
    if (document.activeElement !== document.body) return;
    if (window.matchMedia?.(desktopSidebarQuery).matches) focusDesktopDestination(target.href);
    else openerRef.current?.focus({ preventScroll: true });
  };

  return (
    <Sheet
      open={open}
      onOpenChange={(next) => {
        if (!next || !window.matchMedia?.(desktopSidebarQuery).matches) setDrawerOpen(next);
      }}
    >
      <SheetTrigger asChild>
        <Button
          ref={openerRef}
          variant="ghost"
          size="icon"
          className="lg:hidden"
          data-mobile-nav-opener=""
          aria-label={m.shell_open_menu()}
        >
          <Bars3Mini />
        </Button>
      </SheetTrigger>
      <SheetContent
        side="start"
        aria-describedby={undefined}
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          closeRef.current?.focus();
        }}
        onCloseAutoFocus={restoreBreakpointFocus}
        className={drawerClass}
      >
        <SheetTitle className="sr-only">{m.shell_menu()}</SheetTitle>
        <SheetClose asChild>
          <Button
            ref={closeRef}
            variant="ghost"
            size="icon"
            className="absolute top-2.5 right-2 z-10 size-11 pointer-coarse:after:top-0 pointer-coarse:after:h-full pointer-coarse:after:translate-y-0"
            aria-label={m.shell_close_menu()}
          >
            <XIcon aria-hidden />
          </Button>
        </SheetClose>
        <ShellSidebar className="w-full [&_h2]:pr-11" onNavigate={() => setDrawerOpen(false)} />
      </SheetContent>
    </Sheet>
  );
}
