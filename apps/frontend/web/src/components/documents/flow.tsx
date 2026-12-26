import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardDescription, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Cell } from "@cendekia/ui/components/table";
import {
  DocumentTextIcon,
  MagnifyingGlassIcon,
  PlusIcon,
  UsersIcon,
} from "@heroicons/react/20/solid";
import { DocumentDuplicateIcon } from "@heroicons/react/24/outline";
import { useEffect, useMemo, useRef, useState, type ComponentType } from "react";

import { ListCard } from "~/components/common/list-card";
import { StatusWord } from "~/components/common/status-word";
import { Block } from "~/components/page/page";

import { createDocument, type StartOptions } from "./actions";
import {
  documents,
  STATUS_WORD,
  useDocumentData,
  type DocCategory,
  type DocRecord,
  type DocumentStore,
} from "./model";
import { CATEGORIES, TEMPLATES, templateOf, type DocTemplate } from "./templates";
import { DocumentWorkspace } from "./workspace";

/** A draft to edit and the workspace that edits it, for a module that starts documents from its own buttons. */
export function useDocuments(store: DocumentStore = documents) {
  const [id, setId] = useState<string | null>(null);
  const data = useDocumentData();

  return {
    /** Starts a new draft from a template, with values the module already knows (a payment, a student). */
    start: (template: string, opts?: StartOptions) => {
      const known = opts?.number
        ? store.all().find((d) => d.template === template && d.number === opts.number)
        : undefined;
      setId((known ?? createDocument(template, { data, store, ...opts })).id);
    },
    open: setId,
    node: <DocumentWorkspace id={id} store={store} onClose={() => setId(null)} onSwitch={setId} />,
  };
}

