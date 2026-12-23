import type { ClassGroup, Semester } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tags } from "@cendekia/ui/components/tag";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { ListState, Pager } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { Notice } from "~/components/feedback/notice";

import { api } from "../hooks/enrolments-api";
import { problem } from "../model/problem";

type Props = {
  unit: string;
  groups: ClassGroup[];
  term: Semester;
  /** The class the list was filtered on, if any. */
  initial: string;
  close: (saved: boolean) => void;
};

/** Puts a registered student in a class for this semester. */
export function AddStudent({ unit, groups, term, initial, close }: Props) {
  const client = useQueryClient();
  const key = useRef(crypto.randomUUID());
  const [today] = useState(() => formatIsoDate(new Date()));
  const [group, setGroup] = useState(groups.some((row) => row.id === initial) ? initial : "");
  const [from, setFrom] = useState(
    today >= term.startsOn && today <= term.endsOn ? today : term.startsOn,
  );
  const [student, setStudent] = useState("");
  const [tried, setTried] = useState(false);
  const save = useMutation({
    gcTime: 0,
    mutationFn: () =>
      api.create(
        unit,
        { semesterId: term.id, classGroupId: group, effectiveFrom: from, studentId: student },
        key.current,
      ),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: ["enrolments", unit] });
      close(true);
    },
  });
  /** A changed form is a new request, so a retry of the old one can never be mistaken for it. */
  const edit = (set: (value: string) => void) => (value: string) => {
    key.current = crypto.randomUUID();
    save.reset();
    set(value);
  };
  const outside = from < term.startsOn || from > term.endsOn;
  return (
    <Sheet open onOpenChange={(open) => !open && !save.isPending && close(false)}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.enrol_add()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <form
            id="add-student"
            method="post"
            autoComplete="off"
            noValidate
            onSubmit={(event) => {
              event.preventDefault();
              setTried(true);
              if (group && student && !outside && !save.isPending) save.mutate();
            }}
          >
            <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-4">
              <div className="grid gap-4 sm:grid-cols-2">
                <Field
                  label={m.enrol_class()}
                  error={tried && !group ? m.enrol_choose_class() : undefined}
                >
                  <Select
                    placeholder={m.group_prompt()}
                    value={group}
                    onValueChange={edit(setGroup)}
                    options={groups.map((row) => ({ value: row.id, label: row.name }))}
                  />
                </Field>
                <Field
                  label={m.enrol_date()}
                  error={tried && outside ? m.enrol_outside() : undefined}
                >
                  <Input
                    type="date"
                    required
                    min={term.startsOn}
                    max={term.endsOn}
                    value={from}
                    onChange={(event) => edit(setFrom)(event.target.value)}
                  />
                </Field>
              </div>
              <StudentPicker
                unit={unit}
                value={student}
                change={edit(setStudent)}
                missing={tried && !student}
              />
            </fieldset>
          </form>
          {save.error && <Notice className="mt-4" tone="danger" title={problem(save.error)} />}
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" disabled={save.isPending} onClick={() => close(false)}>
            {m.period_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            type="submit"
            form="add-student"
            loading={save.isPending}
          >
            {m.period_save()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

function StudentPicker({
  unit,
  value,
  change,
  missing,
}: {
  unit: string;
  value: string;
  change: (id: string) => void;
  missing: boolean;
}) {
  const list = usePrivateList();
  const query = useQuery({
    queryKey: ["enrolment-picker", unit, list.token],
    queryFn: () => api.students(unit, list.term, list.cursor),
    gcTime: 0,
  });
  const next = query.data?.nextCursor;
  return (
    <>
      <Field label={m.enrol_find_student()} hint={list.tooShort ? m.enrol_short() : undefined}>
        <Input
          type="search"
          maxLength={100}
          placeholder={m.enrol_search()}
          value={list.text}
          onChange={(event) => {
            list.type(event.target.value);
            change("");
          }}
          onKeyDown={(event) => {
            if (event.key !== "Enter") return;
            event.preventDefault();
            list.submit();
          }}
        />
      </Field>
      <ListState
        query={query}
        explain={problem}
        empty={query.data?.items.length === 0 ? <EmptyState title={m.enrol_empty()} /> : undefined}
      >
        {(page) => (
          <Field label={m.enrol_pick()} error={missing ? m.enrol_pick_one() : undefined}>
            <ChoiceGroup value={value} onValueChange={change}>
              {page.items.map((row) => (
                <ChoiceItem key={row.id} value={row.id}>
                  <span className="font-medium">{row.fullName}</span>
                  <Tags
                    items={[
                      `${m.pupil_nis()} ${row.nis ?? "-"}`,
                      row.nisn && `${m.pupil_nisn()} ${row.nisn}`,
                    ]}
                  />
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
        )}
      </ListState>
      <Pager previous={list.previous} next={next ? () => list.next(next) : undefined} />
    </>
  );
}
