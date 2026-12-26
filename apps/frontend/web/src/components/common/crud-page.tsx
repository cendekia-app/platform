import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { MenuItem, MenuSeparator } from "@cendekia/ui/components/menu";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Facts } from "@cendekia/ui/components/tag";
import type { TrailEntry } from "@cendekia/ui/components/timeline-trail";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import {
  ArchiveBoxIcon,
  ArrowUturnLeftIcon,
  EyeIcon,
  PlusIcon,
  TrashIcon,
} from "@heroicons/react/20/solid";
import { useMemo, useState, type ReactNode } from "react";
import { toast } from "sonner";

import {
  DataGrid,
  GridViewMenu,
  useGrid,
  type Grid,
  type GridColumn,
} from "~/components/data-grid/data-grid";
import { DataTransfer } from "~/components/data-transfer/data-transfer";
import { Block, Meta, Page, PageHeader, updatedAt } from "~/components/page/page";

import { RecordSheet, type RecordField } from "./record-sheet";

export type CrudEntity = { id: string; archived?: boolean };

/** One attribute of a record: its form input, its detail line and, when `column` is set, a list column. */
export type CrudField<T> = {
  key: keyof T & string;
  label: string;
  group: string;
  kind?: "text" | "number" | "date" | "email" | "tel" | "option" | "textarea";
  options?: string[] | (() => string[]);
  required?: boolean;
  validate?: (value: string, row: T) => string | null;
  hint?: string;
  /** Shown in the detail view and the list instead of the raw value. */
  display?: (row: T) => ReactNode;
  /** Set by the system (a number, a count): shown, never typed. */
  computed?: boolean;
  column?: { main?: boolean; width?: string; hidden?: boolean; align?: "right" };
};

export type CrudConfig<T extends CrudEntity> = {
  title: string;
  /** The record's noun in lower case: "murid", "mata pelajaran". */
  noun: string;
  icon: ReactNode;
  storageKey: string;
  fields: CrudField<T>[];
  /** A blank record for the create form. */
  blank: () => Omit<T, "id">;
  name: (row: T) => string;
  /** One line under the name in the list and the sheet. */
  sub?: (row: T) => string;
  meta?: (rows: T[]) => string[];
  /** Records that other data points at are archived instead of deleted; returns why. */
  keeps?: (row: T) => string | undefined;
  /** One sentence on what deleting takes with it. */
  consequence: string;
  /** Turns the form's strings into the record (numbers, derived fields). */
  parse?: (values: Record<string, string>, before?: T) => Partial<T>;
  /** Extra items in the row menu. */
  rowMenu?: (row: T) => ReactNode;
  /** Content at the end of the detail tab (related records). */
  related?: (row: T) => ReactNode;
  /** Header actions next to Impor/Ekspor. */
  actions?: ReactNode;
  /** Blocks between the KPI row and the list (a chart, a notice). */
  lead?: (rows: T[]) => ReactNode;
  /** Blocks under the table, in the same column as it. */
  more?: (rows: T[]) => ReactNode;
};

const asString = (v: unknown) =>
  typeof v === "string" ? v : typeof v === "number" || typeof v === "boolean" ? String(v) : "";

function buildCrudColumns<T extends CrudEntity>(c: CrudConfig<T>): GridColumn<T>[] {
  const titleHead =
    c.title === c.noun ? "Nama" : `${c.noun.charAt(0).toUpperCase()}${c.noun.slice(1)}`;
  return [
    {
      id: "_name",
      label: titleHead,
      main: true,
      value: (r: T) => c.name(r),
      render: (r: T) => (
        <span className="min-w-0">
          <span className="block truncate">{c.name(r)}</span>
          {c.sub && (
            <span className="block truncate text-xs font-normal text-muted-foreground tabular">
              <Facts>{c.sub(r)}</Facts>
            </span>
          )}
        </span>
      ),
    },
    ...c.fields
      .filter((f) => f.column && !f.column.main)
      .map((f): GridColumn<T> => ({
        id: f.key,
        label: f.label,
        width: f.column?.width ?? "w-36",
        align: f.column?.align,
        defaultHidden: f.column?.hidden,
        value: (r) => {
          const v = r[f.key];
          return typeof v === "number" ? v : asString(v);
        },
        render: f.display
          ? (r) => f.display!(r)
          : (r) => (
              <span className="tabular">
                {asString(r[f.key]) || <span className="text-faint-foreground">Belum diisi</span>}
              </span>
            ),
      })),
  ];
}

