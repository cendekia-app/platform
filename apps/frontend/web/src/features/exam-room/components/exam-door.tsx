import type { StudentExam, StudentExamRoom } from "@cendekia/api-client/exam";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { ExamIcon } from "@phosphor-icons/react";
import { useState, type SyntheticEvent } from "react";

import { Facts, type Fact } from "~/components/display/fact-list";
import { useCommand } from "~/components/forms/use-command";
import { readExamDraft } from "~/lib/exam-drafts";
import { deviceZone } from "~/lib/zoned-time";

import { startExam } from "../hooks/room-api";

type Props = {
  child: string;
  exam: StudentExam;
  onStarted: (room: StudentExamRoom) => Promise<void>;
};

/** What a student sees before and after an exam: its rules and the way in, or how it ended. */
export function ExamDoor({ child, exam, onStarted }: Props) {
  const { title, subjectName, state, instructions } = exam;
  return (
    <Card>
      <CardHeader title={title} description={subjectName} icon={<ExamIcon />} />
      <CardBody className="flex flex-col gap-5">
        <Facts items={factsOf(exam)} />
        {state === "upcoming" || state === "open" || state === "running" ? (
          <>
            {instructions && (
              <p className="text-sm wrap-anywhere whitespace-pre-line">{instructions}</p>
            )}
            <p className="text-sm text-muted-foreground">{m.exr_away_told()}</p>
          </>
        ) : (
          <Ending child={child} exam={exam} />
        )}
        {(state === "open" || state === "running") && (
          <Start child={child} exam={exam} onStarted={onStarted} />
        )}
      </CardBody>
    </Card>
  );
}

const at = (moment: string) => formatDateTime(new Date(moment), { timeZone: deviceZone() });

function factsOf({ state, mark, minutes, questions, opensAt, closesAt, ...exam }: StudentExam) {
  const facts: Fact[] = [];
  if (mark !== undefined)
    facts.push({ label: m.exm_mark(), value: formatNumber(mark), strong: true });
  facts.push(
    { label: m.exm_minutes(), value: m.exm_minutes_of({ count: minutes }) },
    { label: m.exr_questions(), value: formatNumber(questions) },
  );
  if (state === "finished")
    return [
      ...facts,
      { label: m.exr_finished_at(), value: at(exam.finishedAt ?? exam.endsAt ?? closesAt) },
    ];
  return [
    ...facts,
    { label: m.exm_opens(), value: at(opensAt) },
    { label: m.exm_closes(), value: at(closesAt) },
  ];
}

function Ending({ child, exam: { id, state, mark } }: Pick<Props, "child" | "exam">) {
  const [left] = useState(() => Object.keys(readExamDraft(child, id).waiting).length);
  if (state === "closed") return <p className="text-sm">{m.exr_closed()}</p>;
  return (
    <div className="flex flex-col gap-1 text-sm">
      <p className="font-medium">{m.exr_finished()}</p>
      {mark === undefined && <p className="text-muted-foreground">{m.exr_mark_later()}</p>}
      {left > 0 && (
        <p role="alert" className="text-destructive-ink">
          {m.exr_not_arrived({ count: formatNumber(left) })}
        </p>
      )}
    </div>
  );
}

function Start({ child, exam, onStarted }: Props) {
  const [code, setCode] = useState("");
  const command = useCommand({
    send: (_, typed: string) => startExam(child, exam.id, typed),
    done: (room) => void onStarted(room),
  });
  const again = exam.state === "running";
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    if (again || code.trim()) command.run(code);
  };
  return (
    <form className="flex flex-col gap-5" noValidate onSubmit={submit}>
      {!again && (
        <Field label={m.exm_code()} hint={m.exr_code_hint()} error={command.failure}>
          <Input
            className="h-14 text-center text-2xl font-semibold tracking-widest tabular"
            autoCapitalize="characters"
            autoComplete="off"
            autoCorrect="off"
            spellCheck={false}
            enterKeyHint="go"
            maxLength={7}
            value={code}
            onChange={(event) => {
              if (command.failure) command.changed();
              setCode(event.target.value.toUpperCase().replace(/[^A-Z0-9 ]/g, ""));
            }}
          />
        </Field>
      )}
      {again && command.failure && (
        <p role="alert" className="text-sm text-destructive-ink">
          {command.failure}
        </p>
      )}
      <Button
        type="submit"
        variant="primary"
        className="min-h-11"
        loading={command.busy}
        disabled={!again && !code.trim()}
      >
        {again ? m.exr_go_on() : m.exr_start()}
      </Button>
    </form>
  );
}
