import type { ExamProgress, ExamSeatProgress } from "@cendekia/api-client/exam";
import { formatDateTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { useState } from "react";

import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { answeredText, awayText, endOf, workState } from "../model/progress";

const longestExtra = 180;

const hints = {
  waiting: m.exm_extra_waiting,
  working: m.exm_extra_working,
  finished: m.exm_extra_finished,
  absent: m.exm_extra_waiting,
};

/** How one pupil is getting on, and more time when they need it. */
export function SeatDialog({
  pupil,
  questions,
  zone,
  send,
  onSaved,
  onClose,
}: {
  pupil: ExamSeatProgress;
  questions: number;
  zone: TimeZone;
  send: (minutes: number) => Promise<ExamProgress>;
  onSaved: (progress: ExamProgress) => void;
  onClose: () => void;
}) {
  const [minutes, setMinutes] = useState(10);
  const { seat } = pupil;
  const at = (moment: string) => formatDateTime(new Date(moment), { timeZone: zone });
  return (
    <FormDialog
      title={pupil.name}
      submit={m.exm_add_time()}
      send={() => send(minutes)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          {seat && (
            <Facts
              items={[
                { label: m.exm_answered(), value: answeredText(pupil, questions) },
                { label: m.exm_started_at(), value: at(seat.startedAt) },
                { label: m.exm_end(), value: at(endOf(seat)) },
                { label: m.exm_away(), value: awayText(seat) },
              ]}
            />
          )}
          <Field label={m.exm_extra_minutes()} hint={hints[workState(pupil)]()}>
            <NumberInput
              min={1}
              max={longestExtra}
              value={minutes}
              onValueChange={(value) => {
                changed();
                setMinutes(value);
              }}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
