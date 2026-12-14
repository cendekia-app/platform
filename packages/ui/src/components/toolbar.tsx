import { m } from "@cendekia/i18n/messages";
import { MagnifyingGlassIcon, XMarkIcon } from "@heroicons/react/20/solid";
import type { ReactNode } from "react";

import { cn } from "../lib/utils";
import { Input } from "./input";
import { Segmented, type SegmentedOption } from "./segmented";

/**
 * Work-list toolbar: one search box, a status segment with counts, filter chips, and the list's own actions on the
 * right. Every control is 36 px so the row reads as one line on wide screens. On narrow ones nothing scrolls sideways
 * but the status segment: the search box takes its own full-width row and the filters and actions wrap under it.
 */
export function Toolbar<S extends string>({
  search,
  onSearch,
  placeholder = m.toolbar_search(),
  status,
  filters,
  actions,
  inset,
  className,
}: {
  search?: string;
  onSearch?: (value: string) => void;
  placeholder?: string;
  status?: { options: SegmentedOption<S>[]; value: S; onChange: (value: S) => void };
  filters?: ReactNode;
  actions?: ReactNode;
  /** Pads the toolbar for its place at the top of a card. */
  inset?: boolean;
  className?: string;
}) {
  // Views on the left, the tools that narrow the list grouped on the right, every control 36 px. Below @3xl the
  // tools come first and the views get their own scrollable row. Below @lg the search box fills a row of its own.
  // From @3xl the views keep their full width and the tools move to a second row, still on the right, when both do
  // not fit; filters and actions always wrap rather than push the card wider (Fariz, 11 Dec 2026: no toolbar overflow).
  return (
    <div className={cn("@container", inset && "px-4 pb-3 first:pt-4", className)}>
      <div className="flex flex-col gap-2 @3xl:flex-row @3xl:flex-wrap @3xl:items-center">
        {status && (
          <div className="order-2 -m-1 max-w-full min-w-0 scrollbar-none overflow-x-auto p-1 @3xl:order-none @3xl:shrink-0">
            <Segmented
              options={status.options}
              value={status.value}
              onChange={status.onChange}
              className="h-9"
            />
          </div>
        )}
        <div className="order-1 flex min-w-0 flex-wrap items-center gap-2 @3xl:order-none @3xl:ml-auto @3xl:justify-end">
          {onSearch && (
            <div className="relative min-w-0 basis-full @lg:flex-1 @lg:basis-48 @3xl:w-64 @3xl:flex-none @3xl:basis-auto">
              <MagnifyingGlassIcon
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint-foreground"
              />
              <Input
                aria-label={placeholder}
                placeholder={placeholder}
                value={search ?? ""}
                onChange={(e) => onSearch(e.target.value)}
                className="pr-9 pl-9"
              />
              {search ? (
                <button
                  type="button"
                  aria-label={m.toolbar_search_clear()}
                  onClick={() => onSearch("")}
                  className="absolute top-1/2 right-2.5 -translate-y-1/2 text-faint-foreground hover:text-foreground [&_svg]:size-4"
                >
                  <XMarkIcon />
                </button>
              ) : null}
            </div>
          )}
          {filters && (
            <div className="flex max-w-full min-w-0 flex-wrap items-center gap-2">{filters}</div>
          )}
          {actions && (
            <div className="ml-auto flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2">
              {actions}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

/** A filter that is on: shows its value and clears with one tap. Off filters are plain secondary buttons. */
export function FilterChip({
  label,
  value,
  onClear,
}: {
  label: string;
  value: ReactNode;
  onClear: () => void;
}) {
  return (
    <span className="inline-flex h-9 items-center gap-1.5 rounded-sm bg-primary-soft pr-1.5 pl-3 text-sm text-primary-ink">
      <span className="text-primary-ink/70">{label}</span>
      <span className="font-medium">{value}</span>
      <button
        type="button"
        aria-label={m.toolbar_filter_clear({ filter: label })}
        onClick={onClear}
        className="grid size-6 place-items-center rounded-sm hover:bg-primary/10 [&_svg]:size-3.5"
      >
        <XMarkIcon />
      </button>
    </span>
  );
}
