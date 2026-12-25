import type { ClassGroup, Enrolment, Semester } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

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
  /** Opens the record of the pupil, for those who may read it. */
  openPupil: (() => void) | undefined;
};

/**
 * One student's place in a class. Those who may can move the student to another class from a date; the earlier
 * placement stays in the class history.
 */
export function EnrolmentSheet({
  unit,
  term,
  groups,
  group = "-",
  row,
  canMove,
  close,
  openPupil,
}: Props) {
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
    <Dialog open onOpenChange={(open) => !open && !save.isPending && close(false)}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{row.studentName}</DialogTitle>
        </DialogHeader>
        <DialogBody className="flex flex-col gap-6">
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
          {openPupil && (
            <Button className="self-start" onClick={openPupil}>
              {m.enrol_open_pupil()}
            </Button>
          )}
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
                  <DatePicker
                    min={term.startsOn}
                    max={term.endsOn}
                    value={from}
                    onChange={(date) => {
                      setFrom(date);
                      save.reset();
                    }}
                  />
                </Field>
              </fieldset>
            </form>
          )}
          {save.error && <Notice tone="danger" title={problem(save.error)} />}
        </DialogBody>
        {movable && (
          <DialogFooter>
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
          </DialogFooter>
        )}
      </DialogContent>
    </Dialog>
  );
}
