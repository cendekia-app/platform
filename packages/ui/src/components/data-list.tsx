import type { ReactNode } from "react";

import { cn } from "../lib/utils";
import { Avatar } from "./avatar";
import { Checkbox } from "./checkbox";
import { Tag } from "./tag";

/**
 * Labelled list: each value is named once in the column header, so rows carry values only and no "a · b · c"
 * sublines. One column is `main` (it holds the name and takes the free width); the others have fixed
 * widths, so values line up down the list. On a wide card they share the free width with it, so a value never sits a
 * screen away from its name. `hide` drops a column below a container width, label and cells together.
 */
export type DataColumn = {
  label: string;
  main?: boolean;
  /** Width class, e.g. 'w-24'. Ignored for the main column. */
  width?: string;
  align?: "left" | "right";
  /** Container query prefix below which the column hides, e.g. '@xl'. */
  hide?: "@md" | "@lg" | "@xl" | "@2xl" | "@3xl";
  /** Strong values (amounts, totals) read in the foreground colour; others are muted. */
  strong?: boolean;
};

export type DataRow = {
  key: string;
  cells: ReactNode[];
  tone?: "warning" | "danger";
  onClick?: () => void;
  focusKey?: string;
  /** No bulk action fits this row, so it has no checkbox. */
  unselectable?: boolean;
  /** Takes focus when it appears, for a list shown again after the record it opened. */
  focused?: boolean;
};

const focusRow = (row: HTMLButtonElement | null) => row?.focus();

const HIDE: Record<NonNullable<DataColumn["hide"]>, string> = {
  "@md": "hidden @md:flex",
  "@lg": "hidden @lg:flex",
  "@xl": "hidden @xl:flex",
  "@2xl": "hidden @2xl:flex",
  "@3xl": "hidden @3xl:flex",
};

/**
 * On a phone-width list the name must stay readable: below @sm only the main column and the one value that matters
 * (the strong column, else the last) stay; the rest follow the detail sheet.
 */
function phoneKeep(columns: DataColumn[]): number {
  const strong = columns.findIndex((c) => c.strong);
  if (strong >= 0) return strong;
  for (let i = columns.length - 1; i >= 0; i--) {
    if (!columns[i]?.main) return i;
  }
  return -1;
}

function colClass(c: DataColumn, narrowHide = false): string {
  return cn(
    "items-center",
    c.hide ? HIDE[c.hide] : narrowHide ? "hidden @sm:flex" : "flex",
    c.main ? "min-w-24 flex-1 @3xl:flex-[2]" : cn("shrink-0 @3xl:flex-1", c.width ?? "w-24"),
    c.align === "right" && "justify-end text-right",
  );
}

/** `selected` + `onSelect` add a checkbox column for bulk actions; the header box selects every shown row. */
export function DataList({
  columns,
  rows,
  empty,
  className,
  header = true,
  selected,
  onSelect,
}: {
  columns: DataColumn[];
  rows: DataRow[];
  empty?: ReactNode;
  className?: string;
  header?: boolean;
  selected?: Set<string>;
  onSelect?: (next: Set<string>) => void;
}) {
  const selectable = Boolean(selected && onSelect);
  const keep = phoneKeep(columns);
  const cls = (c: DataColumn, i: number) => colClass(c, !c.main && i !== keep);
  const choices = selectable ? rows.filter((r) => !r.unselectable) : [];
  const all = choices.length > 0 && choices.every((r) => selected?.has(r.key));
  const some = choices.some((r) => selected?.has(r.key));

  const toggle = (key: string) => {
    if (!selected || !onSelect) return;
    const next = new Set(selected);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    onSelect(next);
  };

  return (
    <div className={cn("@container flex flex-col", className)}>
      {header && (
        <div className="flex items-center gap-4 border-b px-4 py-2 text-xs font-medium text-muted-foreground">
          {selectable && (
            <Checkbox
              aria-label="Pilih semua"
              disabled={choices.length === 0}
              checked={all ? true : some ? "indeterminate" : false}
              onCheckedChange={(v) =>
                onSelect?.(v ? new Set(choices.map((r) => r.key)) : new Set())
              }
            />
          )}
          {columns.map((c, i) => (
            <span aria-hidden="true" key={c.label} className={cls(c, i)}>
              {c.label}
            </span>
          ))}
        </div>
      )}
      <ul className="flex flex-col p-1.5">
        {rows.map((r) => {
          const isSelected = Boolean(selectable && selected?.has(r.key));
          const rowCls = cn(
            "flex min-w-0 flex-1 items-center gap-4 rounded-lg px-2.5 py-2.5 text-left text-sm transition-colors hover:bg-subtle",
            r.onClick && "outline-none focus-visible:shadow-focus",
            isSelected && "bg-primary-soft/60",
            r.tone === "warning" && "bg-warning-soft/60 hover:bg-warning-soft",
            r.tone === "danger" && "bg-destructive-soft/60 hover:bg-destructive-soft",
          );
          const cells = columns.map((c, i) => (
            <span
              key={c.label}
              className={cn(
                cls(c, i),
                "gap-2.5 tabular",
                c.main || c.strong ? "font-medium text-foreground" : "text-muted-foreground",
              )}
            >
              {/* Screen readers hear the label with each value, since the header row is decorative. */}
              {!c.main && <span className="sr-only">{c.label}: </span>}
              {r.cells[i]}
            </span>
          ));

          return (
            <li key={r.key} className="flex items-center gap-2">
              {selectable && (
                <span className="pl-2.5">
                  <Checkbox
                    aria-label="Pilih baris"
                    className={r.unselectable ? "invisible" : undefined}
                    checked={isSelected}
                    onCheckedChange={() => toggle(r.key)}
                  />
                </span>
              )}
              {r.onClick ? (
                <button
                  ref={r.focused ? focusRow : undefined}
                  type="button"
                  onClick={r.onClick}
                  data-focus-key={r.focusKey}
                  className={rowCls}
                >
                  {cells}
                </button>
              ) : (
                <div data-focus-key={r.focusKey} className={rowCls}>
                  {cells}
                </div>
              )}
            </li>
          );
        })}
        {rows.length === 0 && empty && (
          <li className="px-4 py-10 text-center text-sm text-muted-foreground">{empty}</li>
        )}
      </ul>
    </div>
  );
}

const EMPTY_TAGS: ReactNode[] = [];

/** The main cell of a person row: illustrated avatar, name, and quiet tags (class, number) under it. */
export function NameCell({
  name,
  tags = EMPTY_TAGS,
  size = "md",
}: {
  name: string;
  tags?: ReactNode[];
  size?: "sm" | "md";
}) {
  return (
    <>
      <Avatar name={name} size={size} aria-hidden="true" />
      <span className="min-w-0">
        <span className="block truncate">{name}</span>
        {tags.length > 0 && (
          <span className="mt-0.5 flex gap-1">
            {tags.map((t, index) => (
              <Tag key={typeof t === "string" ? `${t}-${String(index)}` : String(index)}>{t}</Tag>
            ))}
          </span>
        )}
      </span>
    </>
  );
}
