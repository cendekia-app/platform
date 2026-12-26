import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@cendekia/ui/components/tabs";
import { Textarea } from "@cendekia/ui/components/textarea";
import { Trail, type TrailEntry } from "@cendekia/ui/components/timeline-trail";
import { LockClosedIcon, PencilSquareIcon, TrashIcon } from "@heroicons/react/20/solid";
import { useState, type ReactNode } from "react";

export type RecordField = {
  id: string;
  label: string;
  value: string;
  /** What the detail view shows when it differs from the raw value (a badge, a link). */
  display?: ReactNode;
  group: string;
  hint?: string;
  edit?: {
    kind: "text" | "tel" | "email" | "option" | "number" | "date" | "textarea";
    options?: { value: string; label: string }[];
    required?: boolean;
    validate?: (value: string) => string | null;
  };
};

type RecordSheetProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Optional stable ID so switching records resets the form without relying on `title` object identity. */
  recordKey?: string;
  title: ReactNode;
  description?: ReactNode;
  fields: RecordField[];
  history?: TrailEntry[];
  onSave?: (values: Record<string, string>) => Promise<void> | void;
  onDelete?: () => Promise<void> | void;
  /** One sentence on what deleting also removes or keeps. */
  deleteConsequence?: string;
  /** Why the viewer cannot change this record (lapsed module, view-only role). */
  readOnly?: string;
  /** Extra content at the end of the detail tab (related items, a tip). */
  extra?: ReactNode;
  /** A new record: opens straight into the form, with no history or delete. */
  creating?: boolean;
};

const EMPTY_HISTORY: TrailEntry[] = [];

function validateFields(fields: RecordField[], draft: Record<string, string>) {
  const next: Record<string, string> = {};
  for (const f of fields) {
    const v = (draft[f.id] ?? "").trim();
    if (f.edit?.required && !v) next[f.id] = `${f.label} wajib diisi.`;
    else if (f.edit?.validate) {
      const msg = f.edit.validate(v);
      if (msg) next[f.id] = msg;
    }
  }
  return next;
}

/**
 * Detail drawer for one record: read first, edit on request, history on its own tab. Short new
 * records open in a centered Dialog; existing or detailed records open in a Sheet.
 */
