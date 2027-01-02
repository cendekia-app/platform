import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Input } from "@cendekia/ui/components/input";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import {
  Menu,
  MenuCheckboxItem,
  MenuContent,
  MenuItem,
  MenuLabel,
  MenuRadioGroup,
  MenuRadioItem,
  MenuSeparator,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowDownIcon,
  ArrowUpIcon,
  ArrowsUpDownIcon,
  EllipsisHorizontalIcon,
  PencilIcon,
} from "@heroicons/react/16/solid";
import { AdjustmentsHorizontalIcon } from "@heroicons/react/20/solid";
import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";

import {
  applyRules,
  loadPrefs,
  nextSort,
  savePrefs,
  sortRows,
  summarize,
  type CellValue,
  type Density,
  type FilterField,
  type FilterRule,
  type GridPrefs,
  type Sort,
  type Summary,
} from "./data-grid-model";
import { Pagination } from "./pagination";

/**
 * Data grid for work lists that people edit and analyse: sortable headers (aria-sort), a column and density menu kept
 * per list on this device, inline edit on chosen cells, a row menu, selection for bulk actions, a summary footer and
 * pagination. State lives in `useGrid`, so the toolbar, the filter builder and the export menu ("Tampilan ini") all
 * read the same filtered, sorted rows. A page holds at most `pageSize` rows, so a list of thousands keeps the DOM small.
 */
export type GridColumn<T> = {
  id: string;
  label: string;
  value: (row: T) => CellValue;
  render?: (row: T) => ReactNode;
  /** Takes the free width and holds the row's name. */
  main?: boolean;
  /** Width class for fixed columns, e.g. 'w-28'. */
  width?: string;
  align?: "right";
  strong?: boolean;
  sortable?: boolean;
  defaultHidden?: boolean;
  edit?: {
    kind: "text" | "number";
    validate?: (value: string, row: T) => string | null;
    onSave: (row: T, value: string) => void;
  };
  summary?: { kind: Summary; format?: (n: number) => string };
};

export type Grid<T> = {
  columns: GridColumn<T>[];
  visible: GridColumn<T>[];
  /** Every row after search and filters, sorted: what "Tampilan ini" exports. */
  view: T[];
  pageRows: T[];
  total: number;
  sort: Sort;
  setSort: (s: Sort) => void;
  page: number;
  pages: number;
  setPage: (p: number) => void;
  prefs: GridPrefs;
  setPrefs: (p: GridPrefs) => void;
  filtered: boolean;
};

const defaultPrefs = <T,>(columns: GridColumn<T>[]): GridPrefs => ({
  hidden: columns.filter((c) => c.defaultHidden).map((c) => c.id),
  density: "comfortable",
});

export function useGrid<T>({
  rows,
  columns,
  storageKey,
  pageSize = 25,
  search = "",
  searchIn,
  rules = [],
  fields = [],
  initialSort = null,
}: {
  rows: T[];
  columns: GridColumn<T>[];
  storageKey?: string;
  pageSize?: number;
  search?: string;
  /** Column ids the search box looks in; defaults to the main column. */
  searchIn?: string[];
  rules?: FilterRule[];
  fields?: FilterField[];
  initialSort?: Sort;
}): Grid<T> {
  const [sort, setSort] = useState<Sort>(initialSort);
  const [page, setPage] = useState(1);
  const [prefs, setPrefsState] = useState<GridPrefs>(() =>
    loadPrefs(storageKey, defaultPrefs(columns)),
  );
  const setPrefs = (p: GridPrefs) => {
    setPrefsState(p);
    savePrefs(storageKey, p);
  };
  const view = useMemo(() => {
    const byId = new Map(columns.map((c) => [c.id, c]));
    const value = (row: T, id: string) => byId.get(id)?.value(row);
    const lookIn = searchIn ?? columns.filter((c) => c.main).map((c) => c.id);
    const q = search.trim().toLocaleLowerCase("id-ID");
    const searched = q
      ? rows.filter((r) =>
          lookIn.some((id) =>
            String(value(r, id) ?? "")
              .toLocaleLowerCase("id-ID")
              .includes(q),
          ),
        )
      : rows;
    return sortRows(applyRules(searched, rules, fields, value), sort, value);
  }, [rows, columns, search, searchIn, rules, fields, sort]);
  // A new search or filter starts again from the first page (React's "adjust state on a prop change" pattern).
  const query = JSON.stringify([search, rules]);
  const [lastQuery, setLastQuery] = useState(query);
  if (query !== lastQuery) {
    setLastQuery(query);
    setPage(1);
  }
  const pages = Math.max(1, Math.ceil(view.length / pageSize));
  const current = Math.min(page, pages);
  return {
    columns,
    visible: columns.filter((c) => !prefs.hidden.includes(c.id)),
    view,
    pageRows: view.slice((current - 1) * pageSize, current * pageSize),
    total: rows.length,
    sort,
    setSort: (s) => {
      setSort(s);
      setPage(1);
    },
    page: current,
    pages,
    setPage,
    prefs,
    setPrefs,
    filtered: search.trim() !== "" || rules.length > 0,
  };
}

