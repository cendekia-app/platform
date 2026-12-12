import { m } from "@cendekia/i18n/messages";
import { Dialog } from "@cendekia/ui/components/dialog";
import { Kbd } from "@cendekia/ui/components/kbd";
import { MagnifyingGlassIcon } from "@phosphor-icons/react";
import { useHotkey, useFormatForDisplay } from "@tanstack/react-hotkeys";
import { lazy, Suspense, useState } from "react";

const CommandSearch = lazy(() =>
  import("./command-search").then((module) => ({ default: module.CommandSearch })),
);

const shortcut = "Mod+K";

/**
 * Search in the header: opens with the button or ⌘K / Ctrl+K and finds the pages the person may open, by name or
 * system, without the mouse.
 */
export function CommandPalette() {
  const [open, setOpen] = useState(false);
  const format = useFormatForDisplay();
  useHotkey(shortcut, () => setOpen(true));

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label={m.shell_search()}
        aria-keyshortcuts="Control+K Meta+K"
        className="flex h-9 items-center gap-2 rounded-sm px-2.5 text-sm text-faint-foreground transition-control outline-none hover:text-muted-foreground focus-visible:outline-2 focus-visible:outline-ring sm:w-56 sm:bg-card sm:shadow-control xl:w-72"
      >
        <MagnifyingGlassIcon className="size-4 shrink-0" aria-hidden />
        <span className="hidden flex-1 truncate text-left sm:block">{m.shell_search()}</span>
        <Kbd className="hidden sm:inline-flex">{format(shortcut)}</Kbd>
      </button>
      {open && (
        <Suspense fallback={null}>
          <CommandSearch onDone={() => setOpen(false)} />
        </Suspense>
      )}
    </Dialog>
  );
}
