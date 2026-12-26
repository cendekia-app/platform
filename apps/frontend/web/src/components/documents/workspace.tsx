import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Dialog, DialogContent, DialogTitle } from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { Switch } from "@cendekia/ui/components/switch";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@cendekia/ui/components/tabs";
import { Textarea } from "@cendekia/ui/components/textarea";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowUturnLeftIcon,
  CheckBadgeIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  DocumentDuplicateIcon,
  MagnifyingGlassMinusIcon,
  MagnifyingGlassPlusIcon,
  PaperAirplaneIcon,
  PrinterIcon,
  XMarkIcon,
} from "@heroicons/react/20/solid";
import { useEffect, useId, useMemo, useState, type CSSProperties, type ReactNode } from "react";
import { createPortal } from "react-dom";
import useMeasure from "react-use-measure";
import { toast } from "sonner";

import { Notice } from "~/components/common/notice";
import { StatusWord } from "~/components/common/status-word";
import { StudentPicker } from "~/components/common/student-picker";

import {
  approveDocument,
  reviseDocument,
  saveVersion,
  submitDocument,
  verifyCode,
} from "./actions";
import {
  changedKeys,
  documents,
  stamp,
  STATUS_WORD,
  useDocumentData,
  useDocumentLog,
  type DocContextData,
  type DocLayout,
  type DocRecord,
  type DocumentStore,
  type Values,
} from "./model";
import { Sheet } from "./paper";
import {
  DocumentBody,
  draftNumber,
  rosterFor,
  templateOf,
  type DocTemplate,
  type Field as TemplateField,
  type RenderContext,
} from "./templates";

const MM = 96 / 25.4;
const sheetWidth = (t: DocTemplate, layout: DocLayout) =>
  (t.orientation === "landscape" ? 297 : layout.paper === "f4" ? 215 : 210) * MM;
const pageSize = (t: DocTemplate, layout: DocLayout) =>
  t.orientation === "landscape"
    ? "A4 landscape"
    : layout.paper === "f4"
      ? "215mm 330mm"
      : "A4 portrait";

const ZOOMS = [0.5, 0.67, 0.75, 0.9, 1, 1.25, 1.5];

/**
 * Side-by-side document workspace: form on the left, live printable sheet on the right (toggled
 * on phones). Every change autosaves to the draft store.
 */
