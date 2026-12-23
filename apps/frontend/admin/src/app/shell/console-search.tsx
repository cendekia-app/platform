import { m } from "@cendekia/i18n/messages";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@cendekia/ui/components/command";
import { Dialog, DialogContent, DialogTitle } from "@cendekia/ui/components/dialog";
import { Kbd } from "@cendekia/ui/components/kbd";
import { BuildingLibraryIcon, MagnifyingGlassIcon } from "@heroicons/react/24/outline";
import { useFormatForDisplay, useHotkey } from "@tanstack/react-hotkeys";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { useDirectory } from "~/lib/directory";

import { navigation } from "../navigation";

/** Finds a page or a foundation by name from anywhere: the button in the header, or ⌘K / Ctrl+K. */
export function ConsoleSearch() {
  const [open, setOpen] = useState(false);
  const format = useFormatForDisplay();
  useHotkey("Mod+K", () => setOpen(true));
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <button
        type="button"
        onClick={() => setOpen(true)}
        aria-label={m.console_search()}
        aria-keyshortcuts="Control+K Meta+K"
        className="mr-1.5 flex h-9 items-center gap-2 rounded-lg px-2.5 text-sm text-faint-foreground transition-colors outline-none hover:text-muted-foreground focus-visible:ring-2 focus-visible:ring-ring sm:w-56 sm:bg-card sm:shadow-control xl:w-72 pointer-coarse:h-11"
      >
        <MagnifyingGlassIcon className="size-4 shrink-0" aria-hidden />
        <span className="hidden flex-1 truncate text-left sm:block">{m.console_search()}</span>
        <Kbd className="hidden sm:inline-flex pointer-coarse:hidden">{format("Mod+K")}</Kbd>
      </button>
      {open && <Results onDone={() => setOpen(false)} />}
    </Dialog>
  );
}

function Results({ onDone }: { onDone: () => void }) {
  const { foundations } = useDirectory();
  const navigate = useNavigate();
  return (
    <DialogContent aria-describedby={undefined} className="overflow-hidden p-0">
      <DialogTitle className="sr-only">{m.console_search()}</DialogTitle>
      <Command>
        <CommandInput placeholder={m.console_search()} />
        <CommandList className="max-h-96">
          <CommandEmpty>{m.search_select_none()}</CommandEmpty>
          <CommandGroup heading={m.console_pages()}>
            {navigation
              .flatMap((group) => [...group.items])
              .map(({ path, label, icon: Glyph }) => (
                <CommandItem
                  key={path}
                  value={label()}
                  onSelect={() => {
                    onDone();
                    void navigate({ to: path });
                  }}
                >
                  <Glyph aria-hidden className="size-4 text-faint-foreground" />
                  {label()}
                </CommandItem>
              ))}
          </CommandGroup>
          <CommandGroup heading={m.console_foundations()}>
            {foundations.map(({ id, name }) => (
              <CommandItem
                key={id}
                value={`${name} ${id}`}
                onSelect={() => {
                  onDone();
                  void navigate({ to: "/foundations/$foundationId", params: { foundationId: id } });
                }}
              >
                <BuildingLibraryIcon aria-hidden className="size-4 text-faint-foreground" />
                {name}
              </CommandItem>
            ))}
          </CommandGroup>
        </CommandList>
      </Command>
    </DialogContent>
  );
}
