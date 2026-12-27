import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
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
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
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
import { ExportMenu } from "~/components/data-transfer/export-menu";

import { RecordSheet, type RecordField } from "./record-sheet";

export type CrudEntity = { id: string; archived?: boolean };

export type CrudLogEntry = {
  who: string;
  what: string;
  at: string;
  tone?: TrailEntry["tone"];
};

export type CrudStore<T extends CrudEntity> = {
  key: string;
  rows: T[];
  log?: (id: string) => CrudLogEntry[];
  onCreate?: (item: Omit<T, "id">) => T;
  onUpdate?: (id: string, patch: Partial<T>) => void;
  onArchive?: (id: string, archived: boolean) => void;
  onRemove?: (ids: string[]) => T[];
  onRestore?: (items: T[]) => void;
};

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
  /** The record's noun in lower case: "murid", "kelas". */
  noun: string;
  icon?: ReactNode | false;
  store: CrudStore<T>;
  fields: CrudField<T>[];
  /** A blank record for the create form. */
  blank: () => Omit<T, "id">;
  name: (row: T) => string;
  /** One line under the name in the list and the sheet. */
  sub?: (row: T) => string;
  meta?: (rows: T[]) => ReactNode[];
  /** Records that other data points at are archived instead of deleted; returns why. */
  keeps?: (row: T) => string | undefined;
  /** One sentence on what deleting takes with it. */
  consequence: string;
  /** Turns the form's strings into the record (numbers, derived fields). */
  parse?: (values: Record<string, string>, before?: T) => Partial<T>;
  /** Called after a create, for follow-on notices or linked records. */
  afterCreate?: (row: T) => string | undefined;
  /** Extra items in the row menu. */
  rowMenu?: (row: T) => ReactNode;
  /** Content at the end of the detail tab (related records). */
  related?: (row: T) => ReactNode;
  /** Header actions next to Ekspor. */
  actions?: ReactNode;
  /** Toolbar filter controls beside the search box. */
  filters?: ReactNode;
  /** Blocks between the page header and the list (KPI strip, chart, notice). */
  lead?: (rows: T[]) => ReactNode;
  /** Blocks under the table. */
  more?: (rows: T[]) => ReactNode;
};

function asString(v: unknown): string {
  if (typeof v === "string") return v;
  if (typeof v === "number" || typeof v === "boolean") return String(v);
  return "";
}

const capitalize = (s: string): string => (s ? `${s[0]?.toUpperCase() ?? ""}${s.slice(1)}` : s);

function buildColumns<T extends CrudEntity>(c: CrudConfig<T>): GridColumn<T>[] {
  const nameLabel = c.title === c.noun ? "Nama" : capitalize(c.noun);
  return [
    {
      id: "_name",
      label: nameLabel,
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
          ? (r) => f.display?.(r)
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
            validate: f.validate ? (v: string) => f.validate?.(v, open) ?? null : undefined,
          },
    };
  });
}

