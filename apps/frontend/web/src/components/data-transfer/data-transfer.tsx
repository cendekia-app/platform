import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { GlyphTile } from "@cendekia/ui/components/icon-tile";
import { Menu, MenuContent, MenuItem, MenuLabel, MenuTrigger } from "@cendekia/ui/components/menu";
import { Segmented } from "@cendekia/ui/components/segmented";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import { Wizard } from "@cendekia/ui/components/wizard";
import { ArrowUpTrayIcon, ChevronDownIcon } from "@heroicons/react/20/solid";
import {
  CheckCircleIcon,
  DocumentArrowDownIcon,
  ExclamationTriangleIcon,
  TableCellsIcon,
} from "@heroicons/react/24/outline";
import { useState } from "react";
import { toast } from "sonner";

import { downloadTable, type ExportTable } from "~/lib/spreadsheet";

import { previewImport, type ImportPreview } from "./data-transfer-model";
import { ExportMenu } from "./export-menu";

/** Another source rows can come from (Dapodik, EMIS): joins file upload under one Impor menu. */
export type ImportSource = { label: string; onSelect: () => void };

export type ImportMode = "add" | "upsert";

/**
 * Impor and Ekspor for a page that manages a full table. Impor opens a three-step sheet: upload
 * the filled template, inspect the dry-run summary, then apply. Ekspor offers the current view or
 * every record as CSV, Excel, or PDF (`ExportMenu`).
 */
export function DataTransfer({
  entity,
  columns,
  readOnly,
  filtered,
  table,
  sources,
  onPreview,
  onImport,
}: {
  entity: string;
  columns: string[];
  readOnly?: boolean;
  filtered?: boolean;
  table?: (filtered: boolean) => ExportTable;
  sources?: ImportSource[];
  onPreview?: (file: File) => Promise<ImportPreview> | ImportPreview;
  onImport?: (file: File, mode: ImportMode, preview: ImportPreview) => Promise<void> | void;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      {!readOnly &&
        (sources?.length ? (
          <Menu>
            <MenuTrigger asChild>
              <Button>
                <ArrowUpTrayIcon aria-hidden />
                {m.kit_import()}
                <ChevronDownIcon aria-hidden className="-mr-1 text-faint-foreground" />
              </Button>
            </MenuTrigger>
            <MenuContent align="end" className="min-w-56">
              <MenuLabel>Sumber data</MenuLabel>
              <MenuItem onSelect={() => setOpen(true)}>
                <span className="flex-1">Berkas</span>
                <span className="text-xs text-faint-foreground">.csv .xlsx</span>
              </MenuItem>
              {sources.map((src) => (
                <MenuItem key={src.label} onSelect={src.onSelect}>
                  {src.label}
                </MenuItem>
              ))}
            </MenuContent>
          </Menu>
        ) : (
          <Button onClick={() => setOpen(true)}>
            <ArrowUpTrayIcon aria-hidden />
            {m.kit_import()}
          </Button>
        ))}
      <ExportMenu subject={entity} kind="data" filtered={filtered} table={table} />
      <ImportSheet
        open={open}
        onOpenChange={setOpen}
        entity={entity}
        columns={columns}
        onPreview={onPreview}
        onImport={onImport}
      />
    </>
  );
}

const IMPORT_STEPS = [
  { key: "file", label: "Berkas" },
  { key: "check", label: "Periksa" },
  { key: "apply", label: "Terapkan" },
];