function buildRecordFields<T extends CrudEntity>(
  c: CrudConfig<T>,
  open: T | undefined,
  creating: boolean,
): RecordField[] {
  if (!open) return [];
  return c.fields.map((f) => {
    const opts = typeof f.options === "function" ? f.options() : (f.options ?? []);
    return {
      id: f.key,
      label: f.label,
      group: f.group,
      hint: f.hint,
      value: asString(open[f.key]),
      display: !creating && f.display ? f.display(open) : undefined,
      edit: f.computed
        ? undefined
        : {
            kind: f.kind ?? "text",
            required: f.required,
            options: f.kind === "option" ? opts.map((o) => ({ value: o, label: o })) : undefined,
            validate: f.validate ? (v: string) => f.validate!(v, open) : undefined,
          },
    };
  });
}

function exportCellValue<T>(row: T, col: GridColumn<T>): string | number {
  const v = col.value(row);
  if (typeof v === "number") return v;
  if (typeof v === "boolean") return v ? "Ya" : "Tidak";
  return v ?? "";
}

/**
 * Full CRUD page frame: page header, import/export, active/archived scope, search, column &
 * density menu, bulk selection bar, confirmation dialog, and a `RecordSheet` for reading, editing,
 * and audit history. Backed by caller-provided `rows` and mutation callbacks.
 */
export function CrudPage<T extends CrudEntity>({
  config: c,
  rows,
  loading,
  error,
  onRetry,
  historyOf,
  onCreate,
  onUpdate,
  onArchive,
  onDelete,
  readOnly,
  updatedTime,
  scopeFilter,
}: {
  config: CrudConfig<T>;
  rows: T[];
  loading?: boolean;
  error?: boolean;
  onRetry?: () => void;
  historyOf?: (id: string) => TrailEntry[];
  onCreate?: (patch: Omit<T, "id">) => Promise<T | void> | T | void;
  onUpdate?: (id: string, patch: Partial<T>) => Promise<void> | void;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
  onDelete?: (ids: string[]) => Promise<(() => void) | void> | (() => void) | void;
  readOnly?: boolean;
  updatedTime?: string;
  scopeFilter?: ReactNode;
}) {
  const canWrite = !readOnly && (!!onCreate || !!onUpdate || !!onDelete || !!onArchive);
  const state = useCrudState(c, rows, historyOf);

  const remove = (ids: string[]) =>
    runCrudDelete({
      ids,
      rowById: state.rowById,
      config: c,
      onArchive,
      onDelete,
      onClear: () => state.setSelected(new Set()),
    });

  const save = async (values: Record<string, string>) => {
    const nextId = await runCrudSave({
      values,
      config: c,
      creating: state.creating,
      open: state.open,
      onCreate,
      onUpdate,
    });
    if (nextId !== undefined) state.setOpenId(nextId);
  };

  return (
    <Page>
      <CrudHeader
        config={c}
        active={state.active}
        shown={state.shown}
        grid={state.grid}
        canWrite={canWrite}
        hasCreate={!!onCreate}
        updatedTime={updatedTime}
        onNew={() => state.setOpenId("new")}
      />
      {c.lead?.(state.active)}
      <CrudTableCard
        config={c}
        grid={state.grid}
        q={state.q}
        onSearch={state.setQ}
        scope={state.scope}
        onScope={state.setScope}
        activeCount={state.active.length}
        archivedCount={state.archived}
        scopeFilter={scopeFilter}
        loading={loading}
        error={error}
        onRetry={onRetry}
        canWrite={canWrite}
        selected={state.selected}
        onSelect={state.setSelected}
        onOpen={state.setOpenId}
        onCreate={onCreate ? () => state.setOpenId("new") : undefined}
        onArchive={onArchive}
        onRequestDelete={(id) => state.setAsk([id])}
      />
      {c.more?.(state.active)}
      <CrudOverlays
        config={c}
        selected={state.selected}
        scope={state.scope}
        ask={state.ask}
        rowById={state.rowById}
        open={state.open}
        openId={state.openId}
        creating={state.creating}
        canWrite={canWrite}
        fields={state.fields}
        log={state.log}
        hasDelete={!!onDelete}
        onClearSelection={() => state.setSelected(new Set())}
        onCloseAsk={() => state.setAsk(null)}
        onRequestBulkDelete={() => state.setAsk([...state.selected])}
        onConfirmDelete={(ids) => {
          void remove(ids);
          state.setAsk(null);
        }}
        onCloseSheet={() => state.setOpenId(null)}
        onSave={save}
        onDelete={remove}
        onArchive={onArchive}
      />
    </Page>
  );
}