export function DocumentWorkspace({
  id,
  onClose,
  onSwitch,
  store = documents,
}: {
  id: string | null;
  onClose: () => void;
  onSwitch?: (id: string) => void;
  store?: DocumentStore;
}) {
  const all = store.useAll();
  const doc = id ? all.find((d) => d.id === id) : undefined;
  const template = doc ? templateOf(doc.template) : undefined;

  return (
    <Dialog open={!!doc && !!template} onOpenChange={(o) => !o && onClose()}>
      <DialogContent
        size="full"
        aria-describedby={undefined}
        onEscapeKeyDown={(e) => {
          if (document.body.classList.contains("doc-printing")) e.preventDefault();
        }}
      >
        {doc && template && (
          <Editor
            key={doc.id}
            doc={doc}
            template={template}
            store={store}
            onClose={onClose}
            onSwitch={onSwitch}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}

function Editor({
  doc,
  template: t,
  store,
  onClose,
  onSwitch,
}: {
  doc: DocRecord;
  template: DocTemplate;
  store: DocumentStore;
  onClose: () => void;
  onSwitch?: (id: string) => void;
}) {
  const data = useDocumentData();
  const [values, setValues] = useState<Values>(doc.values);
  const [layout, setLayout] = useState<DocLayout>(doc.layout);
  const [bulk, setBulk] = useState<string | undefined>(doc.bulk);
  const [tab, setTab] = useState<"content" | "layout" | "history">("content");
  const [pane, setPane] = useState<"edit" | "preview">("edit");
  const [zoom, setZoom] = useState<number | "fit">("fit");
  const [page, setPage] = useState(0);
  const [printing, setPrinting] = useState(false);

  const locked = doc.status === "approved" || doc.status === "review";

  useDocumentEffects({
    docId: doc.id,
    template: t,
    data,
    store,
    values,
    layout,
    bulk,
    locked,
    printing,
    onPrintEnd: () => setPrinting(false),
    onPrintRequest: () => setPrinting(true),
  });

  const roster = useMemo(() => (t.bulk && bulk ? rosterFor(bulk, data) : []), [t.bulk, bulk, data]);
  const pages: Values[] = roster.length
    ? roster.map((s) => Object.assign({}, values, { student: s.id }))
    : [values];
  const current = Math.min(page, pages.length - 1);
  const ctx: RenderContext = {
    number: doc.number ?? draftNumber(t.series.format, t.series.code, data),
    layout,
    verified: doc.status === "approved" && layout.esign,
    code: verifyCode(doc.id),
    data,
  };
  const watermark = doc.status === "approved" ? undefined : "DRAF";

  const renderSheets = (list: Values[]) =>
    list.map((v, i) => (
      <Sheet
        // oxlint-disable-next-line react/no-array-index-key -- bulk printout pages ordered by roster
        key={i}
        layout={layout}
        orientation={t.orientation}
        watermark={watermark}
        school={data.school}
      >
        <DocumentBody template={t} values={v} ctx={ctx} />
      </Sheet>
    ));

  return (
    <>
      <WorkspaceHeader
        doc={doc}
        template={t}
        title={t.title(values, data)}
        onClose={onClose}
        onPrint={() => setPrinting(true)}
        onWithdraw={() => {
          store.update(doc.id, { status: "draft" }, "menarik pengajuan", data.actorName);
          toast("Pengajuan ditarik, dokumen kembali jadi draf");
        }}
        onPrimary={() =>
          runPrimaryAction({ doc, template: t, data, store, values, layout, bulk, onSwitch })
        }
      />
      <EditorMobileTabs pane={pane} onChange={setPane} />
      <div className="flex min-h-0 flex-1">
        <EditorSidebar
          doc={doc}
          template={t}
          store={store}
          data={data}
          values={values}
          layout={layout}
          bulk={bulk}
          tab={tab}
          locked={locked}
          hiddenOnMobile={pane === "preview"}
          onTabChange={setTab}
          onValueChange={(key, value) => setValues((v) => ({ ...v, [key]: value }))}
          onBulkChange={(c) => {
            setBulk(c);
            setPage(0);
          }}
          onLayoutChange={setLayout}
          onRestore={setValues}
        />

        <PreviewPane
          hiddenOnMobile={pane === "edit"}
          template={t}
          layout={layout}
          zoom={zoom}
          onZoomChange={setZoom}
          current={current}
          totalPages={pages.length}
          onPageChange={setPage}
        >
          {renderSheets([pages[current]!])}
        </PreviewPane>
      </div>

      {printing &&
        createPortal(<div className="doc-print">{renderSheets(pages)}</div>, document.body)}
    </>
  );
}

function EditorMobileTabs({
  pane,
  onChange,
}: {
  pane: "edit" | "preview";
  onChange: (next: "edit" | "preview") => void;
}) {
  return (
    <div className="border-b bg-card px-3 py-2 lg:hidden">
      <Segmented
        fill
        label="Tampilan dokumen"
        value={pane}
        onChange={onChange}
        options={[
          { value: "edit", label: "Isi dokumen" },
          { value: "preview", label: "Pratinjau" },
        ]}
      />
    </div>
  );
}

function runPrimaryAction({
  doc,
  template: t,
  data,
  store,
  values,
  layout,
  bulk,
  onSwitch,
}: {
  doc: DocRecord;
  template: DocTemplate;
  data: DocContextData;
  store: DocumentStore;
  values: Values;
  layout: DocLayout;
  bulk?: string;
  onSwitch?: (id: string) => void;
}) {
  if (doc.status === "approved") {
    const copy = reviseDocument(doc.id, data.actorName, store);
    if (copy) {
      toast.success("Draf revisi dibuat", {
        description: "Dokumen yang sudah disetujui tetap tersimpan apa adanya.",
      });
      onSwitch?.(copy.id);
    }
    return;
  }
  store.update(
    doc.id,
    { values, layout, bulk, title: t.title(values, data), updated: stamp(), rev: Date.now() },
    "menyimpan draf",
    data.actorName,
  );
  if (t.approval) {
    submitDocument(doc.id, data.actorName, store);
    toast.success("Diajukan ke kepala sekolah", {
      description: "Nomor surat terbit setelah disetujui di Persetujuan.",
    });
  } else {
    approveDocument(doc.id, "Kepala sekolah", data, store);
    toast.success("Dokumen diterbitkan", {
      description: `Nomor ${store.get(doc.id)?.number ?? ""}`,
    });
  }
}

function useDocumentEffects({
  docId,
  template: t,
  data,
  store,
  values,
  layout,
  bulk,
  locked,
  printing,
  onPrintEnd,
  onPrintRequest,
}: {
  docId: string;
  template: DocTemplate;
  data: DocContextData;
  store: DocumentStore;
  values: Values;
  layout: DocLayout;
  bulk?: string;
  locked: boolean;
  printing: boolean;
  onPrintEnd: () => void;
  onPrintRequest: () => void;
}) {
  useEffect(() => {
    if (locked) return undefined;
    const timer = setTimeout(() => {
      const saved = store.get(docId);
      if (
        saved &&
        JSON.stringify([saved.values, saved.layout, saved.bulk]) ===
          JSON.stringify([values, layout, bulk])
      ) {
        return;
      }
      store.update(
        docId,
        { values, layout, bulk, title: t.title(values, data), updated: stamp(), rev: Date.now() },
        "menyimpan draf",
        data.actorName,
      );
    }, 600);
    return () => clearTimeout(timer);
  }, [values, layout, bulk, locked, docId, t, data, store]);

  useEffect(() => {
    if (!printing) return undefined;
    const style = document.createElement("style");
    style.textContent = `@page { size: ${pageSize(t, layout)}; margin: 0; }`;
    document.head.appendChild(style);
    document.body.classList.add("doc-printing");
    const done = () => {
      document.body.classList.remove("doc-printing");
      style.remove();
      onPrintEnd();
    };
    window.addEventListener("afterprint", done, { once: true });
    const frame = requestAnimationFrame(() => window.print());
    return () => {
      cancelAnimationFrame(frame);
      window.removeEventListener("afterprint", done);
      document.body.classList.remove("doc-printing");
      style.remove();
    };
  }, [printing, t, layout, onPrintEnd]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "p") {
        e.preventDefault();
        onPrintRequest();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onPrintRequest]);
}

function EditorSidebar({
  doc,
  template: t,
  store,
  data,
  values,
  layout,
  bulk,
  tab,
  locked,
  hiddenOnMobile,
  onTabChange,
  onValueChange,
  onBulkChange,
  onLayoutChange,
  onRestore,
}: {
  doc: DocRecord;
  template: DocTemplate;
  store: DocumentStore;
  data: DocContextData;
  values: Values;
  layout: DocLayout;
  bulk?: string;
  tab: "content" | "layout" | "history";
  locked: boolean;
  hiddenOnMobile: boolean;
  onTabChange: (tab: "content" | "layout" | "history") => void;
  onValueChange: (key: string, value: string) => void;
  onBulkChange: (bulk?: string) => void;
  onLayoutChange: (layout: DocLayout) => void;
  onRestore: (values: Values) => void;
}) {
  return (
    <aside
      className={cn(
        "flex min-h-0 w-full flex-col border-r bg-card lg:w-96 lg:shrink-0",
        hiddenOnMobile && "hidden lg:flex",
      )}
    >
      <Tabs
        value={tab}
        onValueChange={(v) => onTabChange(v as "content" | "layout" | "history")}
        className="flex min-h-0 flex-1 flex-col gap-0"
      >
        <div className="px-4 pt-2">
          <TabsList>
            <TabsTrigger value="content">Isi</TabsTrigger>
            <TabsTrigger value="layout">Tata letak</TabsTrigger>
            <TabsTrigger value="history">
              Riwayat
              {doc.versions.length > 0 && (
                <span className="rounded-full bg-muted px-1.5 py-0.5 text-xs leading-none text-muted-foreground tabular">
                  {doc.versions.length}
                </span>
              )}
            </TabsTrigger>
          </TabsList>
        </div>
        <div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4">
          {doc.status === "returned" && doc.reason && (
            <Notice tone="warning" title="Dikembalikan kepala sekolah">
              {doc.reason}
            </Notice>
          )}
          {locked && (
            <Notice
              title={
                doc.status === "review"
                  ? "Menunggu persetujuan, isi dikunci"
                  : "Sudah disetujui, buat revisi untuk mengubah"
              }
            />
          )}
          <TabsContent value="content" className="flex flex-col gap-4">
            <ContentForm
              template={t}
              data={data}
              values={values}
              set={onValueChange}
              locked={locked}
              bulk={bulk}
              setBulk={onBulkChange}
            />
          </TabsContent>
          <TabsContent value="layout">
            <LayoutForm template={t} layout={layout} setLayout={onLayoutChange} locked={locked} />
          </TabsContent>
          <TabsContent value="history">
            <HistoryPane
              doc={doc}
              template={t}
              store={store}
              data={data}
              values={values}
              locked={locked}
              restore={onRestore}
            />
          </TabsContent>
        </div>
      </Tabs>
    </aside>
  );
}

function WorkspaceHeader({
  doc,
  template: t,
  title,
  onClose,
  onPrint,
  onWithdraw,
  onPrimary,
}: {
  doc: DocRecord;
  template: DocTemplate;
  title: string;
  onClose: () => void;
  onPrint: () => void;
  onWithdraw: () => void;
  onPrimary: () => void;
}) {
  return (
    <header className="flex items-center gap-2 border-b bg-card px-3 py-2 sm:gap-3 sm:px-4">
      <Tooltip content="Tutup, draf tetap tersimpan">
        <Button variant="ghost" size="icon-sm" aria-label="Tutup" onClick={onClose}>
          <XMarkIcon />
        </Button>
      </Tooltip>
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2">
          <DialogTitle className="truncate text-sm font-semibold text-foreground">
            {title}
          </DialogTitle>
          <StatusWord>{STATUS_WORD[doc.status]}</StatusWord>
        </div>
        <p className="truncate text-xs text-muted-foreground">
          {t.name} · {doc.number ? `Nomor ${doc.number}` : "Nomor terbit saat disetujui"} · disimpan{" "}
          {doc.updated}
        </p>
      </div>
      <Button variant="secondary" size="sm" onClick={onPrint}>
        <PrinterIcon aria-hidden />
        <span className="hidden sm:inline">Cetak atau simpan PDF</span>
      </Button>
      {doc.status === "review" ? (
        <Button variant="secondary" size="sm" onClick={onWithdraw}>
          <ArrowUturnLeftIcon aria-hidden />
          <span className="hidden sm:inline">Tarik ke draf</span>
        </Button>
      ) : (
        <Button variant="primary" size="sm" onClick={onPrimary}>
          {doc.status === "approved" ? (
            <>
              <DocumentDuplicateIcon aria-hidden />
              Buat revisi
            </>
          ) : t.approval ? (
            <>
              <PaperAirplaneIcon aria-hidden />
              Ajukan <span className="hidden sm:inline">persetujuan</span>
            </>
          ) : (
            <>
              <CheckBadgeIcon aria-hidden />
              Terbitkan
            </>
          )}
        </Button>
      )}
    </header>
  );
}

function PreviewPane({
  hiddenOnMobile,
  template,
  layout,
  zoom,
  onZoomChange,
  current,
  totalPages,
  onPageChange,
  children,
}: {
  hiddenOnMobile: boolean;
  template: DocTemplate;
  layout: DocLayout;
  zoom: number | "fit";
  onZoomChange: (z: number | "fit") => void;
  current: number;
  totalPages: number;
  onPageChange: (p: number) => void;
  children: ReactNode;
}) {
  const [ref, bounds] = useMeasure();
  const fit = bounds.width
    ? Math.max(0.3, Math.min(1.25, (bounds.width - 48) / sheetWidth(template, layout)))
    : 0.75;
  const scale = zoom === "fit" ? fit : zoom;

  return (
    <section
      className={cn(
        "flex min-h-0 min-w-0 flex-1 flex-col bg-muted",
        hiddenOnMobile && "hidden lg:flex",
      )}
      aria-label="Pratinjau dokumen"
    >
      <div className="flex items-center gap-1 border-b bg-card px-3 py-1.5">
        <Tooltip content="Perkecil">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Perkecil"
            onClick={() =>
              onZoomChange(ZOOMS.toReversed().find((z) => z < scale - 0.01) ?? ZOOMS[0]!)
            }
          >
            <MagnifyingGlassMinusIcon />
          </Button>
        </Tooltip>
        <span className="w-12 text-center text-xs text-muted-foreground tabular">
          {Math.round(scale * 100)}%
        </span>
        <Tooltip content="Perbesar">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="Perbesar"
            onClick={() =>
              onZoomChange(ZOOMS.find((z) => z > scale + 0.01) ?? ZOOMS[ZOOMS.length - 1]!)
            }
          >
            <MagnifyingGlassPlusIcon />
          </Button>
        </Tooltip>
        <Button
          variant="ghost"
          size="xs"
          disabled={zoom === "fit"}
          onClick={() => onZoomChange("fit")}
        >
          Pas lebar
        </Button>
        {totalPages > 1 && (
          <div className="ml-auto flex items-center gap-1">
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Murid sebelumnya"
              disabled={current === 0}
              onClick={() => onPageChange(current - 1)}
            >
              <ChevronLeftIcon />
            </Button>
            <span className="text-xs text-muted-foreground tabular">
              {current + 1} / {totalPages}
            </span>
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Murid berikutnya"
              disabled={current === totalPages - 1}
              onClick={() => onPageChange(current + 1)}
            >
              <ChevronRightIcon />
            </Button>
          </div>
        )}
      </div>
      <div ref={ref} className="min-h-0 flex-1 overflow-auto p-6">
        <div
          className="doc-zoom doc-sheet-shadow mx-auto w-fit"
          style={{ "--zoom": scale } as CSSProperties}
        >
          {children}
        </div>
      </div>
    </section>
  );
}

function ContentForm({
  template: t,
  data,
  values,
  set,
  locked,
  bulk,
  setBulk,
}: {
  template: DocTemplate;
  data: DocContextData;
  values: Values;
  set: (k: string, v: string) => void;
  locked: boolean;
  bulk?: string;
  setBulk: (c?: string) => void;
}) {
  const bulkSwitchId = useId();
  const classes = useMemo(
    () =>
      data.rombels
        .filter((r) => !r.archived)
        .map((r) => r.name)
        .toSorted((a, b) => a.localeCompare(b, "id", { numeric: true })),
    [data.rombels],
  );
  const groups = [...new Set(t.fields.map((f) => f.group ?? ""))];

  return (
    <>
      {t.bulk && classes.length > 0 && (
        <div className="flex flex-col gap-3 rounded-lg bg-subtle p-3">
          <div className="flex items-center justify-between gap-3 text-sm font-medium">
            <label htmlFor={bulkSwitchId}>Cetak untuk satu kelas sekaligus</label>
            <Switch
              id={bulkSwitchId}
              checked={!!bulk}
              disabled={locked}
              onCheckedChange={(on) => setBulk(on ? classes[0] : undefined)}
            />
          </div>
          {bulk && (
            <>
              <Select
                aria-label="Rombel"
                value={bulk}
                disabled={locked}
                onValueChange={setBulk}
                options={classes.map((c) => ({ value: c, label: c }))}
              />
              <p className="text-xs text-muted-foreground">
                {rosterFor(bulk, data).length} lembar, satu per murid aktif. Isian lain berlaku
                untuk semua lembar.
              </p>
            </>
          )}
        </div>
      )}
      {groups.map((g) => (
        <fieldset key={g} className="flex flex-col gap-3" disabled={locked}>
          {g && <legend className="mb-1 text-xs font-medium text-muted-foreground">{g}</legend>}
          {t.fields
            .filter((f) => (f.group ?? "") === g)
            .filter((f) => !(f.kind === "student" && bulk))
            .map((f) => (
              <FieldInput
                key={f.key}
                field={f}
                data={data}
                classes={classes}
                value={values[f.key] ?? ""}
                onChange={(v) => set(f.key, v)}
                locked={locked}
              />
            ))}
        </fieldset>
      ))}
    </>
  );
}

function FieldInput({
  field: f,
  data,
  classes,
  value,
  onChange,
  locked,
}: {
  field: TemplateField;
  data: DocContextData;
  classes: string[];
  value: string;
  onChange: (v: string) => void;
  locked: boolean;
}) {
  if (f.kind === "student") {
    return (
      <Field label={f.label} hint={f.hint}>
        <StudentPicker
          students={data.students}
          classGroups={data.rombels.filter((r) => !r.archived)}
          value={value || undefined}
          onChange={(id) => onChange(id)}
          label={f.label}
          disabled={locked}
        />
      </Field>
    );
  }
  let control: ReactNode;
  switch (f.kind) {
    case "textarea":
      control = (
        <Textarea
          rows={4}
          value={value}
          placeholder={f.placeholder}
          onChange={(e) => onChange(e.target.value)}
        />
      );
      break;
    case "date":
      control = (
        <DatePicker
          label={f.label}
          value={value}
          today={data.todayIso}
          disabled={locked}
          onChange={onChange}
        />
      );
      break;
    case "select":
      control = (
        <Select
          aria-label={f.label}
          value={value || undefined}
          disabled={locked}
          onValueChange={onChange}
          options={(f.options ?? []).map((o) => ({ value: o, label: o }))}
        />
      );
      break;
    case "money":
      control = (
        <RupiahInput
          value={Number(value) || 0}
          disabled={locked}
          onValueChange={(n) => onChange(String(n))}
          aria-label={f.label}
        />
      );
      break;
    case "staff":
      control = (
        <Select
          aria-label={f.label}
          value={value || undefined}
          disabled={locked}
          onValueChange={onChange}
          options={data.staff
            .filter((p) => !p.archived)
            .map((p) => ({ value: p.id, label: `${p.name} · ${p.position}` }))}
        />
      );
      break;
    case "class":
      control = (
        <Select
          aria-label={f.label}
          value={value || undefined}
          disabled={locked}
          onValueChange={onChange}
          options={classes.map((c) => ({ value: c, label: c }))}
        />
      );
      break;
    default:
      control = (
        <Input
          value={value}
          placeholder={f.placeholder}
          onChange={(e) => onChange(e.target.value)}
        />
      );
  }
  return (
    <Field label={f.label} hint={f.hint}>
      {control}
    </Field>
  );
}

function LayoutForm({
  template: t,
  layout,
  setLayout,
  locked,
}: {
  template: DocTemplate;
  layout: DocLayout;
  setLayout: (l: DocLayout) => void;
  locked: boolean;
}) {
  const kopId = useId();
  const esignId = useId();
  const patch = (p: Partial<DocLayout>) => setLayout({ ...layout, ...p });
  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-between gap-3 text-sm font-medium">
        <label htmlFor={kopId}>Kop surat sekolah</label>
        <Switch
          id={kopId}
          checked={layout.kop}
          disabled={locked || t.orientation === "landscape"}
          onCheckedChange={(kop) => patch({ kop })}
        />
      </div>
      <div className="flex items-center justify-between gap-3 text-sm font-medium">
        <label htmlFor={esignId}>Tanda tangan elektronik setelah disetujui</label>
        <Switch
          id={esignId}
          checked={layout.esign}
          disabled={locked}
          onCheckedChange={(esign) => patch({ esign })}
        />
      </div>
      <Field label="Huruf">
        <Select
          aria-label="Huruf"
          value={layout.font}
          disabled={locked}
          onValueChange={(v) => patch({ font: v as DocLayout["font"] })}
          options={[
            { value: "times", label: "Times New Roman" },
            { value: "arial", label: "Arial" },
            { value: "bookman", label: "Bookman Old Style" },
          ]}
        />
      </Field>
      <Field
        label="Ukuran kertas"
        hint={t.orientation === "landscape" ? "Piagam selalu A4 mendatar." : undefined}
      >
        <Select
          aria-label="Ukuran kertas"
          value={layout.paper}
          disabled={locked || t.orientation === "landscape"}
          onValueChange={(v) => patch({ paper: v as DocLayout["paper"] })}
          options={[
            { value: "a4", label: "A4 (210 × 297 mm)" },
            { value: "f4", label: "F4 (215 × 330 mm)" },
          ]}
        />
      </Field>
      <Field label="Tembusan" hint="Satu penerima per baris. Kosongkan bila tidak ada.">
        <Textarea
          rows={3}
          value={layout.cc}
          disabled={locked}
          onChange={(e) => patch({ cc: e.target.value })}
        />
      </Field>
      <p className="text-xs text-muted-foreground">
        Kop, alamat, dan nama kepala sekolah diambil dari Data induk, jadi cukup diubah di sana
        sekali.
      </p>
    </div>
  );
}

function HistoryPane({
  doc,
  template: t,
  store,
  data,
  values,
  locked,
  restore,
}: {
  doc: DocRecord;
  template: DocTemplate;
  store: DocumentStore;
  data: DocContextData;
  values: Values;
  locked: boolean;
  restore: (v: Values) => void;
}) {
  const [note, setNote] = useState("");
  const log = useDocumentLog(store, doc.id);
  const label = (k: string) => t.fields.find((f) => f.key === k)?.label ?? k;
  const versions = doc.versions.toReversed();

  return (
    <div className="flex flex-col gap-4">
      {!locked && (
        <div className="flex gap-2">
          <Input
            value={note}
            placeholder="Catatan versi, mis. sesudah dicek wakasek"
            onChange={(e) => setNote(e.target.value)}
            aria-label="Catatan versi"
            className="flex-1"
          />
          <Button
            variant="secondary"
            disabled={!note.trim()}
            onClick={() => {
              store.update(doc.id, { values, rev: Date.now() }, "menyimpan draf", data.actorName);
              saveVersion(doc.id, note.trim(), data.actorName, store);
              setNote("");
              toast.success("Versi disimpan");
            }}
          >
            Simpan versi
          </Button>
        </div>
      )}
      {versions.length === 0 && (
        <p className="text-sm text-muted-foreground">
          Belum ada versi tersimpan. Versi tercatat saat disimpan, diajukan, atau disetujui.
        </p>
      )}
      <ol className="flex flex-col gap-2">
        {versions.map((v) => {
          const diff = changedKeys(v.values, values);
          return (
            <li key={v.n} className="flex items-start gap-3 rounded-lg bg-subtle p-3">
              <span className="grid size-6 shrink-0 place-items-center rounded-full bg-card text-xs font-semibold tabular">
                {v.n}
              </span>
              <div className="min-w-0 flex-1">
                <p className="text-sm font-medium text-foreground">{v.note}</p>
                <p className="text-xs text-muted-foreground">
                  {v.who} · {v.at}
                </p>
                <p className="mt-1 text-xs text-muted-foreground">
                  {diff.length
                    ? `Beda dengan isi sekarang: ${diff.map(label).join(", ")}`
                    : "Sama dengan isi sekarang"}
                </p>
              </div>
              {!locked && diff.length > 0 && (
                <Button
                  variant="ghost"
                  size="xs"
                  onClick={() => {
                    restore(v.values);
                    toast(`Isi versi ${v.n} dipulihkan`);
                  }}
                >
                  Pulihkan
                </Button>
              )}
            </li>
          );
        })}
      </ol>
      {log.length > 0 && (
        <div>
          <p className="mb-1 text-xs font-medium text-muted-foreground">Aktivitas</p>
          <ul className="flex flex-col gap-1 text-xs text-muted-foreground">
            {log
              .filter(
                (c, i, a) => !(c.what === "menyimpan draf" && a[i - 1]?.what === "menyimpan draf"),
              )
              .slice(0, 8)
              .map((c, i) => (
                // oxlint-disable-next-line react/no-array-index-key -- activity log entries
                <li key={i}>
                  {c.at} · {c.who} {c.what}
                </li>
              ))}
          </ul>
        </div>
      )}
    </div>
  );
}
