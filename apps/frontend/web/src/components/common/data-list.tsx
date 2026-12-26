import { Avatar } from "@cendekia/ui/components/avatar";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Tag } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

/**
 * Labelled list: each value is named once in the column header, so rows carry values only. One column
 * is `main` (it takes the free width); the others have fixed widths so values align down the list.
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
};

const HIDE: Record<NonNullable<DataColumn["hide"]>, string> = {
  "@md": "hidden @md:flex",
  "@lg": "hidden @lg:flex",
  "@xl": "hidden @xl:flex",
  "@2xl": "hidden @2xl:flex",
  "@3xl": "hidden @3xl:flex",
};

function phoneKeep(columns: DataColumn[]) {
  const strong = columns.findIndex((c) => c.strong);
  if (strong >= 0) return strong;
  for (let i = columns.length - 1; i >= 0; i--) {
    if (!columns[i]!.main) return i;
  }
  return -1;
}

function colClass(c: DataColumn, narrowHide = false) {
  return cn(
    "items-center",
    c.hide ? HIDE[c.hide] : narrowHide ? "hidden @sm:flex" : "flex",
    c.main ? "min-w-24 flex-1" : cn("shrink-0", c.width ?? "w-24"),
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
  const selectable = !!(selected && onSelect);
  const keep = phoneKeep(columns);
  const cls = (c: DataColumn, i: number) => colClass(c, !c.main && i !== keep);
  const all = selectable && rows.length > 0 && rows.every((r) => selected.has(r.key));
  const some = selectable && rows.some((r) => selected.has(r.key));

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
              checked={all ? true : some ? "indeterminate" : false}
              onCheckedChange={(v) => onSelect(v ? new Set(rows.map((r) => r.key)) : new Set())}
            />
          )}
          {columns.map((c, i) => (
            <span aria-hidden key={c.label} className={cls(c, i)}>
              {c.label}
            </span>
          ))}
        </div>
      )}
      <ul className="flex flex-col p-1.5">
        {rows.map((r) => {
          const Inner = r.onClick ? "button" : "div";
          return (
            <li key={r.key} className="flex items-center gap-2">
              {selectable && (
                <span className="pl-2.5">
                  <Checkbox
                    aria-label="Pilih baris"
                    checked={selected.has(r.key)}
                    onCheckedChange={() => toggle(r.key)}
                  />
                </span>
              )}
              <Inner
                {...(r.onClick ? { type: "button" as const, onClick: r.onClick } : {})}
                data-focus-key={r.focusKey}
                className={cn(
                  "flex min-w-0 flex-1 items-center gap-4 rounded-lg px-2.5 py-2.5 text-left text-sm transition-colors",
                  r.onClick
                    ? "outline-none hover:bg-subtle focus-visible:shadow-focus"
                    : "hover:bg-subtle",
                  selectable && selected.has(r.key) && "bg-primary-soft/60",
                  r.tone === "warning" && "bg-warning-soft/60 hover:bg-warning-soft",
                  r.tone === "danger" && "bg-destructive-soft/60 hover:bg-destructive-soft",
                )}
              >
                {columns.map((c, i) => (
                  <span
                    key={c.label}
                    className={cn(
                      cls(c, i),
                      "gap-2.5 tabular",
                      c.main || c.strong ? "font-medium text-foreground" : "text-muted-foreground",
                    )}
                  >
                    {!c.main && <span className="sr-only">{c.label}: </span>}
                    {r.cells[i]}
                  </span>
                ))}
              </Inner>
            </li>
          );
        })}
        {!rows.length && empty && (
          <li className="px-4 py-10 text-center text-sm text-muted-foreground">{empty}</li>
        )}
      </ul>
    </div>
  );
}

const EMPTY_TAGS: ReactNode[] = [];

/** The main cell of a person row: avatar, name, and quiet tags (class, number) under it. */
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
      <Avatar name={name} size={size} />
      <span className="min-w-0">
        <span className="block truncate">{name}</span>
        {tags.length > 0 && (
          <span className="mt-0.5 flex flex-wrap gap-1">
            {tags.map((t, i) => (
              <Tag key={typeof t === "string" || typeof t === "number" ? String(t) : i}>{t}</Tag>
            ))}
          </span>
        )}
      </span>
    </>
  );
}
