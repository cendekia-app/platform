import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@cendekia/ui/components/command";
import { DialogContent, DialogTitle } from "@cendekia/ui/components/dialog";
import { Kbd } from "@cendekia/ui/components/kbd";
import { XCircleIcon } from "@phosphor-icons/react";
import { useDebouncedValue } from "@tanstack/react-pacer";
import { useNavigate } from "@tanstack/react-router";
import { useRef, useState } from "react";

import { usePageDestination } from "~/hooks";

import { useShell } from "../hooks/use-shell";
import { matchesQuery, searchFeatures } from "../model/feature-search";
import { ArrowRightMini, MoonOutline, SparklesOutline } from "./heroicons";

function MatchStatus({ query, filter, count }: { query: string; filter: string; count: number }) {
  const noMatches = query.trim() !== "" && query === filter && count === 0;
  return <output className="sr-only">{noMatches ? m.shell_search_empty() : null}</output>;
}

/** The palette's search and results; loaded on first open, so its code stays out of the first page load. */
export function CommandSearch({ onDone }: { onDone: () => void }) {
  const { navigation, home } = useShell();
  const navigate = useNavigate();
  const destination = usePageDestination();
  const [query, setQuery] = useState("");
  const input = useRef<HTMLInputElement>(null);
  // Matching waits for a pause in typing, so a slow phone does not redraw the list on every key.
  const [settled] = useDebouncedValue(query, { wait: 150 });
  // Clearing restores the full list without waiting for the typing debounce.
  const filter = query === "" ? "" : settled;
  // Beranda's pages first, then every system's, as the prototype's menu lists them.
  const matches = searchFeatures(
    [{ label: m.nav_home, groups: home }, ...(navigation ?? [])],
    filter,
  );
  const commands = useCommands(filter);

  return (
    <DialogContent size="lg" aria-describedby={undefined}>
      <DialogTitle className="sr-only">{m.shell_search_label()}</DialogTitle>
      <div className="px-5 py-4">
        <Command label={m.shell_search_label()} shouldFilter={false} loop>
          <CommandInput
            ref={input}
            value={query}
            onValueChange={setQuery}
            placeholder={m.shell_search_placeholder()}
          >
            {query && (
              <Button
                type="button"
                size="icon-sm"
                variant="ghost"
                aria-label={m.toolbar_search_clear()}
                className="shrink-0 pointer-coarse:size-11"
                onKeyDown={(event) => {
                  // Let the native button click run without cmdk selecting the highlighted match.
                  if (event.key === "Enter") event.stopPropagation();
                }}
                onClick={() => {
                  setQuery("");
                  input.current?.focus();
                }}
              >
                <XCircleIcon aria-hidden />
              </Button>
            )}
            <Kbd>Esc</Kbd>
          </CommandInput>
          <CommandList>
            <CommandEmpty aria-hidden>{m.shell_search_empty()}</CommandEmpty>
            {matches.length > 0 && (
              <CommandGroup heading={m.shell_search_pages()}>
                {matches.map(({ route, label, system, group, icon: Glyph }) => (
                  <CommandItem
                    key={route}
                    value={route}
                    keywords={[system]}
                    aria-label={group ? `${label} ${group}` : undefined}
                    className={group ? "h-auto min-h-9 py-1.5" : undefined}
                    onSelect={() => {
                      onDone();
                      void navigate(destination(route));
                    }}
                  >
                    <Glyph aria-hidden />
                    {group ? (
                      <span className="min-w-0">
                        <span className="block">{label}</span>
                        <span className="block text-muted-foreground">{group}</span>
                      </span>
                    ) : (
                      label
                    )}
                    <ArrowRightMini className="ml-auto opacity-0 in-data-[selected=true]:opacity-100" />
                  </CommandItem>
                ))}
              </CommandGroup>
            )}
            {commands.length > 0 && (
              <CommandGroup heading={m.shell_commands()}>
                {commands.map((c) => (
                  <CommandItem
                    key={c.id}
                    value={c.id}
                    onSelect={() => {
                      onDone();
                      c.run();
                    }}
                  >
                    {c.icon}
                    {c.label}
                  </CommandItem>
                ))}
              </CommandGroup>
            )}
          </CommandList>
          <MatchStatus query={query} filter={filter} count={matches.length + commands.length} />
          <div className="flex items-center gap-3 border-t bg-subtle px-4 py-2 text-xs text-muted-foreground">
            <span className="flex items-center gap-1">
              <Kbd>↑</Kbd>
              <Kbd>↓</Kbd> {m.shell_search_pick()}
            </span>
            <span className="flex items-center gap-1">
              <Kbd>↵</Kbd> {m.shell_search_open()}
            </span>
          </div>
        </Command>
      </div>
    </DialogContent>
  );
}

function useCommands(filter: string) {
  const { theme, setAssistantOpen } = useShell();
  const dark = theme.theme === "dark";
  return [
    {
      id: "assistant",
      label: m.shell_assistant(),
      icon: <SparklesOutline />,
      run: () => setAssistantOpen(true),
    },
    {
      id: "theme",
      label: dark ? m.shell_theme_light() : m.shell_theme_dark(),
      icon: <MoonOutline />,
      run: theme.toggle,
    },
  ].filter((c) => matchesQuery(c.label, filter));
}
