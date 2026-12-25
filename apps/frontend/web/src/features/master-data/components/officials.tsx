import {
  OfficialIdentifierKind,
  type OfficialAppointment,
  type UnitProfileTimeZone,
} from "@cendekia/api-client/org";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { Tags } from "@cendekia/ui/components/tag";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { PencilSimpleIcon, PlusIcon, SignatureIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { ListState } from "~/components/directory/directory-card";
import { useNow } from "~/hooks";

import { appointments, staffOptions, writeOfficial, type Editor } from "../hooks/profile-api";
import { profileError, type ProfileAccess } from "../model/profile-form";

const positionLabel = { principal: m.school_principal, treasurer: m.school_treasurer };
function title(editor: Editor): string {
  switch (editor.kind) {
    case "new":
      return m.school_appoint({ position: positionLabel[editor.position]() });
    case "cancel":
      return m.school_confirm({ name: editor.row.name });
  }
  return m.school_correct({ name: editor.row.name });
}

export function Officials({
  unit,
  can,
  zone,
}: {
  unit: string;
  can: ProfileAccess;
  zone: UnitProfileTimeZone;
}) {
  const [editor, setEditor] = useState<Editor>();
  const list = useQuery({ queryKey: ["officials", unit], queryFn: () => appointments(unit) });
  const today = formatIsoDate(useNow(), { timeZone: zone });
  return (
    <Card>
      <CardHeader icon={<SignatureIcon />} title={m.school_officials()} />
      <ListState query={list}>
        {(all) => (
          <CardBody className="grid gap-6 @3xl:grid-cols-2">
            {(["principal", "treasurer"] as const).map((position) => {
              const rows = all
                .filter((r) => r.position === position && r.status === "active")
                .toSorted((a, b) => b.effectiveFrom.localeCompare(a.effectiveFrom));
              const add = { kind: "new", position } as const;
              return (
                <section key={position} className="flex min-w-0 flex-col gap-3">
                  <div className="flex min-h-9 flex-wrap items-center justify-between gap-2">
                    <h3 className="text-md font-semibold">{positionLabel[position]()}</h3>
                    {can.create && (
                      <Button aria-label={title(add)} onClick={() => setEditor(add)}>
                        <PlusIcon aria-hidden />
                        {m.school_appoint_action()}
                      </Button>
                    )}
                  </div>
                  {rows.length ? (
                    <ol className="divide-y rounded-lg shadow-control">
                      {rows.map((row) => (
                        <Appointment
                          key={row.id}
                          row={row}
                          today={today}
                          can={can}
                          open={setEditor}
                        />
                      ))}
                    </ol>
                  ) : (
                    <p className="text-sm text-muted-foreground">{m.school_empty()}</p>
                  )}
                </section>
              );
            })}
          </CardBody>
        )}
      </ListState>
      {editor && (
        <OfficialSheet
          unit={unit}
          editor={editor}
          today={today}
          staff={can.staff}
          close={() => setEditor(undefined)}
          refresh={() => list.refetch()}
        />
      )}
    </Card>
  );
}

function Appointment({
  row,
  today,
  can,
  open,
}: {
  row: OfficialAppointment;
  today: string;
  can: ProfileAccess;
  open: (editor: Editor) => void;
}) {
  const correct = { kind: "correct", row } as const;
  const current = row.effectiveFrom <= today && (!row.effectiveTo || row.effectiveTo >= today);
  return (
    <li className="flex flex-wrap items-center gap-3 px-4 py-3 text-sm wrap-anywhere">
      <Avatar name={row.name} aria-hidden />
      <div className="min-w-40 flex-1">
        <p className="flex flex-wrap items-center gap-2">
          <span className="font-medium">{row.name}</span>
          {current && <Badge tone="success">{m.school_current()}</Badge>}
        </p>
        <Tags
          items={[
            m.school_since({ date: formatDate(new Date(row.effectiveFrom)) }),
            row.effectiveTo && m.school_until({ date: formatDate(new Date(row.effectiveTo)) }),
          ]}
        />
      </div>
      <div className="flex flex-wrap gap-1 empty:hidden">
        {can.correct && (
          <Button
            size="icon"
            variant="ghost"
            aria-label={title(correct)}
            onClick={() => open(correct)}
          >
            <PencilSimpleIcon aria-hidden />
          </Button>
        )}
        {can.cancel && row.effectiveFrom > today && (
          <Button onClick={() => open({ kind: "cancel", row })}>{m.school_cancel()}</Button>
        )}
      </div>
    </li>
  );
}

function OfficialSheet({
  unit,
  editor,
  today,
  staff,
  close,
  refresh,
}: {
  unit: string;
  editor: Editor;
  today: string;
  staff: boolean;
  close: () => void;
  refresh: () => Promise<unknown>;
}) {
  const row = editor.kind === "new" ? undefined : editor.row;
  const { errors, check, clear } = useFormCheck();
  const save = useMutation({
    mutationFn: (form: FormData) => writeOfficial(unit, editor, form),
    onSuccess: async () => {
      await refresh();
      close();
    },
  });
  const options = useQuery({
    queryKey: ["official-staff", unit],
    queryFn: () => staffOptions(unit),
    enabled: staff && !row,
  });
  return (
    <Dialog open onOpenChange={(open) => !open && !save.isPending && close()}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{title(editor)}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            className="flex flex-col gap-4"
            id="official-editor"
            noValidate
            onChange={clear}
            autoComplete="off"
            onSubmit={(e) => {
              e.preventDefault();
              if (check(e.currentTarget)) save.mutate(new FormData(e.currentTarget));
            }}
          >
            {editor.kind !== "cancel" && (
              <>
                <Field label={m.school_name()} error={errors.name}>
                  <Input name="name" required maxLength={200} defaultValue={row?.name} />
                </Field>
                {(!row || row.effectiveFrom > today) && (
                  <Field label={m.school_from()} error={errors.from}>
                    <DatePicker name="from" required defaultValue={row?.effectiveFrom} />
                  </Field>
                )}
                {!row && staff && (
                  <Field label={m.school_staff()} optional>
                    <Select
                      name="staff"
                      placeholder={m.group_prompt()}
                      options={(options.data ?? []).map((person) => ({
                        value: person.id,
                        label: person.fullName,
                      }))}
                    />
                  </Field>
                )}
                <div className="grid gap-4 sm:grid-cols-3">
                  <Field label={m.school_kind()}>
                    <Select
                      name="kind"
                      defaultValue={kinds[0]}
                      options={kinds.map((kind) => ({ value: kind, label: kind.toUpperCase() }))}
                    />
                  </Field>
                  <Field label={m.school_identifier()} optional className="sm:col-span-2">
                    <Input name="identifier" maxLength={30} />
                  </Field>
                </div>
                <Field label={m.school_evidence()} optional>
                  <Input name="evidence" maxLength={36} />
                </Field>
              </>
            )}
            {save.error && <Notice tone="danger" title={profileError(save.error)} />}
          </form>
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" disabled={save.isPending} onClick={close}>
            {m.period_cancel()}
          </Button>
          <Button
            variant={editor.kind === "cancel" ? "danger" : "primary"}
            className="sm:ml-auto"
            type="submit"
            form="official-editor"
            loading={save.isPending}
          >
            {editor.kind === "cancel" ? m.school_cancel() : m.period_save()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

const kinds = Object.values(OfficialIdentifierKind);