/** "Tampilan" menu: which columns show and how dense the rows are. The main column always shows. */
export function GridViewMenu<T>({ grid }: { grid: Grid<T> }) {
  const { prefs, setPrefs } = grid;
  const toggle = (id: string, on: boolean) =>
    setPrefs({
      ...prefs,
      hidden: on ? prefs.hidden.filter((h) => h !== id) : [...prefs.hidden, id],
    });
  const densities = [
    ["comfortable", m.kit_grid_density_comfortable()],
    ["compact", m.kit_grid_density_compact()],
  ] as const;
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button aria-label={m.kit_grid_view()}>
          <AdjustmentsHorizontalIcon />
          <span className="@max-lg:sr-only">{m.kit_grid_view()}</span>
        </Button>
      </MenuTrigger>
      <MenuContent
        align="end"
        className="w-60 max-w-(--radix-dropdown-menu-content-available-width) min-w-0"
      >
        <MenuLabel>{m.kit_grid_columns()}</MenuLabel>
        {grid.columns
          .filter((c) => !c.main)
          .map((c) => (
            <MenuCheckboxItem
              key={c.id}
              checked={!prefs.hidden.includes(c.id)}
              onCheckedChange={(on) => toggle(c.id, on)}
            >
              {c.label}
            </MenuCheckboxItem>
          ))}
        <MenuSeparator />
        <MenuLabel>{m.kit_grid_density()}</MenuLabel>
        <MenuRadioGroup
          value={prefs.density}
          onValueChange={(v) => setPrefs({ ...prefs, density: v as Density })}
        >
          {densities.map(([v, label]) => (
            <MenuRadioItem key={v} value={v}>
              {label}
            </MenuRadioItem>
          ))}
        </MenuRadioGroup>
        <MenuSeparator />
        <MenuItem onSelect={() => setPrefs(defaultPrefs(grid.columns))}>
          {m.kit_grid_reset()}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}

function SortIcon({ dir }: { dir?: "asc" | "desc" }) {
  if (dir === "asc") return <ArrowUpIcon className="size-3.5 text-foreground" />;
  if (dir === "desc") return <ArrowDownIcon className="size-3.5 text-foreground" />;
  return (
    <ArrowsUpDownIcon className="size-3.5 opacity-0 transition-opacity group-hover:opacity-60" />
  );
}