function useCrudState<T extends CrudEntity>(
  c: CrudConfig<T>,
  rows: T[],
  historyOf?: (id: string) => TrailEntry[],
) {
  const [q, setQ] = useState("");
  const [scope, setScope] = useState<"active" | "archived">("active");
  const [openId, setOpenId] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  const [ask, setAsk] = useState<string[] | null>(null);

  const rowById = useMemo(() => new Map(rows.map((r) => [r.id, r])), [rows]);
  const active = useMemo(() => rows.filter((r) => !r.archived), [rows]);
  const archived = rows.length - active.length;
  const shown = useMemo(
    () => rows.filter((r) => (scope === "archived" ? r.archived : !r.archived)),
    [rows, scope],
  );

  const columns = useMemo(() => buildCrudColumns(c), [c]);
  const searchIn = useMemo(
    () => ["_name", ...c.fields.filter((f) => f.column).map((f) => f.key)],
    [c.fields],
  );
  const grid = useGrid({
    rows: shown,
    columns,
    storageKey: `crud-${c.storageKey}`,
    pageSize: 12,
    search: q,
    searchIn,
  });

  const creating = openId === "new";
  const open = creating
    ? ({ id: "", ...c.blank() } as T)
    : openId
      ? rowById.get(openId)
      : undefined;
  const fields = buildRecordFields(c, open, creating);
  const log = openId && openId !== "new" ? (historyOf?.(openId) ?? []) : [];

  return {
    q,
    setQ,
    scope,
    setScope,
    openId,
    setOpenId,
    selected,
    setSelected,
    ask,
    setAsk,
    rowById,
    active,
    archived,
    shown,
    grid,
    creating,
    open,
    fields,
    log,
  };
}

function CrudOverlays<T extends CrudEntity>({
  config: c,
  selected,
  scope,
  ask,
  rowById,
  open,
  openId,
  creating,
  canWrite,
  fields,
  log,
  hasDelete,
  onClearSelection,
  onCloseAsk,
  onRequestBulkDelete,
  onConfirmDelete,
  onCloseSheet,
  onSave,
  onDelete,
  onArchive,
}: {
  config: CrudConfig<T>;
  selected: Set<string>;
  scope: "active" | "archived";
  ask: string[] | null;
  rowById: Map<string, T>;
  open?: T;
  openId: string | null;
  creating: boolean;
  canWrite: boolean;
  fields: RecordField[];
  log: TrailEntry[];
  hasDelete: boolean;
  onClearSelection: () => void;
  onCloseAsk: () => void;
  onRequestBulkDelete: () => void;
  onConfirmDelete: (ids: string[]) => void;
  onCloseSheet: () => void;
  onSave: (values: Record<string, string>) => Promise<void>;
  onDelete: (ids: string[]) => Promise<void>;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
}) {
  return (
    <>
      <CrudBulkBar
        selected={selected}
        noun={c.noun}
        scope={scope}
        onClear={onClearSelection}
        onArchive={onArchive}
        onRequestDelete={onRequestBulkDelete}
      />
      <CrudDeleteDialog
        ask={ask}
        noun={c.noun}
        consequence={c.consequence}
        rowById={rowById}
        nameOf={c.name}
        keepsOf={c.keeps}
        onClose={onCloseAsk}
        onConfirm={onConfirmDelete}
      />
      <CrudRecordSheetHost
        config={c}
        open={open}
        openId={openId}
        creating={creating}
        canWrite={canWrite}
        fields={fields}
        log={log}
        hasDelete={hasDelete}
        onClose={onCloseSheet}
        onSave={onSave}
        onDelete={onDelete}
        onArchive={onArchive}
      />
    </>
  );
}

