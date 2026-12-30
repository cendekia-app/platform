import type { StudentExam } from "@cendekia/api-client/exam";
import { formatDateTime, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { cn } from "@cendekia/ui/lib/utils";
import {
  CheckIcon,
  CopyIcon,
  CornersOutIcon,
  EyeIcon,
  FingerprintIcon,
  LockKeyIcon,
} from "@phosphor-icons/react";
import { useEffect, useState, type SyntheticEvent } from "react";

import { useCommand } from "~/components/forms/use-command";
import { Words } from "~/components/questions/words";
import { RubricLevels } from "~/components/rubric/rubric-levels";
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
export function ExamDoor(props: Props) {
  const { exam } = props;
  const reload = exam.guard === "locked" && inLockedBrowser() && !loadedHere();
  useEffect(() => {
    if (reload) location.reload();
  }, [reload]);
  const { state } = exam;
  return (
    <Card>
      {state === "finished" || state === "closed" ? (
        <Ending {...props} />
      ) : (
        <div className={cn("grid", state !== "upcoming" && "md:grid-cols-[1fr_20rem]")}>
          <About exam={exam} />
          {state !== "upcoming" && (
            <div className="flex flex-col justify-center border-t bg-subtle p-5 md:border-t-0 md:border-l md:p-6">
              {exam.guard === "locked" && !inLockedBrowser() ? (
                <Notice tone="warning" title={m.exr_browser()}>
                  {m.exr_browser_about()}
                </Notice>
              ) : (
                <Start {...props} />
              )}
            </div>
          )}
        </div>
      )}
    </Card>
  );
}

/** What the student takes, for how long, and under which rules. */
function About({ exam }: Pick<Props, "exam">) {
  const { title, subjectName, instructions, minutes, questions, opensAt, closesAt } = exam;
  return (
    <div className="flex min-w-0 flex-col gap-6 p-5 md:p-8">
      <div className="wrap-anywhere">
        <p className="text-sm text-muted-foreground">{subjectName}</p>
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
      </div>
      <dl className="flex flex-wrap gap-x-10 gap-y-4">
        <Figure label={m.exm_minutes()} value={m.exm_minutes_of({ count: minutes })} />
        <Figure label={m.exr_questions()} value={formatNumber(questions)} />
      </dl>
      <p className="text-sm text-muted-foreground">
        {m.exr_window({
          from: formatDateTime(opensAt, { timeZone: deviceZone() }),
          to: formatDateTime(closesAt, { timeZone: deviceZone() }),
        })}
      </p>
      {instructions && <Words text={instructions} className="text-base leading-relaxed" />}
      <Rules exam={exam} />
    </div>
  );
}

const Figure = ({ label, value }: { label: string; value: string }) => (
  <div className="flex flex-col-reverse">
    <dt className="text-sm text-muted-foreground">{label}</dt>
    <dd className="text-2xl font-semibold tracking-tight tabular">{value}</dd>
  </div>
);

const rules = [
  { icon: CornersOutIcon, text: m.exr_guarded_screen },
  { icon: LockKeyIcon, text: m.exr_guarded_leave },
  { icon: CopyIcon, text: m.exr_guarded_copy },
  { icon: FingerprintIcon, text: m.exr_guarded_mark },
  { icon: EyeIcon, text: m.exr_guarded_seen },
];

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
    <section className="border-t pt-5 text-sm">
      <h2 className="font-semibold">{m.exr_guarded()}</h2>
      <ul className="mt-3 flex flex-col gap-3 text-muted-foreground">
        {rules.map(({ icon: Glyph, text }) => (
          <li key={text()} className="flex gap-3">
            <Glyph aria-hidden className="size-5 shrink-0 text-foreground" />
            {text()}
          </li>
        ))}
      </ul>
    </section>
  );
}

/** How it ended: the mark once there is one, and until then that everything arrived. */
function Ending({ child, exam }: Pick<Props, "child" | "exam">) {
  const { id, title, subjectName, state, mark, rubrics, finishedAt, endsAt, closesAt } = exam;
  const [left, count] = useState(0);
  useEffect(() => {
    void readExamDraft(child, id).then(({ waiting }) => count(Object.keys(waiting).length));
  }, [child, id]);
  const closed = state === "closed";
  return (
    <div className="flex flex-col items-center gap-6 px-5 py-10 text-center md:py-14">
      {mark === undefined ? (
        <span
          className={cn(
            "grid size-16 place-items-center rounded-full",
            closed ? "bg-muted text-muted-foreground" : "bg-success-soft text-success-ink",
          )}
        >
          {closed ? (
            <LockKeyIcon aria-hidden className="size-8" />
          ) : (
            <CheckIcon aria-hidden weight="bold" className="size-8" />
          )}
        </span>
      ) : (
        <p className="flex flex-col gap-1">
          <span className="text-sm text-muted-foreground">{m.exm_mark()}</span>
          <span className="text-6xl leading-none font-semibold tracking-tight tabular">
            {formatNumber(mark)}
          </span>
        </p>
      )}
      <div className="max-w-md wrap-anywhere">
        <h1 className="text-xl font-semibold">{title}</h1>
        <p className="text-sm text-muted-foreground">{subjectName}</p>
      </div>
      <div className="flex max-w-md flex-col gap-1 text-sm">
        <p className="font-medium">{closed ? m.exr_closed() : m.exr_finished()}</p>
        {!closed && mark === undefined && (
          <p className="text-muted-foreground">{m.exr_mark_later()}</p>
        )}
        {!closed && (
          <p className="text-muted-foreground">
            {m.exr_handed_in({
              time: formatDateTime(finishedAt ?? endsAt ?? closesAt, { timeZone: deviceZone() }),
            })}
          </p>
        )}
        {!closed && left > 0 && (
          <p role="alert" className="text-destructive-ink">
            {m.exr_not_arrived({ count: formatNumber(left) })}
          </p>
        )}
      </div>
      {rubrics?.map((one) => (
        <section key={one.label} className="w-full max-w-md border-t pt-4 text-left">
          <h2 className="mb-2 font-semibold">{one.label}</h2>
          <RubricLevels criteria={one.criteria} />
        </section>
      ))}
      {inLockedBrowser() && (
        <Button asChild className="min-h-11">
          <a href="/my-children?seb=quit">{m.exr_browser_quit()}</a>
        </Button>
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
            className="h-14 font-mono uppercase"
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