/** A cell that edits in place: click or Enter opens the field, Enter or leaving saves, Escape cancels. */
function EditCell<T>({
  row,
  column,
  children,
}: {
  row: T;
  column: GridColumn<T>;
  children: ReactNode;
}) {
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState("");
  const [error, setError] = useState<string | null>(null);
  const ref = useRef<HTMLInputElement>(null);
  const edit = column.edit!;
  const shown = String(column.value(row) ?? "");
  const open = () => {
    setDraft(shown);
    setError(null);
    setEditing(true);
  };
  useEffect(() => {
    if (editing) ref.current?.select();
  }, [editing]);
  const commit = () => {
    const problem = edit.validate?.(draft, row) ?? null;
    if (problem) {
      setError(problem);
      return;
    }
    if (draft !== shown) edit.onSave(row, draft);
    setEditing(false);
  };
  if (!editing) {
    return (
      <button
        type="button"
        onClick={(e) => {
          e.stopPropagation();
          open();
        }}
        aria-label={m.kit_grid_edit({ column: column.label })}
        className={cn(
          "group/edit -mx-1.5 flex min-w-0 items-center gap-1.5 rounded-sm px-1.5 py-0.5 outline-none hover:bg-muted focus-visible:shadow-focus",
          column.align === "right" && "ml-auto flex-row-reverse",
        )}
      >
        <span className="truncate">{children}</span>
        <PencilIcon className="size-3 shrink-0 text-faint-foreground opacity-0 transition-opacity group-hover/edit:opacity-100 group-focus-visible/edit:opacity-100" />
      </button>
    );
  }
  const errorId = `${column.id}-err`;
  return (
    <div
      className="relative"
      onClick={(e) => e.stopPropagation()}
      onKeyDown={(e) => e.stopPropagation()}
      role="presentation"
    >
      <Input
        ref={ref}
        aria-label={column.label}
        value={draft}
        inputMode={edit.kind === "number" ? "decimal" : undefined}
        className={cn(edit.kind === "number" && "text-right tabular")}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        onChange={(e) => {
          setDraft(e.target.value);
          setError(null);
        }}
        onBlur={commit}
        onKeyDown={(e) => {
          if (e.key === "Enter") commit();
          if (e.key === "Escape") {
            setEditing(false);
            setError(null);
          }
        }}
      />
      {error && (
        <p
          id={errorId}
          role="alert"
          className="absolute top-full left-0 z-10 mt-1 rounded-sm bg-ink px-2 py-1 text-xs whitespace-nowrap text-ink-foreground shadow-pop"
        >
          {error}
        </p>
      )}
    </div>
  );
}

type Selection = { selected: Set<string>; onSelect: (next: Set<string>) => void };

/** Adds or removes `keys` from the selection in one step. */
const toggleKeys = (s: Selection, keys: string[], on: boolean) => {
  const next = new Set(s.selected);
  keys.forEach((k) => (on ? next.add(k) : next.delete(k)));
  s.onSelect(next);
};

function GridHead<T>({
  grid,
  keys,
  selection,
  hasMenu,
}: {
  grid: Grid<T>;
  keys: string[];
  selection?: Selection;
  hasMenu: boolean;
}) {
  const all = !!selection && keys.length > 0 && keys.every((k) => selection.selected.has(k));
  const some = !!selection && keys.some((k) => selection.selected.has(k));
  return (
    <thead className="sticky top-0 z-10 bg-card">
      <tr className="text-left text-xs text-muted-foreground">
        {selection && (
          <th scope="col" className="w-10 border-b px-3 py-2">
            <Checkbox
              aria-label={m.kit_grid_select_page()}
              checked={all ? true : some ? "indeterminate" : false}
              onCheckedChange={(v) => toggleKeys(selection, keys, v === true)}
            />
          </th>
        )}
        {grid.visible.map((c) => {
          const dir = grid.sort?.id === c.id ? grid.sort.dir : undefined;
          return (
            <th
              key={c.id}
              scope="col"
              aria-sort={dir === "asc" ? "ascending" : dir === "desc" ? "descending" : undefined}
              className={cn(
                "border-b px-3 py-2 font-medium",
                !c.main && (c.width ?? "w-28"),
                c.align === "right" && "text-right",
              )}
            >
              {c.sortable === false ? (
                c.label
              ) : (
                <button
                  type="button"
                  onClick={() => grid.setSort(nextSort(grid.sort, c.id))}
                  className={cn(
                    "group -mx-1 inline-flex items-center gap-1 rounded-xs px-1 outline-none hover:text-foreground focus-visible:shadow-focus",
                    dir && "text-foreground",
                    c.align === "right" && "flex-row-reverse",
                  )}
                >
                  {c.label}
                  <SortIcon dir={dir} />
                </button>
              )}
            </th>
          );
        })}
        {hasMenu && (
          <th scope="col" className="w-10 border-b">
            <span className="sr-only">{m.kit_grid_actions()}</span>
          </th>
        )}
      </tr>
    </thead>
  );
}

type RowProps<T> = {
  row: T;
  rowKey: string;
  columns: GridColumn<T>[];
  pad: string;
  selection?: Selection;
  onOpen?: (row: T) => void;
  rowMenu?: (row: T) => ReactNode;
  tone?: "warning" | "danger";
};

