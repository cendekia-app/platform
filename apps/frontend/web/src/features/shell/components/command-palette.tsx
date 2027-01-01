import { m } from "@cendekia/i18n/messages";
import { Dialog, DialogContent, DialogTitle } from "@cendekia/ui/components/dialog";
import { Kbd } from "@cendekia/ui/components/kbd";
import { detectPlatform, useFormatForDisplay, useHotkey } from "@tanstack/react-hotkeys";
import { type ComponentType, Suspense, useState } from "react";

import { FeatureBoundary } from "~/components/states/feature-boundary";
import { useRetryableLazy } from "~/components/states/use-retryable-lazy";

import { searchHint } from "../model/search-shortcut";
import { MagnifyingGlassMini } from "./heroicons";

type SearchProps = { onDone: () => void };
type LoadSearch = () => Promise<{ CommandSearch: ComponentType<SearchProps> }>;

const loadSearch: LoadSearch = () => import("./command-search");

/**
 * The search, loaded on first open. A load that fails shows its error inside the dialog with a retry that loads it
 * again; it never reaches the route's boundary, so the shell and what it holds, such as unconfirmed deposits, stay.
 */
export function SearchSlot({ load = loadSearch, ...props }: SearchProps & { load?: LoadSearch }) {
  const [Search, retry] = useRetryableLazy(() => load().then((module) => module.CommandSearch));
  return (
    <FeatureBoundary
      onRetry={retry}
      frame={(error) => (
        <DialogContent aria-describedby={undefined}>
          <DialogTitle className="sr-only">{m.shell_search_label()}</DialogTitle>
          <div className="p-5">{error}</div>
        </DialogContent>
      )}
    >
      <Suspense fallback={null}>
        <Search {...props} />
      </Suspense>
    </FeatureBoundary>
  );
}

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
        className="mr-1.5 flex h-9 items-center justify-center gap-2 rounded-lg px-2.5 text-sm text-faint-foreground transition-colors outline-none hover:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring sm:w-56 sm:bg-card sm:shadow-control xl:w-72 pointer-coarse:mr-0 pointer-coarse:h-11 pointer-coarse:min-w-11"
      >
        <MagnifyingGlassMini className="size-4 shrink-0" />
        <span className="hidden flex-1 truncate text-left sm:block">{m.shell_search()}</span>
        <Kbd className="hidden sm:inline-flex pointer-coarse:hidden">{format(hint.hotkey)}</Kbd>
      </button>
      {open && <SearchSlot onDone={() => setOpen(false)} />}
    </Dialog>
  );
}
