import type { ExamProgress, ExamSeatProgress } from "@cendekia/api-client/exam";
import { formatDateTime, formatTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Notice } from "@cendekia/ui/components/notice";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { Trail } from "@cendekia/ui/components/timeline-trail";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { examApi, keys } from "../hooks/exam-api";
import { answeredText, awayText, endOf, eventText, signalsOf, workState } from "../model/progress";

const longestExtra = 180;

const hints = {
  waiting: m.exm_extra_waiting,
  working: m.exm_extra_working,
  held: m.exm_extra_working,
  finished: m.exm_extra_finished,
  absent: m.exm_extra_waiting,
};

/** How one pupil is getting on, and more time when they need it. */
export function SeatDialog({
  unit,
  sitting,
  pupil,
  questions,
  zone,
  send,
  onReleased,
  onSaved,
  onClose,
}: {
  unit: string;
  sitting: ExamProgress;
  pupil: ExamSeatProgress;
  questions: number;
  zone: TimeZone;
  send: (minutes: number) => Promise<ExamProgress>;
  onReleased: (progress: ExamProgress) => void;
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
          {workState(pupil) === "held" && (
            <Release
              name={pupil.name}
              send={() => examApi.release(unit, sitting, pupil.studentId)}
              onDone={onReleased}
            />
          )}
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
          {seat && signalsOf(seat) > 0 && (
            <Events {...{ unit, zone }} sitting={sitting.id} student={pupil.studentId} />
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

/** The pupil cannot go on until the teacher has spoken with them. */
function Release({
  name,
  send,
  onDone,
}: {
  name: string;
  send: () => Promise<ExamProgress>;
  onDone: (progress: ExamProgress) => void;
}) {
  const command = useCommand<void, ExamProgress>({ send, done: onDone });
  return (
    <>
      <Notice
        tone="warning"
        title={m.exm_held({ name })}
        action={
          <Button
            type="button"
            className="min-h-11"
            loading={command.busy}
            onClick={() => command.run()}
          >
            {m.exm_release()}
          </Button>
        }
      >
        {m.exm_held_about()}
      </Notice>
      <Failure text={command.failure} />
    </>
  );
}

/** What was noted during the exam. It is a reason to talk, so the words accuse nobody. */
function Events({
  unit,
  sitting,
  student,
  zone,
}: {
  unit: string;
  sitting: string;
  student: string;
  zone: TimeZone;
}) {
  const query = useQuery({
    queryKey: keys.events(unit, sitting, student),
    queryFn: () => examApi.events(unit, sitting, student),
    gcTime: 0,
  });
  return (
    <section className="flex flex-col gap-3">
      <div>
        <h3 className="text-sm font-semibold">{m.exm_events()}</h3>
        <p className="text-sm text-muted-foreground">{m.exm_events_about()}</p>
      </div>
      {query.isPending ? (
        <Skeleton className="h-20" />
      ) : query.isError ? (
        <Failure text={errorMessage(query.error)} />
      ) : (
        <Trail
          className="max-h-64 overflow-y-auto"
          entries={query.data.items.map((event) => ({
            key: event.id,
            who: eventText(event),
            what: "",
            when: formatTime(new Date(event.happenedAt), { timeZone: zone }),
            tone: event.kind === "held" ? "warning" : "default",
          }))}
        />
      )}
    </section>
  );
}
