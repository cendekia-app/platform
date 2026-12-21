import type { Student } from "@cendekia/api-client/people";
import {
  reinstateStudentBodyReasonMax,
  reinstateStudentBodyReasonMin,
  transferStudentOutBodyDestinationTwoNpsnMax,
  transferStudentOutBodyDestinationTwoSchoolNameMax,
  transferStudentOutBodyNoteMax,
} from "@cendekia/contracts/people";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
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
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { changeStatus, transferUnits } from "../hooks/student-status-api";
import {
  otherSchool,
  reasonLabel,
  statusChange,
  studentProblem,
  type ChangeKind,
} from "../model/student-status";

export const control = "block h-10 w-full min-w-0 rounded-lg bg-card px-3 shadow-control";

export const changeTitle: Record<ChangeKind, () => string> = {
  transfer: m.student_transfer,
  graduate: m.student_graduate,
  withdraw: m.student_withdraw,
  reinstate: m.student_reinstate,
};
const consequence: Record<ChangeKind, () => string> = {
  transfer: m.student_transfer_note,
  graduate: m.student_leave_note,
  withdraw: m.student_leave_note,
  reinstate: m.student_reinstate_note,
};

type Props = {
  unit: string;
  student: Student;
  kind: ChangeKind;
  close: (saved: boolean) => void;
};

/** Records one status change. The dialog says what follows, because only the principal can reverse it. */
export function StudentStatusDialog({ unit, student, kind, close }: Props) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const save = useMutation({
    gcTime: 0,
    mutationFn: (form: FormData) => changeStatus(unit, student, statusChange(kind, form)),
    onSuccess: () => close(true),
  });
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !save.isPending) close(false);
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{changeTitle[kind]()}</DialogTitle>
        </DialogHeader>
        <DialogBody>
          <p className="mb-4 text-sm text-muted-foreground">
            <strong className="text-foreground">{student.fullName}</strong> · {consequence[kind]()}
          </p>
          <form
            id="student-status"
            autoComplete="off"
            onChange={() => save.reset()}
            onSubmit={(e) => {
              e.preventDefault();
              if (!save.isPending) save.mutate(new FormData(e.currentTarget));
            }}
          >
            <fieldset disabled={save.isPending} className="grid min-w-0 gap-3">
              {kind === "transfer" && <Destination unit={unit} />}
              {kind === "withdraw" && <WithdrawalReason />}
              {kind === "reinstate" ? (
                <Field
                  label={m.student_reason()}
                  hint={m.student_reason_hint({ count: reinstateStudentBodyReasonMin })}
                >
                  <Input
                    name="reason"
                    required
                    minLength={reinstateStudentBodyReasonMin}
                    maxLength={reinstateStudentBodyReasonMax}
                  />
                </Field>
              ) : (
                <Field label={m.student_date()}>
                  <Input
                    type="date"
                    name="date"
                    required
                    min={student.statusSince}
                    defaultValue={today}
                  />
                </Field>
              )}
              {(kind === "transfer" || kind === "withdraw") && (
                <Field label={m.student_note()} optional>
                  <Input name="note" maxLength={transferStudentOutBodyNoteMax} />
                </Field>
              )}
            </fieldset>
          </form>
          {save.error && (
            <p role="alert" className="mt-3 text-sm text-destructive-ink">
              {studentProblem(save.error)}
            </p>
          )}
        </DialogBody>
        <DialogFooter>
          <Button variant="secondary" disabled={save.isPending} onClick={() => close(false)}>
            {m.period_cancel()}
          </Button>
          <Button variant="primary" form="student-status" type="submit" disabled={save.isPending}>
            {changeTitle[kind]()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Destination({ unit }: { unit: string }) {
  const [chosen, choose] = useState("");
  const units = useQuery({
    queryKey: ["transfer-units", unit],
    queryFn: () => transferUnits(unit),
  });
  return (
    <>
      <Field
        label={m.student_destination()}
        htmlFor="destination"
        error={
          units.isError && (
            <>
              {m.student_units_error()}{" "}
              <button type="button" className="underline" onClick={() => void units.refetch()}>
                {m.staff_retry()}
              </button>
            </>
          )
        }
      >
        <select
          id="destination"
          name="destination"
          className={control}
          required
          value={chosen}
          onChange={(e) => choose(e.target.value)}
        >
          <option value="">{m.pupil_blank()}</option>
          {units.data?.map((row) => (
            <option key={row.id} value={row.id}>
              {row.name}
            </option>
          ))}
          <option value={otherSchool}>{m.student_other_school()}</option>
        </select>
      </Field>
      {chosen === otherSchool && (
        <>
          <Field label={m.student_school()}>
            <Input
              name="school"
              required
              pattern=".*\S.*"
              maxLength={transferStudentOutBodyDestinationTwoSchoolNameMax}
            />
          </Field>
          <Field label={m.student_npsn()} optional hint={m.pupil_bad_npsn()}>
            <Input
              name="npsn"
              pattern="[0-9A-Z]{8}"
              maxLength={transferStudentOutBodyDestinationTwoNpsnMax}
            />
          </Field>
        </>
      )}
    </>
  );
}

function WithdrawalReason() {
  return (
    <Field label={m.student_reason()} htmlFor="reason">
      <select id="reason" name="reason" className={control} required defaultValue="">
        <option value="">{m.pupil_blank()}</option>
        {Object.entries(reasonLabel).map(([value, label]) => (
          <option key={value} value={value}>
            {label()}
          </option>
        ))}
      </select>
    </Field>
  );
}
