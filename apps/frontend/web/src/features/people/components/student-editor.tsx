import { ApiError } from "@cendekia/api-client";
import type { Student } from "@cendekia/api-client/people";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tags } from "@cendekia/ui/components/tag";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { DiscardDialog } from "~/components/desk/discard-dialog";

import { candidate, read, save } from "../hooks/student-api";
import {
  initial,
  validate,
  changes,
  type Access,
  type Fields,
  type Problems,
} from "../model/student-form";
import { studentProblem } from "../model/student-status";
import { StudentFields } from "./student-fields";
import { Waiting } from "./waiting";

type Props = { unit: string; can: Access; id?: string; close: (saved: boolean) => void };

/** Registers a student or changes one. Typed answers are kept until the person saves or says to drop them. */
export function StudentEditor(props: Props) {
  const { unit, id, close } = props;
  const [busy, setBusy] = useState(false);
  const [dirty, setDirty] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const detail = useQuery({
    queryKey: ["student", unit, id],
    queryFn: () => read(unit, id!),
    enabled: !!id,
    gcTime: 0,
    staleTime: Infinity,
  });
  function ask() {
    if (busy) return;
    if (dirty) setLeaving(true);
    else close(false);
  }
  return (
    <Sheet open onOpenChange={(open) => !open && ask()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{id ? m.pupil_edit() : m.pupil_new()}</SheetTitle>
        </SheetHeader>
        {id && !detail.data ? (
          <SheetBody>
            <Waiting query={detail} explain={studentProblem} />
          </SheetBody>
        ) : (
          <Editor
            key={detail.dataUpdatedAt}
            {...props}
            data={detail.data}
            setBusy={setBusy}
            setDirty={setDirty}
            cancel={ask}
            reload={() => void detail.refetch()}
          />
        )}
      </SheetContent>
      <DiscardDialog
        body={m.pupil_discard()}
        open={leaving}
        onOpenChange={setLeaving}
        onDiscard={() => close(false)}
      />
    </Sheet>
  );
}

type EditorProps = Props & {
  data?: Student;
  setBusy: (busy: boolean) => void;
  setDirty: (dirty: boolean) => void;
  cancel: () => void;
  reload: () => void;
};
function Editor({ unit, can, close, data, setBusy, setDirty, cancel, reload }: EditorProps) {
  const [fields, setFields] = useState(() => initial(data));
  const [errors, setErrors] = useState<Problems>({});
  const [refused, setRefused] = useState(0);
  const [key, setKey] = useState(() => crypto.randomUUID());
  const [ids, setIds] = useState<readonly string[]>([]);
  const [ack, setAck] = useState(false);
  const form = useRef<HTMLFormElement>(null);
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
  useEffect(() => {
    if (refused) focusFirstInvalid(form.current);
  }, [refused]);
  const pending = mutation.isPending;
  const conflict = mutation.error instanceof ApiError && mutation.error.status === 412;
  const duplicate = mutation.error instanceof ApiError && mutation.error.candidateIds.length > 0;
  function submit() {
    const problems = validate(fields, formatIsoDate(new Date()));
    setErrors(problems);
    if (Object.keys(problems).length) {
      setRefused(refused + 1);
      return;
    }
    if (pending || conflict || (ids.length && !ack)) return;
    setBusy(true);
    mutation.mutate();
  }
  function change(field: keyof Fields, value: string) {
    setFields({ ...fields, [field]: value });
    setErrors({ ...errors, [field]: undefined });
    setKey(crypto.randomUUID());
    setDirty(true);
    if (!conflict) mutation.reset();
    if (!ids.length) return;
    if (field === "fullName" || field === "birthDate") setIds([]);
    setAck(false);
  }
  if (data && data.status !== "active")
    return (
      <SheetBody>
        <Notice tone="warning" title={m.pupil_readonly()} />
      </SheetBody>
    );
  const unchanged = !!data && !Object.keys(changes(fields, data)).length;
  return (
    <>
      <SheetBody>
        <form
          ref={form}
          id="student-record"
          noValidate
          autoComplete="off"
          method="post"
          onSubmit={(e) => {
            e.preventDefault();
            submit();
          }}
        >
          <fieldset disabled={pending} className="flex min-w-0 flex-col gap-6">
            <StudentFields fields={fields} editing={!!data} errors={errors} change={change} />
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
        {mutation.error && !duplicate && <Refusal error={mutation.error} />}
      </SheetBody>
      <SheetFooter>
        <Button variant="ghost" disabled={pending} onClick={cancel}>
          {m.period_cancel()}
        </Button>
        {conflict ? (
          <Button
            variant="primary"
            className="sm:ml-auto"
            onClick={() => {
              setDirty(false);
              reload();
            }}
          >
            {m.pupil_reload()}
          </Button>
        ) : (
          <Button
            variant="primary"
            className="sm:ml-auto"
            form="student-record"
            type="submit"
            loading={pending}
            disabled={(ids.length > 0 && !ack) || unchanged}
          >
            {m.period_save()}
          </Button>
        )}
      </SheetFooter>
    </>
  );
}

function Refusal({ error }: { error: Error }) {
  return (
    <div ref={reveal} className="mt-4">
      <Notice tone="danger" title={studentProblem(error)} />
    </div>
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
    <section
      ref={reveal}
      className="mt-6 flex flex-col gap-3 rounded-lg bg-warning-soft p-4 text-sm wrap-anywhere"
    >
      <h3 role="alert" className="font-semibold">
        {m.pupil_review()}
      </h3>
      {!can.read ? (
        <p>{m.pupil_denied()}</p>
      ) : rows.data ? (
        <>
          <ul className="divide-y rounded-md bg-card">
            {rows.data.map((row, i) => (
              <li key={ids[i]} className="px-3 py-2.5">
                <span className="font-medium">{row.fullName}</span>
                <Tags
                  items={[
                    `${m.pupil_nis()} ${row.nis ?? "-"}`,
                    `${m.pupil_class()} ${row.group ?? m.pupil_unknown()}`,
                  ]}
                />
              </li>
            ))}
          </ul>
          <label ref={reveal} className="flex min-h-11 items-center gap-2">
            <Checkbox
              disabled={disabled}
              checked={checked}
              onCheckedChange={(v) => toggle(v === true)}
            />
            {m.pupil_ack()}
          </label>
        </>
      ) : (
        <Waiting query={rows} explain={studentProblem} />
      )}
    </section>
  );
}

function reveal(element: HTMLElement | null) {
  element?.scrollIntoView({ block: "nearest" });
}

function focusFirstInvalid(form: HTMLFormElement | null) {
  const control = form?.querySelector<HTMLElement>('[aria-invalid="true"]');
  const target = control?.matches("input,textarea,button")
    ? control
    : control?.querySelector<HTMLElement>("button");
  target?.focus();
}
