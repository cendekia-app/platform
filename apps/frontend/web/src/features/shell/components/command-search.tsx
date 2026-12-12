import { m } from "@cendekia/i18n/messages";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@cendekia/ui/components/command";
import { DialogContent, DialogTitle } from "@cendekia/ui/components/dialog";
import { useDebouncedValue } from "@tanstack/react-pacer";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";

import { useShell } from "../hooks/use-shell";
import { searchFeatures } from "../model/feature-search";

/** The palette's search and results; loaded on first open, so its code stays out of the first page load. */
export function CommandSearch({ onDone }: { onDone: () => void }) {
  const { navigation } = useShell();
  const navigate = useNavigate();
  const [query, setQuery] = useState("");
  // Matching waits for a pause in typing, so a slow phone does not redraw the list on every key.
  const [settled] = useDebouncedValue(query, { wait: 150 });
  const matches = searchFeatures(navigation ?? [], settled);

  return (
    <DialogContent size="lg" aria-describedby={undefined}>
      <DialogTitle className="sr-only">{m.shell_search_label()}</DialogTitle>
      <Command label={m.shell_search_label()} shouldFilter={false} loop>
        <CommandInput
          value={query}
          onValueChange={setQuery}
          placeholder={m.shell_search_placeholder()}
        />
        <CommandList>
          <CommandEmpty>{m.shell_search_empty()}</CommandEmpty>
          {matches.length > 0 && (
            <CommandGroup heading={m.shell_search_pages()}>
              {matches.map(({ route, label, system, icon: Glyph }) => (
                <CommandItem
                  key={route}
                  value={route}
                  onSelect={() => {
                    onDone();
                    void navigate({ to: route, search: true });
                  }}
                >
                  <Glyph aria-hidden />
                  <span className="min-w-0 flex-1 truncate">{label}</span>
                  <span className="text-xs text-muted-foreground">{system}</span>
                </CommandItem>
              ))}
            </CommandGroup>
          )}
        </CommandList>
      </Command>
    </DialogContent>
  );
}
