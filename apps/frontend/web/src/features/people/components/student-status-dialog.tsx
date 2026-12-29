import type { Student } from "@cendekia/api-client/people";
import {
  reinstateStudentBodyReasonMax,
  reinstateStudentBodyReasonMin,
  transferStudentOutBodyDestinationTwoNpsnMax,
  transferStudentOutBodyDestinationTwoSchoolNameMax,
  transferStudentOutBodyNoteMax,
} from "@cendekia/contracts/people";
import { npsnPattern } from "@cendekia/core/organization";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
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
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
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
  const { errors, check, clear } = useFormCheck();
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
            noValidate
            onChange={() => {
              clear();
              save.reset();
            }}
            onSubmit={(e) => {
              e.preventDefault();
              if (check(e.currentTarget) && !save.isPending)
                save.mutate(new FormData(e.currentTarget));
            }}
          >
            <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-4">
              {kind === "transfer" && <Destination unit={unit} errors={errors} />}
              {kind === "withdraw" && <WithdrawalReason error={errors.reason} />}
              {kind === "reinstate" ? (
                <Field
                  label={m.student_reason()}
                  hint={m.student_reason_hint({ count: reinstateStudentBodyReasonMin })}
                  error={errors.reason}
                >
                  <Input
                    name="reason"
                    required
                    minLength={reinstateStudentBodyReasonMin}
                    maxLength={reinstateStudentBodyReasonMax}
                  />
                </Field>
              ) : (
                <Field label={m.student_date()} error={errors.date}>
                  <DatePicker name="date" required min={student.statusSince} defaultValue={today} />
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
          <Button variant="ghost" disabled={save.isPending} onClick={() => close(false)}>
            {m.period_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            form="student-status"
            type="submit"
            loading={save.isPending}
          >
            {changeTitle[kind]()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Destination({ unit, errors }: { unit: string; errors: Readonly<Record<string, string>> }) {
  const [chosen, choose] = useState("");
  const units = useQuery({
    queryKey: ["transfer-units", unit],
    queryFn: () => transferUnits(unit),
  });
  return (
    <>
      <Field
        label={m.student_destination()}
        error={
          errors.destination ??
          (units.isError && (
            <>
              {m.student_units_error()}{" "}
              <button type="button" className="underline" onClick={() => void units.refetch()}>
                {m.staff_retry()}
              </button>
            </>
          ))
        }
      >
        <Select
          name="destination"
          required
          placeholder={m.pupil_blank()}
          value={chosen}
          onValueChange={choose}
          options={[
            ...(units.data ?? []).map((row) => ({ value: row.id, label: row.name })),
            { value: otherSchool, label: m.student_other_school() },
          ]}
        />
      </Field>
      {chosen === otherSchool && (
        <>
          <Field label={m.student_school()} error={errors.school}>
            <Input
              name="school"
              required
              pattern=".*\S.*"
              maxLength={transferStudentOutBodyDestinationTwoSchoolNameMax}
            />
          </Field>
          <Field label={m.student_npsn()} optional hint={m.pupil_bad_npsn()} error={errors.npsn}>
            <Input
              name="npsn"
              pattern={npsnPattern}
              maxLength={transferStudentOutBodyDestinationTwoNpsnMax}
            />
          </Field>
        </>
      )}
    </>
  );
}

function WithdrawalReason({ error }: { error?: string }) {
  return (
    <Field label={m.student_reason()} error={error}>
      <Select
        name="reason"
        required
        placeholder={m.pupil_blank()}
        options={Object.entries(reasonLabel).map(([value, label]) => ({ value, label: label() }))}
      />
    </Field>
  );
}
