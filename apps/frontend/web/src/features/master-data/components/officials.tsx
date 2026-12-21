import {
  OfficialIdentifierKind,
  type OfficialAppointment,
  type UnitProfileTimeZone,
} from "@cendekia/api-client/org";
import { formatDate, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogHeader,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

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
      <CardHeader title={m.school_officials()} />
      <CardBody>
        {list.isError ? (
          <Button onClick={() => void list.refetch()}>{m.period_retry()}</Button>
        ) : list.data ? (
          <div className="grid gap-5 lg:grid-cols-2">
            {(["principal", "treasurer"] as const).map((position) => {
              const rows = list.data
                .filter((r) => r.position === position && r.status === "active")
                .toSorted((a, b) => b.effectiveFrom.localeCompare(a.effectiveFrom));
              const add = { kind: "new", position } as const;
              return (
                <section key={position} className="grid content-start gap-3">
                  <h3 className="font-semibold">{positionLabel[position]()}</h3>
                  {rows.length ? (
                    <ol className="grid gap-4">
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
                    <p>{m.school_empty()}</p>
                  )}
                  {can.create && (
                    <Button
                      variant="secondary"
                      className="justify-self-start"
                      onClick={() => setEditor(add)}
                    >
                      {title(add)}
                    </Button>
                  )}
                </section>
              );
            })}
          </div>
        ) : (
          <p>{m.school_loading()}</p>
        )}
        {editor && (
          <OfficialDialog
            unit={unit}
            editor={editor}
            today={today}
            staff={can.staff}
            close={() => setEditor(undefined)}
            refresh={() => list.refetch()}
          />
        )}
      </CardBody>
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
  return (
    <li className="grid gap-1 border-l-2 border-primary pl-3 wrap-anywhere">
      <strong>{row.name}</strong>
      <p>{m.school_since({ date: formatDate(new Date(row.effectiveFrom)) })}</p>
      {row.effectiveTo && <p>{m.school_until({ date: formatDate(new Date(row.effectiveTo)) })}</p>}
      <div className="flex flex-wrap gap-2">
        {can.correct && (
          <Button variant="secondary" onClick={() => open(correct)}>
            {title(correct)}
          </Button>
        )}
        {can.cancel && row.effectiveFrom > today && (
          <Button variant="secondary" onClick={() => open({ kind: "cancel", row })}>
            {m.school_cancel()}
          </Button>
        )}
      </div>
    </li>
  );
}

function OfficialDialog({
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
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title(editor)}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <form
            className="grid gap-3"
            id="official-editor"
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate(new FormData(e.currentTarget));
            }}
          >
            {editor.kind !== "cancel" && (
              <>
                <label>
                  {m.school_name()}
                  <Input name="name" required maxLength={200} defaultValue={row?.name} />
                </label>
                {(!row || row.effectiveFrom > today) && (
                  <label>
                    {m.school_from()}
                    <Input name="from" type="date" required defaultValue={row?.effectiveFrom} />
                  </label>
                )}
                {!row && staff && (
                  <label>
                    {m.school_staff()}
                    <select className="block min-h-11 w-full rounded-md border px-3" name="staff">
                      <option value="">—</option>
                      {options.data?.map((person) => (
                        <option key={person.id} value={person.id}>
                          {person.fullName}
                        </option>
                      ))}
                    </select>
                  </label>
                )}
                <label>
                  {m.school_kind()}
                  <select className="block min-h-11 w-full rounded-md border px-3" name="kind">
                    {Object.values(OfficialIdentifierKind).map((k) => (
                      <option key={k} value={k}>
                        {k.toUpperCase()}
                      </option>
                    ))}
                  </select>
                </label>
                <label>
                  {m.school_identifier()}
                  <Input name="identifier" maxLength={30} autoComplete="off" />
                </label>
                <label>
                  {m.school_evidence()}
                  <Input name="evidence" maxLength={36} />
                </label>
              </>
            )}
            {save.error && <p role="alert">{profileError(save.error)}</p>}
          </form>
        </DialogBody>
        <DialogFooter>
          <Button variant="secondary" disabled={save.isPending} onClick={close}>
            {m.period_cancel()}
          </Button>
          <Button type="submit" form="official-editor" disabled={save.isPending}>
            {editor.kind === "cancel" ? m.school_cancel() : m.period_save()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
