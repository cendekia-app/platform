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
import { Tabs, TabsList, TabsTrigger } from "@cendekia/ui/components/tabs";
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

const EMPTY_HISTORY: TrailEntry[] = [];

function RecordEditControl({
  field,
  value,
  error,
  onChange,
}: {
  field: RecordField;
  value: string;
  error?: string;
  onChange: (next: string) => void;
}) {
  const edit = field.edit;
  if (!edit) return null;
  if (edit.kind === "option") {
    return (
      <Select
        aria-label={field.label}
        value={value}
        options={edit.options ?? []}
        onValueChange={onChange}
      />
    );
  }
  if (edit.kind === "textarea") {
    return <Textarea value={value} onChange={(e) => onChange(e.target.value)} />;
  }
  return (
    <Input
      type={edit.kind}
      inputMode={edit.kind === "number" ? "numeric" : undefined}
      value={value}
      aria-invalid={error ? true : undefined}
      onChange={(e) => onChange(e.target.value)}
    />
  );
}

function RecordGroupSection({
  group,
  fields,
  editing,
  creating,
  draft,
  errors,
  onChangeField,
}: {
  group: string;
  fields: RecordField[];
  editing: boolean;
  creating: boolean;
  draft: Record<string, string>;
  errors: Record<string, string>;
  onChangeField: (id: string, value: string) => void;
}) {
  return (
    <section className="flex flex-col gap-3">
      <h3 className="text-xs font-medium text-muted-foreground">{group}</h3>
      {editing ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {fields.map((f) => {
            if (!f.edit) {
              return creating ? null : (
                <Field key={f.id} label={f.label} hint="Tidak bisa diubah di sini">
                  <Input value={f.value} disabled />
                </Field>
              );
            }
            return (
              <Field key={f.id} label={f.label} hint={f.hint} error={errors[f.id]}>
                <RecordEditControl
                  field={f}
                  value={draft[f.id] ?? ""}
                  error={errors[f.id]}
                  onChange={(v) => onChangeField(f.id, v)}
                />
              </Field>
            );
          })}
        </div>
      ) : (
        <dl className="grid gap-x-6 gap-y-3 rounded-xl bg-subtle p-4 sm:grid-cols-2">
          {fields.map((f) => (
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
  );
}

function validateRecordDraft(
  fields: RecordField[],
  draft: Record<string, string>,
): Record<string, string> {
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

function DeleteConfirmDialog({
  open,
  title,
  consequence,
  onOpenChange,
  onConfirm,
}: {
  open: boolean;
  title: ReactNode;
  consequence?: string;
  onOpenChange: (open: boolean) => void;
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
          <Button variant="danger" className="ml-auto" onClick={onConfirm}>
            <TrashIcon />
            Hapus
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

type RecordSheetProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: ReactNode;
  description?: ReactNode;
  fields: RecordField[];
  history?: TrailEntry[];
  onSave?: (values: Record<string, string>) => void;
  onDelete?: () => void;
  /** One sentence on what deleting also removes or keeps. */
  deleteConsequence?: string;
  /** Why the viewer cannot change this record (lapsed module, view-only role). */
  readOnly?: string;
  /** Extra content at the end of the detail tab (related items, a tip). */
  extra?: ReactNode;
  /** A new record: opens straight into the form, with no history or delete. */
  creating?: boolean;
};

function RecordSheetFooter({
  editing,
  creating,
  canEdit,
  hasDelete,
  onCancel,
  onSave,
  onStartEdit,
  onAskDelete,
}: {
  editing: boolean;
  creating: boolean;
  canEdit: boolean;
  hasDelete: boolean;
  onCancel: () => void;
  onSave: () => void;
  onStartEdit: () => void;
  onAskDelete: () => void;
}) {
  if (editing) {
    return (
      <>
        <Button variant="ghost" onClick={onCancel}>
          Batal
        </Button>
        <Button variant="primary" className="ml-auto" onClick={onSave}>
          {creating ? "Simpan" : "Simpan perubahan"}
        </Button>
      </>
    );
  }
  return (
    <>
      {canEdit && hasDelete && (
        <Button variant="danger" onClick={onAskDelete}>
          <TrashIcon />
          Hapus
        </Button>
      )}
      {canEdit && (
        <Button variant="primary" className="ml-auto" onClick={onStartEdit}>
          <PencilSquareIcon />
          Ubah
        </Button>
      )}
    </>
  );
}

function RecordSheetBody({
  creating,
  tab,
  onTab,
  readOnly,
  groups,
  fields,
  editing,
  draft,
  errors,
  onChangeField,
  extra,
  history,
}: {
  creating: boolean;
  tab: "detail" | "history";
  onTab: (next: "detail" | "history") => void;
  readOnly?: string;
  groups: string[];
  fields: RecordField[];
  editing: boolean;
  draft: Record<string, string>;
  errors: Record<string, string>;
  onChangeField: (id: string, value: string) => void;
  extra?: ReactNode;
  history: TrailEntry[];
}) {
  return (
    <div className="flex flex-col gap-5">
      {!creating && (
        <Tabs value={tab} onValueChange={(v) => onTab(v as "detail" | "history")}>
          <TabsList>
            <TabsTrigger value="detail">Detail</TabsTrigger>
            <TabsTrigger value="history">
              Riwayat
              {history.length > 0 && (
                <span className="ml-1.5 text-xs text-muted-foreground tabular">
                  {history.length}
                </span>
              )}
            </TabsTrigger>
          </TabsList>
        </Tabs>
      )}
      {readOnly && (
        <div className="flex items-center gap-2 rounded-lg bg-subtle px-3 py-2 text-xs text-muted-foreground ring-hairline">
          <LockClosedIcon aria-hidden="true" className="size-4 shrink-0 text-faint-foreground" />
          <span>{readOnly}</span>
        </div>
      )}
      {tab === "detail" &&
        groups.map((g) => (
          <RecordGroupSection
            key={g}
            group={g}
            fields={fields.filter((f) => f.group === g)}
            editing={editing}
            creating={creating}
            draft={draft}
            errors={errors}
            onChangeField={onChangeField}
          />
        ))}
      {tab === "detail" && !editing && extra}
      {tab === "history" &&
        (history.length > 0 ? (
          <Trail entries={history} />
        ) : (
          <p className="py-8 text-center text-sm text-muted-foreground">
            Belum ada perubahan sejak data dibuat.
          </p>
        ))}
    </div>
  );
}

function RecordSheetInner({
  open,
  onOpenChange,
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
  const [editing, setEditing] = useState(Boolean(creating));
  const [draft, setDraft] = useState<Record<string, string>>(() =>
    creating ? Object.fromEntries(fields.map((f) => [f.id, f.value])) : {},
  );
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [confirm, setConfirm] = useState(false);

  const startEdit = () => {
    setDraft(Object.fromEntries(fields.map((f) => [f.id, f.value])));
    setErrors({});
    setEditing(true);
    setTab("detail");
  };

  const handleFieldChange = (id: string, value: string) => {
    setDraft((prev) => ({ ...prev, [id]: value }));
    setErrors((prev) => {
      if (!(id in prev)) return prev;
      const { [id]: _removed, ...rest } = prev;
      return rest;
    });
  };

  const save = () => {
    const next = validateRecordDraft(fields, draft);
    setErrors(next);
    if (Object.keys(next).length > 0) return;
    onSave?.(draft);
    setEditing(false);
  };

  const groups = [...new Set(fields.map((f) => f.group))];
  const canEdit = !readOnly && Boolean(onSave);
  const asDialog = Boolean(creating) && fields.filter((f) => f.edit).length <= 8;

  const footer = (
    <RecordSheetFooter
      editing={editing}
      creating={Boolean(creating)}
      canEdit={canEdit}
      hasDelete={Boolean(onDelete)}
      onCancel={() => (creating ? onOpenChange(false) : setEditing(false))}
      onSave={save}
      onStartEdit={startEdit}
      onAskDelete={() => setConfirm(true)}
    />
  );

  const body = (
    <RecordSheetBody
      creating={Boolean(creating)}
      tab={tab}
      onTab={setTab}
      readOnly={readOnly}
      groups={groups}
      fields={fields}
      editing={editing}
      draft={draft}
      errors={errors}
      onChangeField={handleFieldChange}
      extra={extra}
      history={history}
    />
  );

  const Container = asDialog ? Dialog : Sheet;
  return (
    <>
      <Container open={open} onOpenChange={onOpenChange}>
        {asDialog ? (
          <DialogContent size="lg">
            <DialogHeader>
              <DialogTitle>{title}</DialogTitle>
              {description && <DialogDescription>{description}</DialogDescription>}
            </DialogHeader>
            <DialogBody>{body}</DialogBody>
            <DialogFooter>{footer}</DialogFooter>
          </DialogContent>
        ) : (
          <SheetContent width="lg">
            <SheetHeader>
              <SheetTitle>{title}</SheetTitle>
              {description && <SheetDescription>{description}</SheetDescription>}
            </SheetHeader>
            <SheetBody>{body}</SheetBody>
            <SheetFooter>{footer}</SheetFooter>
          </SheetContent>
        )}
      </Container>
      <DeleteConfirmDialog
        open={confirm}
        title={title}
        consequence={deleteConsequence}
        onOpenChange={setConfirm}
        onConfirm={() => {
          setConfirm(false);
          onOpenChange(false);
          onDelete?.();
        }}
      />
    </>
  );
}

/**
 * Detail drawer for one record: read first, edit on request, history on its own tab. Fields are grouped
 * (Identitas, Kelas, Wali) so a long record scans as short sections. Saving validates every field and
 * puts the message next to the field; deleting asks once, names what goes with the record, and the
 * caller offers "Urungkan" in the toast.
 */
export function RecordSheet(props: RecordSheetProps) {
  const sessionKey = `${String(props.open)}-${String(props.creating)}-${props.fields.map((f) => `${f.id}:${f.value}`).join("|")}`;
  return <RecordSheetInner key={sessionKey} {...props} />;
}