export function RecordSheet({
  open,
  onOpenChange,
  recordKey,
  title,
  description,
  fields,
  history = EMPTY_HISTORY,
  onSave,
  onDelete,
  deleteConsequence,
  readOnly,
  extra,
  creating,
}: RecordSheetProps) {
  const [tab, setTab] = useState<"detail" | "history">("detail");
  const [editing, setEditing] = useState(!!creating);
  const [draft, setDraft] = useState<Record<string, string>>(() =>
    creating ? Object.fromEntries(fields.map((f) => [f.id, f.value])) : {},
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [confirm, setConfirm] = useState(false);

  const resetToken = open ? `${recordKey ?? ""}|${String(!!creating)}` : "closed";
  const [prevToken, setPrevToken] = useState(resetToken);
  if (resetToken !== prevToken) {
    setPrevToken(resetToken);
    if (open) {
      setErrors({});
      setTab("detail");
      setEditing(!!creating);
      if (creating) setDraft(Object.fromEntries(fields.map((f) => [f.id, f.value])));
    }
  }

  const startEdit = () => {
    setDraft(Object.fromEntries(fields.map((f) => [f.id, f.value])));
    setErrors({});
    setEditing(true);
    setTab("detail");
  };

  const save = async () => {
    const next = validateFields(fields, draft);
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    await onSave?.(draft);
    setEditing(false);
  };

  const canEdit = !readOnly && !!onSave;
  const asDialog = !!creating && fields.filter((f) => f.edit).length <= 8;
  const handleDraftChange = (id: string, value: string) => {
    setDraft((d) => ({ ...d, [id]: value }));
    setErrors((e) => {
      const { [id]: _, ...rest } = e;
      return rest;
    });
  };
  const bodyProps = {
    creating,
    tab,
    onTab: setTab,
    history,
    readOnly,
    fields,
    editing,
    draft,
    errors,
    onDraftChange: handleDraftChange,
    extra,
  };
  const footerProps = {
    editing,
    creating,
    canEdit,
    hasDelete: !!onDelete,
    onCancel: () => (creating ? onOpenChange(false) : setEditing(false)),
    onSave: () => void save(),
    onStartEdit: startEdit,
    onRequestDelete: () => setConfirm(true),
  };

  return (
    <>
      <RecordSheetContainer
        asDialog={asDialog}
        open={open}
        onOpenChange={onOpenChange}
        title={title}
        description={description}
        bodyProps={bodyProps}
        footerProps={footerProps}
      />
      <RecordConfirmDialog
        open={confirm}
        onOpenChange={setConfirm}
        title={title}
        consequence={deleteConsequence}
        onConfirm={() => {
          setConfirm(false);
          onOpenChange(false);
          void onDelete?.();
        }}
      />
    </>
  );
}

function RecordSheetContainer({
  asDialog,
  open,
  onOpenChange,
  title,
  description,
  bodyProps,
  footerProps,
}: {
  asDialog: boolean;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: ReactNode;
  description?: ReactNode;
  bodyProps: Parameters<typeof RecordBody>[0];
  footerProps: Parameters<typeof RecordSheetFooter>[0];
}) {
  if (asDialog) {
    return (
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent size="lg">
          <DialogHeader>
            <DialogTitle>{title}</DialogTitle>
            {description && <DialogDescription>{description}</DialogDescription>}
          </DialogHeader>
          <DialogBody className="p-0">
            <RecordBody {...bodyProps} />
          </DialogBody>
          <DialogFooter>
            <RecordSheetFooter {...footerProps} />
          </DialogFooter>
        </DialogContent>
      </Dialog>
    );
  }
  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          {description && <SheetDescription>{description}</SheetDescription>}
        </SheetHeader>
        <SheetBody className="p-0">
          <RecordBody {...bodyProps} />
        </SheetBody>
        <SheetFooter>
          <RecordSheetFooter {...footerProps} />
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

function RecordSheetFooter({
  editing,
  creating,
  canEdit,
  hasDelete,
  onCancel,
  onSave,
  onStartEdit,
  onRequestDelete,
}: {
  editing: boolean;
  creating?: boolean;
  canEdit: boolean;
  hasDelete: boolean;
  onCancel: () => void;
  onSave: () => void;
  onStartEdit: () => void;
  onRequestDelete: () => void;
}) {
  if (editing) {
    return (
      <>
        <Button variant="ghost" onClick={onCancel}>
          Batal
        </Button>
        <Button variant="primary" className="sm:ml-auto" onClick={onSave}>
          {creating ? "Simpan" : "Simpan perubahan"}
        </Button>
      </>
    );
  }
  return (
    <>
      {canEdit && hasDelete && (
        <Button variant="danger" onClick={onRequestDelete}>
          <TrashIcon aria-hidden />
          Hapus
        </Button>
      )}
      {canEdit && (
        <Button variant="primary" className="sm:ml-auto" onClick={onStartEdit}>
          <PencilSquareIcon aria-hidden />
          Ubah
        </Button>
      )}
    </>
  );
}

function RecordBody({
  creating,
  tab,
  onTab,
  history,
  readOnly,
  fields,
  editing,
  draft,
  errors,
  onDraftChange,
  extra,
}: {
  creating?: boolean;
  tab: "detail" | "history";
  onTab: (tab: "detail" | "history") => void;
  history: TrailEntry[];
  readOnly?: string;
  fields: RecordField[];
  editing: boolean;
  draft: Record<string, string>;
  errors: Record<string, string>;
  onDraftChange: (id: string, value: string) => void;
  extra?: ReactNode;
}) {
  const groups = [...new Set(fields.map((f) => f.group))];

  const detailContent = (
    <div className="flex flex-col gap-5">
      {readOnly && (
        <output className="flex items-center gap-2 rounded-lg bg-subtle px-3 py-2 text-sm text-muted-foreground">
          <LockClosedIcon className="size-4 shrink-0 text-faint-foreground" aria-hidden />
          <span>{readOnly}</span>
        </output>
      )}
      {groups.map((g) => (
        <section key={g} className="flex flex-col gap-3">
          <h3 className="text-xs font-medium text-muted-foreground">{g}</h3>
          {editing ? (
            <RecordEditGrid
              fields={fields.filter((f) => f.group === g)}
              creating={creating}
              draft={draft}
              errors={errors}
              onDraftChange={onDraftChange}
            />
          ) : (
            <dl className="grid gap-x-6 gap-y-3 rounded-xl bg-subtle p-4 sm:grid-cols-2">
              {fields
                .filter((f) => f.group === g)
                .map((f) => (
                  <div key={f.id} className="min-w-0">
                    <dt className="text-xs text-muted-foreground">{f.label}</dt>
                    <dd className="mt-0.5 truncate text-sm font-medium tabular">
                      {f.display ??
                        (f.value || (
                          <span className="font-normal text-faint-foreground">Belum diisi</span>
                        ))}
                    </dd>
                  </div>
                ))}
            </dl>
          )}
        </section>
      ))}
      {!editing && extra}
    </div>
  );

  if (creating) {
    return <div className="flex flex-col gap-5 px-5 pt-4 pb-6">{detailContent}</div>;
  }

  return (
    <Tabs
      value={tab}
      onValueChange={(v) => onTab(v as "detail" | "history")}
      className="px-5 pt-2 pb-6"
    >
      <TabsList>
        <TabsTrigger value="detail">Detail</TabsTrigger>
        <TabsTrigger value="history">
          Riwayat
          {history.length > 0 && (
            <span className="rounded-full bg-muted px-1.5 py-0.5 text-xs leading-none text-muted-foreground tabular">
              {history.length}
            </span>
          )}
        </TabsTrigger>
      </TabsList>
      <TabsContent value="detail">{detailContent}</TabsContent>
      <TabsContent value="history">
        {history.length > 0 ? (
          <Trail entries={history} />
        ) : (
          <p className="py-8 text-center text-sm text-muted-foreground">
            Belum ada perubahan sejak data dibuat.
          </p>
        )}
      </TabsContent>
    </Tabs>
  );
}

function RecordEditGrid({
  fields,
  creating,
  draft,
  errors,
  onDraftChange,
}: {
  fields: RecordField[];
  creating?: boolean;
  draft: Record<string, string>;
  errors: Record<string, string>;
  onDraftChange: (id: string, value: string) => void;
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      {fields.map((f) => {
        if (!f.edit) {
          return creating ? null : (
            <Field key={f.id} label={f.label} hint="Tidak bisa diubah di sini">
              <Input value={f.value} disabled />
            </Field>
          );
        }
        const value = draft[f.id] ?? "";
        return (
          <Field key={f.id} label={f.label} hint={f.hint} error={errors[f.id]}>
            {f.edit.kind === "option" ? (
              <Select
                aria-label={f.label}
                value={value || undefined}
                options={f.edit.options ?? []}
                onValueChange={(v) => onDraftChange(f.id, v)}
              />
            ) : f.edit.kind === "textarea" ? (
              <Textarea value={value} onChange={(e) => onDraftChange(f.id, e.target.value)} />
            ) : (
              <Input
                type={f.edit.kind}
                inputMode={f.edit.kind === "number" ? "numeric" : undefined}
                value={value}
                aria-invalid={!!errors[f.id] || undefined}
                onChange={(e) => onDraftChange(f.id, e.target.value)}
              />
            )}
          </Field>
        );
      })}
    </div>
  );
}

function RecordConfirmDialog({
  open,
  onOpenChange,
  title,
  consequence,
  onConfirm,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: ReactNode;
  consequence?: string;
  onConfirm: () => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="sm">
        <DialogHeader>
          <DialogTitle>Hapus {title}?</DialogTitle>
          {consequence && <DialogDescription>{consequence}</DialogDescription>}
        </DialogHeader>
        <DialogBody>
          <p className="text-sm text-muted-foreground">
            Anda bisa mengurungkannya dalam beberapa detik setelah menghapus.
          </p>
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            Batal
          </Button>
          <Button variant="danger" className="sm:ml-auto" onClick={onConfirm}>
            <TrashIcon aria-hidden />
            Hapus
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
