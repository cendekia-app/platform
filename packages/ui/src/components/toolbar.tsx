import { m } from "@cendekia/i18n/messages";
import { MagnifyingGlassIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { type MouseEvent, type ReactNode, useId, useRef } from "react";

import { cn } from "../lib/utils";
import { Input } from "./input";
import { Segmented, type SegmentedOption } from "./segmented";

type ToolbarStatus<T extends string> = {
  value: T;
  onChange: (value: T) => void;
  options: SegmentedOption<T>[];
  label?: string;
};

/**
 * Work-list toolbar: optional segmented status tabs on the left, with search and filters on the right; without
 * tabs, search and filters start on the left. Actions sit on the right. Every control is 36 px so the row reads as one line on wide screens. On narrow ones the search box takes its
 * own full-width row and the filters and actions wrap under it, and the actions share the full width.
 */
export function Toolbar<T extends string = string>({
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
  status?: ToolbarStatus<T>;
  filters?: ReactNode;
  actions?: ReactNode;
  /** Pads the toolbar for its place at the top of a card and rules it off from the list. */
  inset?: boolean;
  className?: string;
}) {
  const searchId = useId();
  const searchInput = useRef<HTMLInputElement>(null);
  // Every control is 36 px. Below @lg the
  // search box fills a row of its own; filters and actions wrap to keep the card within its available width.
  return (
    <div className={cn("@container", inset && "border-b px-4 pb-3 first:pt-4", className)}>
      <div className="flex flex-col gap-2 @3xl:flex-row @3xl:flex-wrap @3xl:items-center">
        {status && (
          <Segmented
            value={status.value}
            onChange={status.onChange}
            options={status.options}
            label={status.label}
          />
        )}
        <div
          className={cn(
            "order-1 flex min-w-0 flex-wrap items-center gap-2 @3xl:order-none",
            status ? "@3xl:ml-auto @3xl:justify-end" : "@3xl:flex-1",
          )}
        >
          {onSearch && (
            <div className="min-w-0 basis-full @lg:flex-1 @lg:basis-48 @3xl:w-64 @3xl:flex-none @3xl:basis-auto">
              <label
                htmlFor={searchId}
                className="sr-only text-sm font-medium wrap-anywhere text-foreground @max-xs:not-sr-only @max-xs:mb-1.5 @max-xs:block"
              >
                {placeholder}
              </label>
              <div className="relative">
                <MagnifyingGlassIcon
                  aria-hidden
                  className="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-faint-foreground @max-xs:hidden"
                />
                <Input
                  id={searchId}
                  ref={searchInput}
                  placeholder={placeholder}
                  value={search ?? ""}
                  onChange={(e) => onSearch(e.target.value)}
                  className={cn(
                    "ps-9 pe-9 @max-xs:ps-3 @max-xs:placeholder:text-transparent",
                    !search && "@max-xs:pe-3",
                  )}
                />
                {search ? (
                  <button
                    type="button"
                    aria-label={m.toolbar_search_clear()}
                    onClick={(event) => {
                      onSearch("");
                      // Keyboard/AT activation removes this focused button. Do not reopen touch input.
                      if (event.detail === 0) searchInput.current?.focus({ preventScroll: true });
                    }}
                    className="absolute end-2.5 top-1/2 -translate-y-1/2 text-faint-foreground hover:text-foreground [&_svg]:size-4"
                  >
                    <XMarkIcon />
                  </button>
                ) : null}
              </div>
            </div>
          )}
          {filters && (
            <div className="flex max-w-full min-w-0 flex-wrap items-center gap-2 *:data-[slot=select-trigger]:grow @max-lg:w-full @lg:*:data-[slot=select-trigger]:grow-0">
              {filters}
            </div>
          )}
          {actions && (
            <div className="ml-auto flex max-w-full shrink-0 flex-wrap items-center justify-end gap-2 @max-lg:w-full @max-lg:*:data-[slot=button]:grow">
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
  onClear: (event: MouseEvent<HTMLButtonElement>) => void;
}) {
  return (
    <span className="inline-grid min-h-9 max-w-full grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-x-1.5 rounded-sm bg-primary-soft py-1.5 ps-3 pe-1.5 text-sm wrap-anywhere text-primary-ink @max-xs:grid-cols-[minmax(0,1fr)_auto] @max-xs:ps-1.5">
      <span>{label}</span>
      <span className="font-medium @max-xs:col-span-2 @max-xs:row-start-2">{value}</span>
      <button
        type="button"
        aria-label={m.toolbar_filter_clear({ filter: label })}
        onClick={onClear}
        className="grid size-6 place-items-center rounded-sm hover:bg-primary/10 @max-xs:col-start-2 @max-xs:row-start-1 [&_svg]:size-3.5"
      >
        <XMarkIcon />
      </button>
    </span>
  );
}
