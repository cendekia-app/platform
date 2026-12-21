import { ApiError } from "@cendekia/api-client";
import type { Student } from "@cendekia/api-client/people";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import {
  Dialog,
  DialogHeader,
  DialogTitle,
  DialogBody,
  DialogContent,
  DialogFooter,
} from "@cendekia/ui/components/dialog";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { candidate, read, save } from "../hooks/student-api";
import { initial, validate, changes, type Access, type Problems } from "../model/student-form";
import { StudentFields } from "./student-fields";

type Props = { unit: string; can: Access; id?: string; close: (saved: boolean) => void };
export function StudentEditor(props: Props) {
  const { unit, id, close } = props;
  const [busy, setBusy] = useState(false);
  const detail = useQuery({
    queryKey: ["student", unit, id],
    queryFn: () => read(unit, id!),
    enabled: !!id,
    gcTime: 0,
    staleTime: Infinity,
  });
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !busy) close(false);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{id ? m.pupil_edit() : m.pupil_new()}</DialogTitle>
        </DialogHeader>
        {id && !detail.data ? (
          <DialogBody>
            {detail.isError ? (
              <Button onClick={() => void detail.refetch()}>{m.staff_retry()}</Button>
            ) : (
              m.pupil_loading()
            )}
          </DialogBody>
        ) : (
          <Editor
            key={detail.dataUpdatedAt}
            {...props}
            data={detail.data}
            setBusy={setBusy}
            reload={() => void detail.refetch()}
          />
        )}
      </DialogContent>
    </Dialog>
  );
}

function refusal(error: unknown) {
  if (!(error instanceof ApiError)) return m.pupil_error();
  switch (error.type?.split("/").pop()) {
    case "duplicate-nis":
      return m.pupil_dup_nis();
    case "duplicate-nisn":
      return m.pupil_dup_nisn();
    case "student-quota-exceeded":
      return m.pupil_limit();
    case "student-read-only":
      return m.pupil_readonly();
    case "version-conflict":
      return m.pupil_conflict();
    case "validation-failed":
      return m.pupil_check();
    default:
      return m.pupil_error();
  }
}
type EditorProps = Props & { data?: Student; setBusy: (busy: boolean) => void; reload: () => void };
function Editor({ unit, can, close, data, setBusy, reload }: EditorProps) {
  const [fields, setFields] = useState(() => initial(data));
  const [errors, setErrors] = useState<Problems>({});
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [ids, setIds] = useState<readonly string[]>([]);
  const [ack, setAck] = useState(false);
  const mutation = useMutation({
    gcTime: 0,
    mutationFn: () => save(unit, fields, key, ack, data),
    onSuccess: () => close(true),
    onError: (error) => {
      if (error instanceof ApiError && error.candidateIds.length) {
        setIds(error.candidateIds);
        setAck(false);
      }
    },
    onSettled: () => setBusy(false),
  });
  const pending = mutation.isPending;
  const conflict = mutation.error instanceof ApiError && mutation.error.status === 412;
  function submit() {
    const problems = validate(fields, formatIsoDate(new Date()));
    setErrors(problems);
    if (Object.keys(problems).length || pending || conflict || (ids.length && !ack)) return;
    setBusy(true);
    mutation.mutate();
  }
  if (data && data.status !== "active") return <DialogBody>{m.pupil_readonly()}</DialogBody>;
  return (
    <>
      <DialogBody>
        <form
          id="student-record"
          autoComplete="off"
          method="post"
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
        >
          <fieldset disabled={pending} className="grid min-w-0 gap-3 sm:grid-cols-2">
            <StudentFields
              fields={fields}
              editing={!!data}
              errors={errors}
              change={(field, value) => {
                setFields({ ...fields, [field]: value });
                setErrors({ ...errors, [field]: undefined });
                setKey(crypto.randomUUID());
                if (!conflict) mutation.reset();
                if (ids.length) {
                  if (field === "fullName" || field === "birthDate") setIds([]);
                  setAck(false);
                }
              }}
            />
          </fieldset>
        </form>
        {ids.length > 0 && (
          <Duplicates
            unit={unit}
            can={can}
            ids={ids}
            checked={ack}
            disabled={pending}
            toggle={(value) => {
              setAck(value);
              setKey(crypto.randomUUID());
            }}
          />
        )}
        {mutation.error &&
          !(mutation.error instanceof ApiError && mutation.error.candidateIds.length) && (
            <p ref={reveal} role="alert">
              {refusal(mutation.error)}
            </p>
          )}
      </DialogBody>
      <DialogFooter>
        <Button variant="secondary" disabled={pending} onClick={() => close(false)}>
          {m.period_cancel()}
        </Button>
        {conflict ? (
          <Button onClick={reload}>{m.pupil_reload()}</Button>
        ) : (
          <Button
            form="student-record"
            type="submit"
            disabled={
              pending ||
              (ids.length > 0 && !ack) ||
              !!(data && !Object.keys(changes(fields, data)).length)
            }
          >
            {m.period_save()}
          </Button>
        )}
      </DialogFooter>
    </>
  );
}

type Review = {
  unit: string;
  can: Access;
  ids: readonly string[];
  checked: boolean;
  disabled: boolean;
  toggle: (value: boolean) => void;
};
function Duplicates({ unit, can, ids, checked, disabled, toggle }: Review) {
  const rows = useQuery({
    queryKey: ["student-candidates", unit, ids],
    queryFn: () => Promise.all(ids.map((id) => candidate(unit, id, can.classes))),
    enabled: can.read,
    gcTime: 0,
    staleTime: Infinity,
  });
  return (
    <section ref={reveal} className="mt-4 grid gap-3 rounded-lg border p-3 wrap-anywhere">
      <h3 role="alert" className="font-semibold">
        {m.pupil_review()}
      </h3>
      {!can.read ? (
        <p>{m.pupil_denied()}</p>
      ) : rows.isError ? (
        <Button onClick={() => void rows.refetch()}>{m.staff_retry()}</Button>
      ) : rows.data ? (
        <>
          <ul>
            {rows.data.map((row, i) => (
              <li key={ids[i]}>
                {row.fullName} · {m.pupil_nis()} {row.nis ?? "—"} · {m.pupil_class()}{" "}
                {row.group ?? m.pupil_unknown()}
              </li>
            ))}
          </ul>
          <label ref={reveal} className="flex items-center gap-2">
            <Checkbox
              disabled={disabled}
              checked={checked}
              onCheckedChange={(v) => toggle(v === true)}
            />
            {m.pupil_ack()}
          </label>
        </>
      ) : (
        m.pupil_loading()
      )}
    </section>
  );
}

function reveal(element: HTMLElement | null) {
  element?.scrollIntoView({ block: "nearest" });
}