const rowFill = (on: boolean, tone?: "warning" | "danger") => {
  if (on) return "[&>td]:bg-primary-soft/60";
  if (tone === "danger") return "[&>td]:bg-destructive-soft/50";
  if (tone === "warning") return "[&>td]:bg-warning-soft/50";
  return "hover:[&>td]:bg-subtle";
};

/** The row's ⋯ menu; its clicks stay out of the row, which opens the detail drawer. */
function RowMenu({ "aria-label": label, children }: { "aria-label": string; children: ReactNode }) {
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button variant="ghost" size="icon-sm" aria-label={label}>
          <EllipsisHorizontalIcon />
        </Button>
      </MenuTrigger>
      <MenuContent align="end">{children}</MenuContent>
    </Menu>
  );
}

function GridRow<T>({ row, rowKey, columns, pad, selection, onOpen, rowMenu, tone }: RowProps<T>) {
  const on = !!selection?.selected.has(rowKey);
  return (
    <tr
      onClick={onOpen ? () => onOpen(row) : undefined}
      onKeyDown={
        onOpen
          ? (e) => {
              if (e.key === "Enter" && e.target === e.currentTarget) onOpen(row);
            }
          : undefined
      }
      tabIndex={onOpen ? 0 : undefined}
      className={cn(
        "transition-colors outline-none [&>td]:transition-colors focus-visible:[&>td]:bg-subtle",
        onOpen && "cursor-pointer",
        rowFill(on, tone),
      )}
    >
      {selection && (
        <td className={cn("px-3", pad)} onClick={(e) => e.stopPropagation()}>
          <Checkbox
            aria-label={m.kit_grid_select_row()}
            checked={on}
            onCheckedChange={(v) => toggleKeys(selection, [rowKey], v === true)}
          />
        </td>
      )}
      {columns.map((c) => {
        const content = c.render ? c.render(row) : (c.value(row) ?? "—");
        return (
          <td
            key={c.id}
            className={cn(
              "px-3",
              pad,
              c.align === "right" && "text-right tabular",
              c.main || c.strong ? "font-medium text-foreground" : "text-muted-foreground",
            )}
          >
            {c.edit ? (
              <EditCell row={row} column={c}>
                {content}
              </EditCell>
            ) : (
              content
            )}
          </td>
        );
      })}
      {rowMenu && (
        <td className={cn("px-1 text-right", pad)} onClick={(e) => e.stopPropagation()}>
          <RowMenu aria-label={m.kit_grid_row_actions()}>{rowMenu(row)}</RowMenu>
        </td>
      )}
    </tr>
  );
}

function NoMatchRow({ span, onClearFilters }: { span: number; onClearFilters?: () => void }) {
  return (
    <tr>
      <td colSpan={span} className="px-4 py-12 text-center">
        <p className="text-sm font-medium">{m.kit_grid_no_match()}</p>
        <p className="mt-1 text-sm text-muted-foreground">{m.kit_grid_no_match_hint()}</p>
        {onClearFilters && (
          <Button className="mt-3" onClick={onClearFilters}>
            {m.kit_grid_clear_filters()}
          </Button>
        )}
      </td>
    </tr>
  );
}

const SUMMARY_LABEL: Record<Summary, () => string> = {
  sum: m.kit_grid_sum,
  avg: m.kit_grid_avg,
  count: m.kit_grid_count,
  min: m.kit_grid_min,
  max: m.kit_grid_max,
};

function SummaryCell<T>({ column, rows }: { column: GridColumn<T>; rows: T[] }) {
  const s = column.summary!;
  const n = summarize(rows.map(column.value), s.kind);
  return (
    <span className="font-semibold">
      <span className="mr-1.5 text-xs font-normal tracking-wide text-faint-foreground uppercase">
        {SUMMARY_LABEL[s.kind]()}
      </span>
      {s.format ? s.format(n) : n.toLocaleString("id-ID", { maximumFractionDigits: 1 })}
    </span>
  );
}