function ImportSheet({
  open,
  onOpenChange,
  entity,
  columns,
  onPreview,
  onImport,
}: {
  open: boolean;
  onOpenChange: (o: boolean) => void;
  entity: string;
  columns: string[];
  onPreview?: (file: File) => Promise<ImportPreview> | ImportPreview;
  onImport?: (file: File, mode: ImportMode, preview: ImportPreview) => Promise<void> | void;
}) {
  const ctrl = useImportController({ columns, entity, onOpenChange, onPreview, onImport });

  return (
    <Sheet
      open={open}
      onOpenChange={(o) => {
        onOpenChange(o);
        if (!o) ctrl.reset();
      }}
    >
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>Impor {entity}</SheetTitle>
        </SheetHeader>
        <SheetBody className="@container p-5">
          <Wizard
            steps={IMPORT_STEPS}
            current={ctrl.step}
            onStep={(i) => {
              void ctrl.goto(i);
            }}
            canNext={ctrl.step === 0 ? ctrl.files.length > 0 && !ctrl.pending : !ctrl.pending}
            busy={ctrl.pending}
            finishLabel={ctrl.preview ? `Impor ${ctrl.appliedCount} baris` : m.kit_import()}
            onFinish={() => {
              void ctrl.apply();
            }}
          >
            {ctrl.step === 0 && (
              <ImportUploadStep
                entity={entity}
                columns={columns}
                files={ctrl.files}
                onFiles={ctrl.setFiles}
              />
            )}
            {ctrl.step === 1 && ctrl.preview && <ImportCheckStep preview={ctrl.preview} />}
            {ctrl.step === 2 && ctrl.preview && (
              <ImportApplyStep
                mode={ctrl.mode}
                onMode={ctrl.setMode}
                appliedCount={ctrl.appliedCount}
                failed={ctrl.preview.failed}
                fileName={ctrl.files[0]?.name}
              />
            )}
          </Wizard>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function useImportController({
  columns,
  entity,
  onOpenChange,
  onPreview,
  onImport,
}: {
  columns: string[];
  entity: string;
  onOpenChange: (o: boolean) => void;
  onPreview?: (file: File) => Promise<ImportPreview> | ImportPreview;
  onImport?: (file: File, mode: ImportMode, preview: ImportPreview) => Promise<void> | void;
}) {
  const [step, setStep] = useState(0);
  const [files, setFiles] = useState<File[]>([]);
  const [mode, setMode] = useState<ImportMode>("upsert");
  const [preview, setPreview] = useState<ImportPreview>();
  const [pending, setPending] = useState(false);

  const reset = () => {
    setStep(0);
    setFiles([]);
    setPreview(undefined);
    setMode("upsert");
    setPending(false);
  };

  const goto = async (i: number) => {
    const file = files[0];
    if (i === 1 && file) {
      setPending(true);
      try {
        const result = onPreview
          ? await onPreview(file)
          : previewImport(file.name, file.size, columns.length);
        setPreview(result);
        setStep(i);
      } catch {
        toast.error("Berkas belum dapat diperiksa", {
          description: "Pastikan format CSV atau Excel sesuai templat.",
        });
      } finally {
        setPending(false);
      }
      return;
    }
    setStep(i);
  };

  const apply = async () => {
    const file = files[0];
    if (!preview || !file || pending) return;
    setPending(true);
    try {
      await onImport?.(file, mode, preview);
      const count = mode === "add" ? preview.added : preview.added + preview.updated;
      toast.success(`${count} ${entity} diimpor`, {
        description: preview.failed
          ? `${preview.failed} baris gagal dikirim kembali sebagai berkas.`
          : "Semua baris masuk.",
      });
      onOpenChange(false);
      reset();
    } catch {
      toast.error("Impor belum berhasil", {
        description: "Periksa koneksi lalu coba lagi.",
      });
    } finally {
      setPending(false);
    }
  };

  const appliedCount = preview
    ? mode === "add"
      ? preview.added
      : preview.added + preview.updated
    : 0;

  return {
    step,
    files,
    setFiles,
    mode,
    setMode,
    preview,
    pending,
    appliedCount,
    reset,
    goto,
    apply,
  };
}

function ImportUploadStep({
  entity,
  columns,
  files,
  onFiles,
}: {
  entity: string;
  columns: string[];
  files: File[];
  onFiles: (files: File[]) => void;
}) {
  const downloadTemplate = () => {
    void downloadTable({ header: columns, rows: [] }, `Templat ${entity}`, "xlsx").then(
      () => toast.success("Templat diunduh", { description: `Templat ${entity}.xlsx` }),
      () => toast.error(m.kit_export_failed(), { description: m.kit_export_failed_hint() }),
    );
  };
  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center gap-3 rounded-xl bg-subtle p-3">
        <GlyphTile size="md">
          <TableCellsIcon />
        </GlyphTile>
        <div className="min-w-0 flex-1">
          <div className="text-sm font-medium">Templat {entity}</div>
          <div className="mt-1 flex flex-wrap gap-1">
            {columns.slice(0, 5).map((c) => (
              <Tag key={c}>{c}</Tag>
            ))}
            {columns.length > 5 && <Tag>+{columns.length - 5}</Tag>}
          </div>
        </div>
        <Button size="sm" onClick={downloadTemplate}>
          <DocumentArrowDownIcon aria-hidden />
          Templat
        </Button>
      </div>
      <FileDrop
        files={files}
        onFiles={onFiles}
        accept=".xlsx,.csv"
        hint="Excel atau CSV, maks. 10 MB"
      />
    </div>
  );
}

function ImportCheckStep({ preview }: { preview: ImportPreview }) {
  const stats = [
    { label: "Baru", value: preview.added },
    { label: "Diperbarui", value: preview.updated },
    { label: "Gagal", value: preview.failed },
  ];
  return (
    <div className="flex flex-col gap-4">
      <div className="grid grid-cols-3 overflow-hidden rounded-xl bg-subtle">
        {stats.map((s, i) => (
          <div key={s.label} className={i ? "border-l border-border px-4 py-3" : "px-4 py-3"}>
            <div className="text-xs text-muted-foreground">{s.label}</div>
            <div className="mt-1 text-2xl font-semibold tracking-tight tabular">{s.value}</div>
          </div>
        ))}
      </div>
      {preview.errors.length > 0 && (
        <ul className="flex flex-col divide-y divide-border rounded-xl ring-hairline">
          {preview.errors.map((e) => (
            <li
              key={`${e.row}-${e.column}`}
              className="flex items-center gap-3 px-3 py-2.5 text-sm"
            >
              <ExclamationTriangleIcon className="size-4 shrink-0 text-warning" aria-hidden />
              <span className="w-16 shrink-0 text-muted-foreground tabular">Baris {e.row}</span>
              <span className="min-w-0 flex-1 truncate">{e.problem}</span>
              <Badge tone="warning">{e.column}</Badge>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function ImportApplyStep({
  mode,
  onMode,
  appliedCount,
  failed,
  fileName,
}: {
  mode: ImportMode;
  onMode: (mode: ImportMode) => void;
  appliedCount: number;
  failed: number;
  fileName?: string;
}) {
  return (
    <div className="flex flex-col gap-4">
      <Segmented
        label="Mode impor"
        value={mode}
        onChange={onMode}
        options={[
          { value: "upsert", label: "Tambah dan perbarui" },
          { value: "add", label: "Hanya tambah" },
        ]}
      />
      <div className="flex items-center gap-3 rounded-xl bg-subtle p-3 text-sm">
        <CheckCircleIcon className="size-5 shrink-0 text-success" aria-hidden />
        <span className="min-w-0 flex-1">
          {appliedCount} baris diterapkan, {failed} dilewati
        </span>
        {fileName && <Tag>{fileName}</Tag>}
      </div>
    </div>
  );
}
