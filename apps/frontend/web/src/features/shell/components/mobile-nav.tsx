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
import { useRef, useState } from "react";

import { Bars3Mini } from "./heroicons";
import { ShellSidebar } from "./shell-sidebar";

// Navigation opens left even on phones; other sheets keep their usual bottom entry.
const drawerClass = [
  "inset-y-0 right-auto left-0 max-h-none w-sidebar max-w-full rounded-none bg-canvas shadow-pop",
  // Sheet still emits its full bottom slide below md; zero its Y offset in this drawer only.
  "data-[state=closed]:slide-out-to-bottom-0! data-[state=closed]:slide-out-to-left-full data-[state=open]:slide-in-from-bottom-0! data-[state=open]:slide-in-from-left-full",
  "md:inset-y-0 md:left-0 md:w-sidebar md:data-[state=closed]:slide-out-to-left-full md:data-[state=open]:slide-in-from-left-full",
].join(" ");

/** Below 1024 px the sidebar opens on the left and closes when a page is picked. */
export function MobileNav() {
  const [open, setOpen] = useState(false);
  const closeRef = useRef<HTMLButtonElement>(null);
  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button variant="ghost" size="icon" className="lg:hidden" aria-label={m.shell_open_menu()}>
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
        <ShellSidebar className="w-full [&_h2]:pr-11" onNavigate={() => setOpen(false)} />
      </SheetContent>
    </Sheet>
  );
}