function CrudDeleteDialog<T extends CrudEntity>({
  ask,
  rows,
  config,
  onClose,
  onConfirm,
}: {
  ask: string[] | null;
  rows: T[];
  config: CrudConfig<T>;
  onClose: () => void;
  onConfirm: (ids: string[]) => void;
}) {
  const firstRow = ask?.length === 1 ? rows.find((r) => r.id === ask[0]) : undefined;
  const hasKept = Boolean(
    ask?.some((id) => {
      const r = rows.find((x) => x.id === id);
      return Boolean(r && config.keeps?.(r));
    }),
  );
  const title =
    ask?.length === 1 && firstRow
      ? `Hapus ${config.name(firstRow)}?`
      : `Hapus ${String(ask?.length ?? 0)} ${config.noun}?`;

  return (
    <Dialog open={Boolean(ask)} onOpenChange={(o) => !o && onClose()}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>
            {config.consequence || "Data yang dihapus bisa diurungkan sebentar setelahnya."}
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
            className="ml-auto"
            onClick={() => {
              if (ask) onConfirm(ask);
              onClose();
            }}
          >
            <TrashIcon />
            Hapus
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function CrudRowMenu<T extends CrudEntity>({
  row,
  config,
  canWrite,
  onOpen,
  onAskDelete,
}: {
  row: T;
  config: CrudConfig<T>;
  canWrite: boolean;
  onOpen: (id: string) => void;
  onAskDelete: (ids: string[]) => void;
}) {
  return (
    <>
      <MenuItem onSelect={() => onOpen(row.id)}>
        <EyeIcon />
        Lihat detail
      </MenuItem>
      {config.rowMenu?.(row)}
      {canWrite && (
        <>
          <MenuSeparator />
          {row.archived ? (
            <MenuItem
              onSelect={() => {
                config.store.onArchive?.(row.id, false);
                toast.success(`${config.name(row)} aktif lagi`);
              }}
            >
              <ArrowUturnLeftIcon />
              Aktifkan lagi
            </MenuItem>
          ) : (
            <MenuItem
              onSelect={() => {
                config.store.onArchive?.(row.id, true);
                toast(`${config.name(row)} diarsipkan`, {
                  action: {
                    label: "Urungkan",
                    onClick: () => config.store.onArchive?.(row.id, false),
                  },
                });
              }}
            >
              <ArchiveBoxIcon />
              Arsipkan
            </MenuItem>
          )}
          <MenuItem tone="danger" onSelect={() => onAskDelete([row.id])}>
            <TrashIcon />
            Hapus
          </MenuItem>
        </>
      )}
    </>
  );
}

function CrudGridCard<T extends CrudEntity>({
  config,
  grid,
  query,
  onQuery,
  scope,
  onScope,
  activeCount,
  archivedCount,
  canWrite,
  selected,
  onSelect,
  onOpen,
  onCreate,
  onAskDelete,
}: {
  config: CrudConfig<T>;
  grid: Grid<T>;
  query: string;
  onQuery: (v: string) => void;
  scope: "active" | "archived";
  onScope: (v: "active" | "archived") => void;
  activeCount: number;
  archivedCount: number;
  canWrite: boolean;
  selected: Set<string>;
  onSelect: (next: Set<string>) => void;
  onOpen: (id: string) => void;
  onCreate: () => void;
  onAskDelete: (ids: string[]) => void;
}) {
  const viewMenu = useMemo(() => <GridViewMenu grid={grid} />, [grid]);
  const emptyAction = useMemo(
    () =>
      canWrite && scope === "active" ? (
        <Button variant="primary" onClick={onCreate}>
          <PlusIcon />
          Tambah {config.noun}
        </Button>
      ) : undefined,
    [canWrite, scope, onCreate, config.noun],
  );
  const emptyNode = useMemo(
    () => (
      <EmptyState
        title={scope === "archived" ? "Arsip kosong" : `Belum ada ${config.noun}`}
        description={
          scope === "archived"
            ? `${config.title} yang diarsipkan muncul di sini.`
            : `Tambahkan ${config.noun} pertama, atau impor dari berkas.`
        }
        action={emptyAction}
      />
    ),
    [scope, config.noun, config.title, emptyAction],
  );

  return (
    <Card>
      <CardHeader icon={config.icon} title={`Daftar ${config.noun}`} />
      <Toolbar
        inset
        className="@container"
        search={query}
        onSearch={onQuery}
        placeholder={`Cari ${config.noun}`}
        status={{
          value: scope,
          onChange: onScope,
          label: `Status ${config.noun}`,
          options: [
            { value: "active", label: "Aktif", count: activeCount },
            { value: "archived", label: "Arsip", count: archivedCount },
          ],
        }}
        filters={config.filters}
        actions={viewMenu}
      />
      <DataGrid
        grid={grid}
        caption={`Daftar ${config.noun}`}
        rowKey={(r) => r.id}
        selected={canWrite ? selected : undefined}
        onSelect={canWrite ? onSelect : undefined}
        onOpen={(r) => onOpen(r.id)}
        onClearFilters={() => onQuery("")}
        empty={emptyNode}
        rowMenu={(r) => (
          <CrudRowMenu
            row={r}
            config={config}
            canWrite={canWrite}
            onOpen={onOpen}
            onAskDelete={onAskDelete}
          />
        )}
      />
    </Card>
  );
}

function CrudBulkBar<T extends CrudEntity>({
  config,
  selected,
  scope,
  onClear,
  onAskDelete,
}: {
  config: CrudConfig<T>;
  selected: Set<string>;
  scope: "active" | "archived";
  onClear: () => void;
  onAskDelete: (ids: string[]) => void;
}) {
  const archiveNext = scope === "active";
  return (
    <BulkBar
      count={selected.size}
      noun={`${config.noun} dipilih`}
      onClear={onClear}
      actions={
        <>
          <Button
            size="sm"
            onClick={() => {
              for (const id of selected) config.store.onArchive?.(id, archiveNext);
              toast.success(
                `${String(selected.size)} ${config.noun} ${archiveNext ? "diarsipkan" : "aktif lagi"}`,
              );
              onClear();
            }}
          >
            {archiveNext ? (
              <>
                <ArchiveBoxIcon />
                Arsipkan
              </>
            ) : (
              <>
                <ArrowUturnLeftIcon />
                Aktifkan
              </>
            )}
          </Button>
          <Button size="sm" variant="danger" onClick={() => onAskDelete([...selected])}>
            <TrashIcon />
            Hapus
          </Button>
        </>
      }
    />
  );
}

function removeCrudRows<T extends CrudEntity>(config: CrudConfig<T>, rows: T[], ids: string[]) {
  const kept = ids
    .map((id) => rows.find((r) => r.id === id))
    .filter((r): r is T => Boolean(r && config.keeps?.(r)));
  for (const r of kept) config.store.onArchive?.(r.id, true);
  const removable = ids.filter((id) => !kept.some((k) => k.id === id));
  const gone = config.store.onRemove?.(removable) ?? [];
  const single = ids.length === 1 ? rows.find((r) => r.id === ids[0]) : undefined;
  const label = single ? config.name(single) : `${String(ids.length)} ${config.noun}`;
  const firstKept = kept[0];
  toast(kept.length > 0 && gone.length === 0 ? `${label} diarsipkan` : `${label} dihapus`, {
    description: firstKept ? config.keeps?.(firstKept) : undefined,
    action: {
      label: "Urungkan",
      onClick: () => {
        config.store.onRestore?.(gone);
        for (const r of kept) config.store.onArchive?.(r.id, false);
      },
    },
  });
}

function saveCrudRow<T extends CrudEntity>(
  config: CrudConfig<T>,
  values: Record<string, string>,
  creating: boolean,
  open: T | undefined,
  onCreated: (id: string) => void,
) {
  const raw = Object.fromEntries(
    config.fields
      .filter((f) => !f.computed)
      .map((f) => [f.key, f.kind === "number" ? Number(values[f.key] || 0) : values[f.key]]),
  );
  const patch = {
    ...raw,
    ...config.parse?.(values, creating ? undefined : open),
  } as Partial<T>;
  if (creating) {
    const made = config.store.onCreate?.({ ...config.blank(), ...patch });
    if (made) {
      toast.success(`${config.name(made)} ditambahkan`, {
        description: config.afterCreate?.(made),
      });
      onCreated(made.id);
    }
    return;
  }
  if (open) {
    config.store.onUpdate?.(open.id, patch);
    toast.success("Perubahan disimpan");
  }
}

function CrudRecordExtra<T extends CrudEntity>({
  config,
  row,
  canWrite,
}: {
  config: CrudConfig<T>;
  row: T;
  canWrite: boolean;
}) {
  return (
    <>
      {config.related?.(row)}
      {canWrite && (
        <Button
          size="sm"
          variant={row.archived ? "secondary" : "ghost"}
          className="self-start"
          onClick={() => config.store.onArchive?.(row.id, !row.archived)}
        >
          {row.archived ? (
            <>
              <ArrowUturnLeftIcon />
              Aktifkan lagi
            </>
          ) : (
            <>
              <ArchiveBoxIcon />
              Arsipkan
            </>
          )}
        </Button>
      )}
    </>
  );
}

function CrudRecordPanel<T extends CrudEntity>({
  config,
  open,
  creating,
  canWrite,
  onClose,
  onSave,
  onRemove,
}: {
  config: CrudConfig<T>;
  open: T | undefined;
  creating: boolean;
  canWrite: boolean;
  onClose: () => void;
  onSave: (values: Record<string, string>) => void;
  onRemove: (ids: string[]) => void;
}) {
  const existing = creating ? undefined : open;
  const logEntries = existing && config.store.log ? config.store.log(existing.id) : [];
  const keptReason = existing ? config.keeps?.(existing) : undefined;
  const title = creating
    ? `${capitalize(config.noun)} baru`
    : existing
      ? config.name(existing)
      : "";
  const extra = useMemo(
    () =>
      existing ? <CrudRecordExtra config={config} row={existing} canWrite={canWrite} /> : undefined,
    [config, existing, canWrite],
  );

  return (
    <RecordSheet
      open={Boolean(open)}
      onOpenChange={(o) => !o && onClose()}
      creating={creating}
      title={title}
      description={existing ? config.sub?.(existing) : undefined}
      readOnly={canWrite ? undefined : "Jabatan Anda hanya bisa melihat data ini."}
      fields={buildRecordFields(config, open, creating)}
      history={logEntries.map((h, index) => ({
        key: `${h.at}-${String(index)}`,
        who: h.who,
        what: h.what,
        when: h.at,
        tone: h.tone,
      }))}
      onSave={canWrite ? onSave : undefined}
      onDelete={canWrite && existing ? () => onRemove([existing.id]) : undefined}
      deleteConsequence={
        keptReason ? `${keptReason} Data ini akan diarsipkan.` : config.consequence
      }
      extra={extra}
    />
  );
}

/**
 * A full CRUD page for one kind of record: page bar with export and create button, optional lead KPI/chart blocks,
 * list card with search, active/archived segmented tabs, column/density view menu, bulk archive/delete bar, and
 * RecordSheet detail/edit/history drawer.
 */
export function CrudPage<T extends CrudEntity>({
  config,
  readOnly,
}: {
  config: CrudConfig<T>;
  readOnly?: boolean;
}) {
  const canWrite = !readOnly;
  const rows = config.store.rows;
  const [query, setQuery] = useState("");
  const [scope, setScope] = useState<"active" | "archived">("active");
  const [openId, setOpenId] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  const [ask, setAsk] = useState<string[] | null>(null);

  const active = useMemo(() => rows.filter((r) => !r.archived), [rows]);
  const shown = useMemo(
    () => rows.filter((r) => (scope === "archived" ? Boolean(r.archived) : !r.archived)),
    [rows, scope],
  );
  const columns = useMemo(() => buildColumns(config), [config]);
  const searchIn = useMemo(
    () => ["_name", ...config.fields.filter((f) => f.column).map((f) => f.key)],
    [config.fields],
  );
  const grid = useGrid({
    rows: shown,
    columns,
    storageKey: `crud-${config.store.key}`,
    pageSize: 12,
    search: query,
    searchIn,
  });

  const creating = openId === "new";
  const open = creating ? ({ id: "", ...config.blank() } as T) : rows.find((r) => r.id === openId);

  const handleRemove = (ids: string[]) => {
    removeCrudRows(config, rows, ids);
    setSelected(new Set());
  };

  return (
    <Page>
      <PageHeader
        title={config.title}
        meta={config.meta?.(active)}
        actions={
          <>
            {config.actions}
            <ExportMenu
              subject={config.noun}
              filtered={grid.filtered}
              table={(only) => ({
                header: grid.columns.map((col) => col.label),
                rows: (only ? grid.view : shown).map((r) =>
                  grid.columns.map((col) => {
                    const v = col.value(r);
                    if (typeof v === "number") return v;
                    if (typeof v === "boolean") return v ? "Ya" : "Tidak";
                    return v ?? "";
                  }),
                ),
              })}
            />
            {canWrite && (
              <Button variant="primary" onClick={() => setOpenId("new")}>
                <PlusIcon />
                Tambah {config.noun}
              </Button>
            )}
          </>
        }
      />
      {config.lead?.(active)}
      <Block>
        <CrudGridCard
          config={config}
          grid={grid}
          query={query}
          onQuery={setQuery}
          scope={scope}
          onScope={setScope}
          activeCount={active.length}
          archivedCount={rows.length - active.length}
          canWrite={canWrite}
          selected={selected}
          onSelect={setSelected}
          onOpen={setOpenId}
          onCreate={() => setOpenId("new")}
          onAskDelete={setAsk}
        />
      </Block>
      {config.more?.(active)}
      <CrudBulkBar
        config={config}
        selected={selected}
        scope={scope}
        onClear={() => setSelected(new Set())}
        onAskDelete={setAsk}
      />
      <CrudDeleteDialog
        ask={ask}
        rows={rows}
        config={config}
        onClose={() => setAsk(null)}
        onConfirm={handleRemove}
      />
      <CrudRecordPanel
        config={config}
        open={open}
        creating={creating}
        canWrite={canWrite}
        onClose={() => setOpenId(null)}
        onSave={(values) => saveCrudRow(config, values, creating, open, setOpenId)}
        onRemove={handleRemove}
      />
    </Page>
  );
}

/** Small helpers for field rules shared by many records. */
export const RULES = {
  digits: (n: number, what: string) => (v: string) =>
    v && !new RegExp(`^\\d{${String(n)}}$`).test(v)
      ? `${what} terdiri dari ${String(n)} angka.`
      : null,
  phone: (v: string) =>
    v && !/^(\+62|0)8[\d-]{8,13}$/.test(v) ? "Nomor HP diawali 08 atau +628." : null,
  email: (v: string) =>
    v && !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(v) ? "Alamat email belum benar." : null,
  positive: (v: string) => (v && !(Number(v) > 0) ? "Isi angka lebih dari 0." : null),
};
