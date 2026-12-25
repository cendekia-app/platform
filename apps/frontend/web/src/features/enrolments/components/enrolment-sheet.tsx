import type { ClassGroup, Enrolment, Semester } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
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
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { Notice } from "~/components/feedback/notice";

import { api } from "../hooks/enrolments-api";
import { problem } from "../model/problem";

type Props = {
  unit: string;
  term: Semester;
  groups: ClassGroup[];
  /** The name of the class the student is in. */
  group?: string;
  row: Enrolment;
  canMove: boolean;
  close: (saved: boolean) => void;
};

/**
 * One student's place in a class. Those who may can move the student to another class from a date; the earlier
 * placement stays in the class history.
 */
export function EnrolmentSheet({ unit, term, groups, group = "-", row, canMove, close }: Props) {
  const save = useMutation({
    gcTime: 0,
    mutationFn: (body: Parameters<typeof api.move>[2]) => api.move(unit, row, body),
    onSuccess: () => close(true),
  });
  const [today] = useState(() => formatIsoDate(new Date()));
  const inTerm = today >= term.startsOn && today <= term.endsOn;
  const [target, setTarget] = useState("");
  const [from, setFrom] = useState(inTerm ? today : term.startsOn);
  const [tried, setTried] = useState(false);
  const outside = from < term.startsOn || from > term.endsOn;
  const targets = groups.filter((item) => item.id !== row.classGroupId);
  const movable = canMove && targets.length > 0;
  return (
    <Sheet open onOpenChange={(open) => !open && !save.isPending && close(false)}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{row.studentName}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-6">
          <FactGrid
            className="@lg:grid-cols-1"
            items={[
              { label: m.pupil_nis(), value: row.studentNis ?? "-" },
              { label: m.pupil_nisn(), value: row.studentNisn ?? "-" },
              { label: m.enrol_class(), value: group },
              {
                label: m.enrol_status(),
                value: (
                  <Badge tone={row.status === "active" ? "success" : "neutral"}>
                    {row.status === "active" ? m.enrol_active() : m.enrol_ended()}
                  </Badge>
                ),
              },
            ]}
          />
          {movable && (
            <form
              id="move-student"
              noValidate
              onSubmit={(event) => {
                event.preventDefault();
                setTried(true);
                if (target && !outside && !save.isPending)
                  save.mutate({ classGroupId: target, effectiveFrom: from });
              }}
            >
              <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-4">
                <h3 className="text-md font-semibold">{m.enrol_move()}</h3>
                <Field
                  label={m.enrol_move_to()}
                  error={tried && !target ? m.enrol_choose_class() : undefined}
                >
                  <Select
                    placeholder={m.group_prompt()}
                    value={target}
                    onValueChange={(value) => {
                      setTarget(value);
                      save.reset();
                    }}
                    options={targets.map((item) => ({ value: item.id, label: item.name }))}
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
                    onChange={(event) => {
                      setFrom(event.target.value);
                      save.reset();
                    }}
                  />
                </Field>
              </fieldset>
            </form>
          )}
          {save.error && <Notice tone="danger" title={problem(save.error)} />}
        </SheetBody>
        {movable && (
          <SheetFooter>
            <Button variant="ghost" disabled={save.isPending} onClick={() => close(false)}>
              {m.period_cancel()}
            </Button>
            <Button
              variant="primary"
              className="sm:ml-auto"
              type="submit"
              form="move-student"
              loading={save.isPending}
            >
              {m.enrol_move()}
            </Button>
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