async function runCrudDelete<T extends CrudEntity>({
  ids,
  rowById,
  config: c,
  onArchive,
  onDelete,
  onClear,
}: {
  ids: string[];
  rowById: Map<string, T>;
  config: CrudConfig<T>;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
  onDelete?: (ids: string[]) => Promise<(() => void) | void> | (() => void) | void;
  onClear: () => void;
}) {
  const targets = ids.map((id) => rowById.get(id)).filter((r): r is T => !!r);
  const kept = targets.filter((r) => !!c.keeps?.(r));
  const keptIds = new Set(kept.map((r) => r.id));
  const goneIds = ids.filter((id) => !keptIds.has(id));

  if (kept.length > 0) {
    await onArchive?.(
      kept.map((r) => r.id),
      true,
    );
  }
  const undo = goneIds.length > 0 ? await onDelete?.(goneIds) : undefined;
  onClear();

  const label = ids.length === 1 && targets[0] ? c.name(targets[0]) : `${ids.length} ${c.noun}`;
  toast(kept.length && !goneIds.length ? `${label} diarsipkan` : `${label} dihapus`, {
    description: kept.length ? c.keeps?.(kept[0]!) : undefined,
    action:
      undo || kept.length
        ? {
            label: "Urungkan",
            onClick: () => {
              undo?.();
              if (kept.length > 0) {
                void onArchive?.(
                  kept.map((r) => r.id),
                  false,
                );
              }
            },
          }
        : undefined,
  });
}

async function runCrudSave<T extends CrudEntity>({
  values,
  config: c,
  creating,
  open,
  onCreate,
  onUpdate,
}: {
  values: Record<string, string>;
  config: CrudConfig<T>;
  creating: boolean;
  open?: T;
  onCreate?: (patch: Omit<T, "id">) => Promise<T | void> | T | void;
  onUpdate?: (id: string, patch: Partial<T>) => Promise<void> | void;
}): Promise<string | null | undefined> {
  const raw = Object.fromEntries(
    c.fields
      .filter((f) => !f.computed)
      .map((f) => [f.key, f.kind === "number" ? Number(values[f.key] || 0) : values[f.key]]),
  );
  const parsed = c.parse?.(values, creating ? undefined : open);
  const patch = { ...raw, ...parsed } as Partial<T>;
  if (creating) {
    const created = await onCreate?.({ ...c.blank(), ...patch });
    const name = created ? c.name(created) : c.noun;
    toast.success(`${name} ditambahkan`);
    return created ? created.id : null;
  }
  if (open) {
    await onUpdate?.(open.id, patch);
    toast.success("Perubahan disimpan");
  }
  return undefined;
}

function CrudHeader<T extends CrudEntity>({
  config: c,
  active,
  shown,
  grid,
  canWrite,
  hasCreate,
  updatedTime,
  onNew,
}: {
  config: CrudConfig<T>;
  active: T[];
  shown: T[];
  grid: Grid<T>;
  canWrite: boolean;
  hasCreate: boolean;
  updatedTime?: string;
  onNew: () => void;
}) {
  const metaNode = useMemo(() => {
    const items = c.meta?.(active) ?? (updatedTime ? [updatedAt(updatedTime)] : []);
    return items.length > 0 ? [<Meta key="meta" items={items} />] : undefined;
  }, [c, active, updatedTime]);
  const transferCols = useMemo(
    () => c.fields.filter((f) => !f.computed).map((f) => f.label),
    [c.fields],
  );
  const headerActions = useMemo(
    () => (
      <>
        {c.actions}
        <DataTransfer
          entity={c.noun}
          columns={transferCols}
          readOnly={!canWrite}
          filtered={grid.filtered}
          table={(only) => ({
            header: grid.columns.map((col) => col.label),
            rows: (only ? grid.view : shown).map((r) =>
              grid.columns.map((col) => exportCellValue(r, col)),
            ),
          })}
        />
        {canWrite && hasCreate && (
          <Button variant="primary" onClick={onNew}>
            <PlusIcon aria-hidden />
            Tambah {c.noun}
          </Button>
        )}
      </>
    ),
    [c.actions, c.noun, transferCols, canWrite, grid, shown, hasCreate, onNew],
  );
  return <PageHeader title={c.title} meta={metaNode} actions={headerActions} />;
}

