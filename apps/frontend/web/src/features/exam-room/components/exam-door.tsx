import type { StudentExam } from "@cendekia/api-client/exam";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { ExamIcon, ShieldCheckIcon } from "@phosphor-icons/react";
import { useEffect, useState, type SyntheticEvent } from "react";

import { Facts, type Fact } from "~/components/display/fact-list";
import { useCommand } from "~/components/forms/use-command";
import { readExamDraft } from "~/lib/exam-drafts";
import { deviceZone } from "~/lib/zoned-time";

import { enterFullScreen, leaveFullScreen } from "../hooks/full-screen";
import { inLockedBrowser, loadedHere, lockedBrowserProof } from "../hooks/locked-browser";
import { type OpenRoom, startExam } from "../hooks/room-api";

type Props = {
  child: string;
  exam: StudentExam;
  onStarted: (room: OpenRoom) => Promise<void>;
};

/** What a student sees before and after an exam: its rules and the way in, or how it ended. */
export function ExamDoor({ child, exam, onStarted }: Props) {
  const reload = exam.guard === "locked" && inLockedBrowser() && !loadedHere();
  useEffect(() => {
    if (reload) location.reload();
  }, [reload]);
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
            <Rules exam={exam} />
          </>
        ) : (
          <Ending child={child} exam={exam} />
        )}
        {(state === "open" || state === "running") &&
          (exam.guard === "locked" && !inLockedBrowser() ? (
            <Notice tone="warning" title={m.exr_browser()}>
              {m.exr_browser_about()}
            </Notice>
          ) : (
            <Start child={child} exam={exam} onStarted={onStarted} />
          ))}
        {(state === "finished" || state === "closed") && inLockedBrowser() && (
          <Button asChild className="min-h-11">
            <a href="/my-children?seb=quit">{m.exr_browser_quit()}</a>
          </Button>
        )}
      </CardBody>
    </Card>
  );
}

/** What the exam notes about the student, told before it does. */
function Rules({ exam: { guard, held } }: Pick<Props, "exam">) {
  if (held)
    return (
      <Notice tone="warning" title={m.exr_held()}>
        {m.exr_held_about()}
      </Notice>
    );
  if (guard === "none") return <p className="text-sm text-muted-foreground">{m.exr_away_told()}</p>;
  return (
    <section className="rounded-lg bg-subtle p-4 text-sm">
      <h2 className="flex items-center gap-2 font-semibold">
        <ShieldCheckIcon aria-hidden className="size-5 text-primary" />
        {m.exr_guarded()}
      </h2>
      <ul className="mt-2 flex list-disc flex-col gap-1 pl-5 text-muted-foreground">
        <li>{m.exr_guarded_screen()}</li>
        <li>{m.exr_guarded_leave()}</li>
        <li>{m.exr_guarded_copy()}</li>
        <li>{m.exr_guarded_mark()}</li>
        <li>{m.exr_guarded_seen()}</li>
      </ul>
    </section>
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
  const [left, count] = useState(0);
  useEffect(() => {
    void readExamDraft(child, id).then(({ waiting }) => count(Object.keys(waiting).length));
  }, [child, id]);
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
    send: async (_, typed: string) => {
      try {
        const proof = exam.guard === "locked" ? await lockedBrowserProof() : "";
        return await startExam(child, exam.id, typed, proof);
      } catch (error) {
        leaveFullScreen();
        throw error;
      }
    },
    done: (room) => void onStarted(room),
  });
  const again = exam.state === "running";
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    if (!again && !code.trim()) return;
    // The browser only allows it as part of this press, so it cannot wait for the server.
    if (exam.guard === "focus") void enterFullScreen();
    command.run(code);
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