function GridFoot<T>({
  grid,
  selectable,
  hasMenu,
}: {
  grid: Grid<T>;
  selectable: boolean;
  hasMenu: boolean;
}) {
  const scope = grid.filtered ? m.kit_grid_scope_view() : m.kit_grid_scope_all();
  return (
    <tfoot>
      <tr className="text-sm">
        {selectable && <td aria-hidden className="border-t" />}
        {grid.visible.map((c, i) => (
          <td
            key={c.id}
            className={cn("border-t px-3 py-2.5", c.align === "right" && "text-right tabular")}
          >
            {c.summary ? (
              <SummaryCell column={c} rows={grid.view} />
            ) : i === 0 ? (
              <span className="text-xs text-muted-foreground">
                {m.kit_grid_rows({ scope, count: grid.view.length })}
              </span>
            ) : null}
          </td>
        ))}
        {hasMenu && <td aria-hidden className="border-t" />}
      </tr>
    </tfoot>
  );
}

export function DataGrid<T>({
  grid,
  rowKey,
  selected,
  onSelect,
  onOpen,
  rowMenu,
  rowTone,
  loading,
  error,
  onRetry,
  empty,
  onClearFilters,
  caption,
  footerNote,
}: {
  grid: Grid<T>;
  rowKey: (row: T) => string;
  selected?: Set<string>;
  onSelect?: (next: Set<string>) => void;
  /** Opens the row's detail drawer; the whole row is the target. */
  onOpen?: (row: T) => void;
  /** Items for the row's ⋯ menu (MenuItem elements). */
  rowMenu?: (row: T) => ReactNode;
  rowTone?: (row: T) => "warning" | "danger" | undefined;
  loading?: boolean;
  error?: boolean;
  onRetry?: () => void;
  /** Shown when the list itself is empty (first run). */
  empty?: ReactNode;
  /** Offered with "Tidak ada yang cocok" when filters hide every row. */
  onClearFilters?: () => void;
  caption: string;
  footerNote?: ReactNode;
}) {
  const { visible, pageRows, view, prefs } = grid;
  const selection = selected && onSelect ? { selected, onSelect } : undefined;
  const pad = prefs.density === "compact" ? "py-1.5" : "py-3";

  if (loading) return <ListLoading columns={Math.min(5, visible.length)} />;
  if (error) return <ListError onRetry={onRetry ?? (() => {})} />;
  if (!grid.total && empty) return <div className="px-4 py-12">{empty}</div>;

  return (
    <div className="flex flex-col">
      <div className="overflow-x-auto px-1.5">
        <table className="w-full min-w-2xl border-separate border-spacing-0 text-sm">
          <caption className="sr-only">{caption}</caption>
          <GridHead
            grid={grid}
            keys={pageRows.map(rowKey)}
            selection={selection}
            hasMenu={!!rowMenu}
          />
          <tbody className="[&>tr>td:first-child]:rounded-l-lg [&>tr>td:last-child]:rounded-r-lg">
            {pageRows.map((row) => {
              const key = rowKey(row);
              return (
                <GridRow
                  key={key}
                  row={row}
                  rowKey={key}
                  columns={visible}
                  pad={pad}
                  selection={selection}
                  onOpen={onOpen}
                  rowMenu={rowMenu}
                  tone={rowTone?.(row)}
                />
              );
            })}
            {!pageRows.length && (
              <NoMatchRow
                span={visible.length + (selection ? 1 : 0) + (rowMenu ? 1 : 0)}
                onClearFilters={onClearFilters}
              />
            )}
          </tbody>
          {visible.some((c) => c.summary) && view.length > 0 && (
            <GridFoot grid={grid} selectable={!!selection} hasMenu={!!rowMenu} />
          )}
        </table>
      </div>
      <GridPager grid={grid} label={caption} note={footerNote} />
    </div>
  );
}

/** Page buttons when the rows span pages, else the page's own footnote. */
function GridPager<T>({ grid, label, note }: { grid: Grid<T>; label: string; note?: ReactNode }) {
  if (grid.pages > 1)
    return (
      <Pagination
        page={grid.page}
        pages={grid.pages}
        onPage={grid.setPage}
        shown={grid.pageRows.length}
        total={grid.view.length}
        label={label}
      />
    );
  if (!note) return null;
  return <div className="border-t px-4 py-2.5 text-xs text-muted-foreground">{note}</div>;
}