function sheetSummary<T extends CrudEntity>(
  c: CrudConfig<T>,
  open: T | undefined,
  creating: boolean,
) {
  const nounTitle = `${c.noun.charAt(0).toUpperCase()}${c.noun.slice(1)}`;
  const title = creating ? `${nounTitle} baru` : open ? c.name(open) : "";
  const description = !creating && open && c.sub ? c.sub(open) : undefined;
  const keptReason = open ? c.keeps?.(open) : undefined;
  const deleteConsequence = keptReason ? `${keptReason} Data ini akan diarsipkan.` : c.consequence;
  return { title, description, deleteConsequence };
}

function CrudRecordSheetHost<T extends CrudEntity>({
  config: c,
  open,
  openId,
  creating,
  canWrite,
  fields,
  log,
  hasDelete,
  onClose,
  onSave,
  onDelete,
  onArchive,
}: {
  config: CrudConfig<T>;
  open?: T;
  openId: string | null;
  creating: boolean;
  canWrite: boolean;
  fields: RecordField[];
  log: TrailEntry[];
  hasDelete: boolean;
  onClose: () => void;
  onSave: (values: Record<string, string>) => Promise<void>;
  onDelete: (ids: string[]) => Promise<void>;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
}) {
  const summary = sheetSummary(c, open, creating);
  const extraNode = useMemo(
    () =>
      !creating && open ? (
        <CrudSheetExtra row={open} canWrite={canWrite} related={c.related} onArchive={onArchive} />
      ) : undefined,
    [creating, open, canWrite, c.related, onArchive],
  );
  const handleDelete =
    canWrite && open && !creating && hasDelete ? () => onDelete([open.id]) : undefined;

  return (
    <RecordSheet
      open={!!open}
      onOpenChange={(o) => !o && onClose()}
      recordKey={openId ?? undefined}
      creating={creating}
      title={summary.title}
      description={summary.description}
      readOnly={canWrite ? undefined : "Jabatan Anda hanya bisa melihat data ini."}
      fields={fields}
      history={log}
      onSave={canWrite ? onSave : undefined}
      onDelete={handleDelete}
      deleteConsequence={summary.deleteConsequence}
      extra={extraNode}
    />
  );
}

function CrudEmptyState({
  title,
  noun,
  scope,
  canCreate,
  onCreate,
}: {
  title: string;
  noun: string;
  scope: "active" | "archived";
  canCreate: boolean;
  onCreate?: () => void;
}) {
  const action = useMemo(
    () =>
      canCreate && onCreate && scope === "active" ? (
        <Button variant="primary" onClick={onCreate}>
          <PlusIcon aria-hidden />
          Tambah {noun}
        </Button>
      ) : undefined,
    [canCreate, onCreate, scope, noun],
  );
  return (
    <EmptyState
      title={scope === "archived" ? "Arsip kosong" : `Belum ada ${noun}`}
      description={
        scope === "archived"
          ? `${title} yang diarsipkan muncul di sini.`
          : `Tambahkan ${noun} pertama, atau impor dari berkas.`
      }
      action={action}
    />
  );
}

