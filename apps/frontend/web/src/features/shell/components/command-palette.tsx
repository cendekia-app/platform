import { m } from "@cendekia/i18n/messages";
import { Dialog } from "@cendekia/ui/components/dialog";
import { Kbd } from "@cendekia/ui/components/kbd";
import { detectPlatform, useFormatForDisplay, useHotkey } from "@tanstack/react-hotkeys";
import { lazy, Suspense, useState } from "react";

import { searchHint } from "../model/search-shortcut";
import { MagnifyingGlassMini } from "./heroicons";

const CommandSearch = lazy(() =>
  import("./command-search").then((module) => ({ default: module.CommandSearch })),
);

/**
 * Search in the header: opens with the button, "/" or ⌘K / Ctrl+K, and finds the pages the person may open and the
 * shell's commands without the mouse. The hint follows the device: ⌘K on Apple, "/" elsewhere, none on touch screens.
 */
export function CommandPalette() {
  const [open, setOpen] = useState(false);
  const format = useFormatForDisplay();
  const hint = searchHint(detectPlatform());
  useHotkey("Mod+K", () => setOpen(true));
  useHotkey("/", () => setOpen(true));

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label={m.shell_search()}
        aria-keyshortcuts={hint.aria}
        className="mr-1.5 flex h-9 items-center gap-2 rounded-lg px-2.5 text-sm text-faint-foreground transition-colors outline-none hover:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring sm:w-56 sm:bg-card sm:shadow-control xl:w-72"
      >
        <MagnifyingGlassMini className="size-4 shrink-0" />
        <span className="hidden flex-1 truncate text-left sm:block">{m.shell_search()}</span>
        <Kbd className="hidden sm:inline-flex pointer-coarse:hidden">{format(hint.hotkey)}</Kbd>
      </button>
      {open && (
        <Suspense fallback={null}>
          <CommandSearch onDone={() => setOpen(false)} />
        </Suspense>
      )}
    </Dialog>
  );
}
