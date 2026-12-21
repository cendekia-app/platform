import type { ClassGroup, Semester } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@cendekia/ui/components/dialog";
import { Input } from "@cendekia/ui/components/input";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { api } from "../hooks/enrolments-api";
import { problem } from "../model/problem";
import { control, Message, numbers, Search, usePager } from "./search";

type Props = { unit: string; groups: ClassGroup[]; term: Semester; initial: string };

export function AddStudent(props: Props) {
  const [open, setOpen] = useState(false);
  const [saved, setSaved] = useState(false);
  const client = useQueryClient();
  const key = useRef(crypto.randomUUID());
  const save = useMutation({
    gcTime: 0,
    mutationFn: (body: Parameters<typeof api.create>[1]) =>
      api.create(props.unit, body, key.current),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["enrolments", props.unit] });
      setOpen(false);
      setSaved(true);
    },
  });
  function edit() {
    key.current = crypto.randomUUID();
    save.reset();
  }
  if (!props.groups.length) return <p>{m.enrol_none()}</p>;
  return (
    <Dialog
      open={open}
      onOpenChange={(visible) => {
        if (save.isPending) return;
        edit();
        setSaved(false);
        setOpen(visible);
      }}
    >
      <DialogTrigger asChild>
        <Button className="justify-self-start">{m.enrol_add()}</Button>
      </DialogTrigger>
      {saved && <output>{m.enrol_saved()}</output>}
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.enrol_add()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <fieldset disabled={save.isPending} className="grid min-w-0 gap-4">
            <Fields {...props} edit={edit} submit={save.mutate} />
          </fieldset>
          {save.error && <p role="alert">{problem(save.error)}</p>}
        </DialogBody>
        <DialogFooter>
          <Button disabled={save.isPending} variant="secondary" onClick={() => setOpen(false)}>
            {m.period_cancel()}
          </Button>
          <Button disabled={save.isPending} type="submit" form="add-student">
            {m.period_save()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Fields({
  unit,
  groups,
  initial,
  term,
  edit,
  submit,
}: Props & { edit: () => void; submit: (body: Parameters<typeof api.create>[1]) => void }) {
  const [q, search] = useState("");
  const [invalid, setInvalid] = useState("");
  const pager = usePager();
  const students = useQuery({
    queryKey: ["enrolment-picker", unit, q, pager.cursor],
    queryFn: () => api.students(unit, q, pager.cursor),
    gcTime: 0,
    enabled: !!q,
  });
  function changed() {
    setInvalid("");
    edit();
  }
  const selected = groups.find((g) => g.id === initial);
  return (
    <>
      <form
        id="add-student"
        className="grid gap-3"
        noValidate
        onChange={changed}
        onSubmit={(e) => {
          e.preventDefault();
          const data = new FormData(e.currentTarget);
          const group = data.get("group");
          const date = data.get("date");
          if (typeof group !== "string" || !group) return setInvalid(m.enrol_choose_class());
          if (typeof date !== "string" || date < term.startsOn || date > term.endsOn)
            return setInvalid(m.enrol_outside());
          const studentId = data.get("student");
          if (typeof studentId !== "string") {
            setInvalid(m.enrol_pick());
            return;
          }
          submit({
            semesterId: term.id,
            classGroupId: group,
            effectiveFrom: date,
            studentId,
          });
        }}
      >
        <label>
          {m.enrol_class()}
          <select className={control} name="group" required defaultValue={selected?.id ?? ""}>
            <option value="" disabled>
              —
            </option>
            {groups.map((g) => (
              <option key={g.id} value={g.id}>
                {g.name}
              </option>
            ))}
          </select>
        </label>
        <label>
          {m.enrol_date()}
          <Input
            type="date"
            name="date"
            required
            defaultValue={term.startsOn}
            min={term.startsOn}
            max={term.endsOn}
          />
        </label>
      </form>
      <Search
        onEdit={() => {
          search("");
          changed();
        }}
        onSearch={(text) => {
          pager.reset();
          search(text);
        }}
      />
      {q &&
        (!students.data?.items.length || students.error ? (
          <Message
            error={students.error}
            empty={!!students.data}
            retry={() => void students.refetch()}
          />
        ) : (
          <fieldset className="grid min-w-0 gap-2">
            <legend>{m.enrol_pick()}</legend>
            {students.data.items.map((s) => (
              <label key={s.id} className="flex items-center gap-3 py-1 wrap-anywhere">
                <input
                  type="radio"
                  form="add-student"
                  name="student"
                  value={s.id}
                  onChange={changed}
                />
                <span>
                  {s.fullName}
                  <br />
                  {numbers(s.nis, s.nisn)}
                </span>
              </label>
            ))}
          </fieldset>
        ))}
      {q && pager.buttons(students.data?.nextCursor)}
      {invalid && <p role="alert">{invalid}</p>}
    </>
  );
}
