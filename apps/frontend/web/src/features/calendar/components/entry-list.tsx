import { cn } from "@cendekia/ui/lib/utils";
import { CaretRightIcon } from "@phosphor-icons/react";

import { kindName, spanText, type Entry } from "../model/school-calendar";
import { kindLook } from "./entry-kind";

/** The same entries in words. A line that can be changed here opens its form. */
export function EntryList({
  entries,
  onOpen,
}: {
  entries: readonly Entry[];
  /** Left out for someone who only reads. */
  onOpen?: (entry: Entry) => void;
}) {
  return (
    <ul className="divide-y divide-border">
      {entries.map((entry) => (
        <li key={entry.key}>
          {onOpen && entry.event ? (
            <button
              type="button"
              onClick={() => onOpen(entry)}
              className="flex w-full items-center gap-2 px-4 py-3 text-left transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus"
            >
              <Line entry={entry} />
              <CaretRightIcon aria-hidden className="size-4 shrink-0 text-faint-foreground" />
            </button>
          ) : (
            <div className="flex px-4 py-3">
              <Line entry={entry} />
            </div>
          )}
        </li>
      ))}
    </ul>
  );
}

function Line({ entry }: { entry: Entry }) {
  return (
    <span className="flex min-w-0 flex-1 flex-col gap-0.5 wrap-anywhere">
      <span className="font-medium">{entry.title}</span>
      <span className="text-sm text-muted-foreground tabular">{spanText(entry)}</span>
      {entry.note && <span className="text-sm text-muted-foreground">{entry.note}</span>}
      {entry.event && (
        <span className="mt-0.5 flex items-center gap-1.5 text-sm">
          <span aria-hidden className={cn("size-1.5 rounded-full", kindLook[entry.kind].dot)} />
          {kindName[entry.kind]()}
        </span>
      )}
    </span>
  );
}