function TemplateGrid({ list, onPick }: { list: DocTemplate[]; onPick: (t: DocTemplate) => void }) {
  return (
    <ul className="grid gap-2 @lg:grid-cols-2">
      {list.map((t) => (
        <li key={t.id}>
          <button
            type="button"
            onClick={() => onPick(t)}
            className="flex h-full w-full items-start gap-3 rounded-xl bg-card p-3 text-left shadow-raised transition-control outline-none hover:bg-subtle focus-visible:shadow-focus"
          >
            <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary-soft text-primary-ink">
              <DocumentTextIcon className="size-5" aria-hidden />
            </span>
            <span className="min-w-0 flex-1">
              <span className="block text-sm font-medium text-foreground">{t.name}</span>
              <span className="mt-0.5 block text-xs text-muted-foreground">{t.description}</span>
              <span className="mt-2 flex flex-wrap gap-1">
                <Badge>{t.category}</Badge>
                {t.approval ? (
                  <Badge tone="info">Perlu persetujuan</Badge>
                ) : (
                  <Badge tone="success">Terbit langsung</Badge>
                )}
                {t.bulk && (
                  <Badge>
                    <UsersIcon aria-hidden />
                    Satu kelas
                  </Badge>
                )}
              </span>
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}

/**
 * The primary action of a module page as a document flow. With one template the draft opens straight
 * away; with several, a picker comes first.
 */
export function documentFlow(opts: {
  templates?: string[];
  category?: DocCategory;
  title?: string;
  start?: StartOptions;
  store?: DocumentStore;
}): ComponentType<{ open: boolean; onOpenChange: (open: boolean) => void }> {
  const list = TEMPLATES.filter(
    (t) =>
      (!opts.templates || opts.templates.includes(t.id)) &&
      (!opts.category || t.category === opts.category),
  );
  const store = opts.store ?? documents;
  return function DocumentFlow({ open, onOpenChange }) {
    const [id, setId] = useState<string | null>(null);
    const data = useDocumentData();
    const made = useRef(false);
    const single = list.length === 1 ? list[0] : undefined;

    useEffect(() => {
      if (!open) {
        made.current = false;
        return;
      }
      if (single && !id && !made.current) {
        made.current = true;
        setId(createDocument(single.id, { data, store, ...opts.start }).id);
      }
    }, [open, single, id, data]);

    const close = () => {
      setId(null);
      onOpenChange(false);
    };

    return (
      <>
        {!single && (
          <Dialog
            open={open && !id}
            onOpenChange={(o) => {
              if (!o) close();
            }}
          >
            <DialogContent size="lg">
              <DialogHeader>
                <DialogTitle>{opts.title ?? "Buat dokumen"}</DialogTitle>
                <DialogDescription>
                  Pilih templat. Isian dari Data induk terisi sendiri, dan pratinjau tampil di
                  sebelahnya.
                </DialogDescription>
              </DialogHeader>
              <DialogBody className="@container max-h-96 overflow-y-auto">
                <TemplateGrid
                  list={list}
                  onPick={(t) => setId(createDocument(t.id, { data, store, ...opts.start }).id)}
                />
              </DialogBody>
            </DialogContent>
          </Dialog>
        )}
        <DocumentWorkspace id={open ? id : null} store={store} onClose={close} onSwitch={setId} />
      </>
    );
  };
}

const DOC_LIST_ICON = <DocumentDuplicateIcon />;

/** Documents of some templates as a searchable list; a row opens the document beside its preview. */
export function DocumentList({
  templates,
  title = "Dokumen",
  onOpen,
  rows: given,
  store = documents,
}: {
  templates?: string[];
  title?: string;
  onOpen: (id: string) => void;
  rows?: DocRecord[];
  store?: DocumentStore;
}) {
  const all = store.useAll();
  const rows = (given ?? all).filter(
    (d) => !d.archived && (!templates || templates.includes(d.template)),
  );
  return (
    <ListCard
      icon={DOC_LIST_ICON}
      title={title}
      rows={rows}
      text={(d) => `${d.title} ${d.number ?? ""} ${templateOf(d.template)?.name ?? ""}`}
      filters={[
        { label: "Semua", test: () => true },
        { label: "Draf", test: (d) => d.status === "draft" || d.status === "returned" },
        { label: "Menunggu", test: (d) => d.status === "review" },
        { label: "Disetujui", test: (d) => d.status === "approved" },
      ]}
      columns={[{ label: "Dokumen" }, { label: "Nomor" }, { label: "Diubah" }, { label: "Status" }]}
      row={(d) => (
        <tr key={d.id} className="cursor-pointer hover:bg-subtle" onClick={() => onOpen(d.id)}>
          <Cell>
            <button
              type="button"
              className="text-left outline-none focus-visible:underline"
              onClick={(e) => {
                e.stopPropagation();
                onOpen(d.id);
              }}
            >
              {d.title}
            </button>
            <span className="block text-xs text-muted-foreground">
              {templateOf(d.template)?.name}
              {d.bulk ? ` · ${d.bulk}` : ""}
            </span>
          </Cell>
          <Cell muted>{d.number ?? "-"}</Cell>
          <Cell muted>{d.updated}</Cell>
          <td>
            <StatusWord>{STATUS_WORD[d.status]}</StatusWord>
          </td>
        </tr>
      )}
    />
  );
}

/** Every template in one place, and every document the school has drafted or issued. */
export function DocumentLibrary({ store = documents }: { store?: DocumentStore }) {
  const [q, setQ] = useState("");
  const [cat, setCat] = useState<DocCategory | "all">("all");
  const docs = useDocuments(store);
  const list = useMemo(
    () =>
      TEMPLATES.filter(
        (t) =>
          (cat === "all" || t.category === cat) &&
          `${t.name} ${t.description}`.toLowerCase().includes(q.trim().toLowerCase()),
      ),
    [q, cat],
  );
  return (
    <>
      <Block>
        <Card>
          <CardHeader className="flex-row flex-wrap items-center gap-3 space-y-0">
            <span
              aria-hidden
              className="grid size-9 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised [&_svg]:size-5"
            >
              <PlusIcon />
            </span>
            <div className="min-w-48 flex-1">
              <CardTitle className="text-base">Buat dokumen</CardTitle>
              <CardDescription>
                Isi di kiri, hasil cetak di kanan. Nomor surat terbit otomatis saat disetujui.
              </CardDescription>
            </div>
            <div className="relative w-full sm:w-64">
              <MagnifyingGlassIcon
                aria-hidden
                className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-faint-foreground"
              />
              <Input
                value={q}
                onChange={(e) => setQ(e.target.value)}
                placeholder="Cari templat"
                aria-label="Cari templat"
                className="pl-9"
              />
            </div>
          </CardHeader>
          <div className="@container flex flex-col gap-3 px-6 pb-6">
            <Segmented
              label="Kategori dokumen"
              value={cat}
              onChange={setCat}
              options={[
                { value: "all", label: "Semua" },
                ...CATEGORIES.map((c) => ({ value: c, label: c })),
              ]}
            />
            {list.length > 0 ? (
              <TemplateGrid list={list} onPick={(t) => docs.start(t.id)} />
            ) : (
              <div className="flex items-center gap-3 rounded-lg bg-subtle p-4 text-sm text-muted-foreground">
                Tidak ada templat yang cocok.
                <Button
                  variant="link"
                  onClick={() => {
                    setQ("");
                    setCat("all");
                  }}
                >
                  Tampilkan semua
                </Button>
              </div>
            )}
          </div>
        </Card>
      </Block>
      <Block>
        <DocumentList title="Dokumen sekolah" store={store} onOpen={docs.open} />
      </Block>
      {docs.node}
    </>
  );
}