function CrudTableCard<T extends CrudEntity>({
  config: c,
  grid,
  q,
  onSearch,
  scope,
  onScope,
  activeCount,
  archivedCount,
  scopeFilter,
  loading,
  error,
  onRetry,
  canWrite,
  selected,
  onSelect,
  onOpen,
  onCreate,
  onArchive,
  onRequestDelete,
}: {
  config: CrudConfig<T>;
  grid: Grid<T>;
  q: string;
  onSearch: (q: string) => void;
  scope: "active" | "archived";
  onScope: (s: "active" | "archived") => void;
  activeCount: number;
  archivedCount: number;
  scopeFilter?: ReactNode;
  loading?: boolean;
  error?: boolean;
  onRetry?: () => void;
  canWrite: boolean;
  selected: Set<string>;
  onSelect: (next: Set<string>) => void;
  onOpen: (id: string) => void;
  onCreate?: () => void;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
  onRequestDelete: (id: string) => void;
}) {
  const filtersNode = useMemo(
    () => (
      <div className="flex flex-wrap items-center gap-2">
        <Segmented
          label={`Status ${c.noun}`}
          value={scope}
          onChange={onScope}
          options={[
            { value: "active", label: "Aktif", count: activeCount },
            { value: "archived", label: "Arsip", count: archivedCount },
          ]}
        />
        {scopeFilter}
      </div>
    ),
    [c.noun, scope, onScope, activeCount, archivedCount, scopeFilter],
  );
  const actionsNode = useMemo(() => <GridViewMenu grid={grid} />, [grid]);
  const emptyNode = useMemo(
    () => (
      <CrudEmptyState
        title={c.title}
        noun={c.noun}
        scope={scope}
        canCreate={canWrite}
        onCreate={onCreate}
      />
    ),
    [c.title, c.noun, scope, canWrite, onCreate],
  );

  return (
    <Block>
      <Card>
        <CardHeader className="flex-row items-center gap-3 space-y-0">
          <span
            aria-hidden
            className="grid size-9 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised [&_svg]:size-5"
          >
            {c.icon}
          </span>
          <CardTitle className="text-base">Daftar {c.noun}</CardTitle>
        </CardHeader>
        <Toolbar
          inset
          className="@container"
          search={q}
          onSearch={onSearch}
          placeholder={`Cari ${c.noun}`}
          filters={filtersNode}
          actions={actionsNode}
        />
        <DataGrid
          grid={grid}
          caption={`Daftar ${c.noun}`}
          rowKey={(r) => r.id}
          loading={loading}
          error={error}
          onRetry={onRetry}
          selected={canWrite ? selected : undefined}
          onSelect={canWrite ? onSelect : undefined}
          onOpen={(r) => onOpen(r.id)}
          onClearFilters={() => onSearch("")}
          empty={emptyNode}
          rowMenu={(r) => (
            <CrudRowMenu
              row={r}
              name={c.name(r)}
              canWrite={canWrite}
              customMenu={c.rowMenu?.(r)}
              onOpen={() => onOpen(r.id)}
              onArchive={onArchive}
              onRequestDelete={() => onRequestDelete(r.id)}
            />
          )}
        />
      </Card>
    </Block>
  );
}

function CrudRowMenu({
  row,
  name,
  canWrite,
  customMenu,
  onOpen,
  onArchive,
  onRequestDelete,
}: {
  row: CrudEntity;
  name: string;
  canWrite: boolean;
  customMenu?: ReactNode;
  onOpen: () => void;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
  onRequestDelete: () => void;
}) {
  return (
    <>
      <MenuItem onSelect={onOpen}>
        <EyeIcon aria-hidden />
        Lihat detail
      </MenuItem>
      {customMenu}
      {canWrite && (
        <>
          <MenuSeparator />
          {onArchive &&
            (row.archived ? (
              <MenuItem
                onSelect={() => {
                  void Promise.resolve(onArchive([row.id], false)).then(() => {
                    toast.success(`${name} aktif lagi`);
                    return undefined;
                  });
                }}
              >
                <ArrowUturnLeftIcon aria-hidden />
                Aktifkan lagi
              </MenuItem>
            ) : (
              <MenuItem
                onSelect={() => {
                  void Promise.resolve(onArchive([row.id], true)).then(() => {
                    toast(`${name} diarsipkan`, {
                      action: {
                        label: "Urungkan",
                        onClick: () => {
                          void onArchive([row.id], false);
                        },
                      },
                    });
                    return undefined;
                  });
                }}
              >
                <ArchiveBoxIcon aria-hidden />
                Arsipkan
              </MenuItem>
            ))}
          <MenuItem tone="danger" onSelect={onRequestDelete}>
            <TrashIcon aria-hidden />
            Hapus
          </MenuItem>
        </>
      )}
    </>
  );
}

