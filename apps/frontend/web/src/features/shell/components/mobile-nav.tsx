import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Sheet, SheetContent, SheetTitle, SheetTrigger } from "@cendekia/ui/components/sheet";
import { ListIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { ShellSidebar } from "./shell-sidebar";

/** Below 1024 px the sidebar opens as a sheet from the menu button and closes when a page is picked. */
export function MobileNav() {
  const [open, setOpen] = useState(false);
  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button variant="ghost" size="icon" className="lg:hidden" aria-label={m.shell_open_menu()}>
          <ListIcon aria-hidden />
        </Button>
      </SheetTrigger>
      <SheetContent
        side="start"
        aria-describedby={undefined}
        // Focus lands on the panel itself, so no rail tooltip opens before the person moves.
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          (event.currentTarget as HTMLElement).focus();
        }}
        className="h-11/12 bg-canvas md:h-auto md:w-sidebar"
      >
        <SheetTitle className="sr-only">{m.shell_menu()}</SheetTitle>
        <ShellSidebar className="w-full" onNavigate={() => setOpen(false)} />
      </SheetContent>
    </Sheet>
  );
}