function CrudBulkBar({
  selected,
  noun,
  scope,
  onClear,
  onArchive,
  onRequestDelete,
}: {
  selected: Set<string>;
  noun: string;
  scope: "active" | "archived";
  onClear: () => void;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
  onRequestDelete: () => void;
}) {
  const actions = (
    <>
      {onArchive && (
        <Button
          size="sm"
          onClick={() => {
            const ids = [...selected];
            const archiveFlag = scope === "active";
            void Promise.resolve(onArchive(ids, archiveFlag)).then(() => {
              toast.success(`${ids.length} ${noun} ${archiveFlag ? "diarsipkan" : "aktif lagi"}`);
              onClear();
              return undefined;
            });
          }}
        >
          {scope === "active" ? (
            <>
              <ArchiveBoxIcon aria-hidden />
              Arsipkan
            </>
          ) : (
            <>
              <ArrowUturnLeftIcon aria-hidden />
              Aktifkan
            </>
          )}
        </Button>
      )}
      <Button size="sm" variant="danger" onClick={onRequestDelete}>
        <TrashIcon aria-hidden />
        Hapus
      </Button>
    </>
  );

  return (
    <BulkBar count={selected.size} noun={`${noun} dipilih`} onClear={onClear} actions={actions} />
  );
}

function CrudSheetExtra<T extends CrudEntity>({
  row,
  canWrite,
  related,
  onArchive,
}: {
  row: T;
  canWrite: boolean;
  related?: (row: T) => ReactNode;
  onArchive?: (ids: string[], archived: boolean) => Promise<void> | void;
}) {
  return (
    <>
      {related?.(row)}
      {canWrite &&
        onArchive &&
        (row.archived ? (
          <Button
            size="sm"
            variant="secondary"
            className="self-start"
            onClick={() => {
              void onArchive([row.id], false);
            }}
          >
            <ArrowUturnLeftIcon aria-hidden />
            Aktifkan lagi
          </Button>
        ) : (
          <Button
            size="sm"
            variant="ghost"
            className="self-start"
            onClick={() => {
              void onArchive([row.id], true);
            }}
          >
            <ArchiveBoxIcon aria-hidden />
            Arsipkan
          </Button>
        ))}
    </>
  );
}

function CrudDeleteDialog<T extends CrudEntity>({
  ask,
  noun,
  consequence,
  rowById,
  nameOf,
  keepsOf,
  onClose,
  onConfirm,
}: {
  ask: string[] | null;
  noun: string;
  consequence: string;
  rowById: Map<string, T>;
  nameOf: (row: T) => string;
  keepsOf?: (row: T) => string | undefined;
  onClose: () => void;
  onConfirm: (ids: string[]) => void;
}) {
  const firstRow = ask?.length === 1 ? rowById.get(ask[0]!) : undefined;
  const title =
    ask?.length === 1 && firstRow
      ? `Hapus ${nameOf(firstRow)}?`
      : `Hapus ${ask?.length ?? 0} ${noun}?`;
  const hasKept =
    !!ask &&
    !!keepsOf &&
    ask.some((id) => {
      const r = rowById.get(id);
      return !!r && !!keepsOf(r);
    });

  return (
    <Dialog open={!!ask} onOpenChange={(o) => !o && onClose()}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            {consequence || "Data yang dihapus bisa diurungkan sebentar setelahnya."}
          </DialogDescription>
        </DialogHeader>
        {hasKept && (
          <DialogBody>
            <p className="text-sm text-muted-foreground">
              Sebagian data masih dipakai, jadi diarsipkan, bukan dihapus.
            </p>
          </DialogBody>
        )}
        <DialogFooter>
          <Button variant="ghost" onClick={onClose}>
            Batal
          </Button>
          <Button
            variant="danger"
            className="sm:ml-auto"
            onClick={() => {
              if (ask) onConfirm(ask);
            }}
          >
            <TrashIcon aria-hidden />
            Hapus
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/** Small helpers for field rules shared by many records. */
export const RULES = {
  digits: (n: number, what: string) => (v: string) =>
    v && !new RegExp(`^\\d{${n}}$`).test(v) ? `${what} terdiri dari ${n} angka.` : null,
  phone: (v: string) =>
    v && !/^(\+62|0)8[\d-]{8,13}$/.test(v) ? "Nomor HP diawali 08 atau +628." : null,
  email: (v: string) =>
    v && !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(v) ? "Alamat email belum benar." : null,
  positive: (v: string) => (v && !(Number(v) > 0) ? "Isi angka lebih dari 0." : null),
};
