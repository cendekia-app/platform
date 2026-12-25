import type { StudentExam, StudentExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { cn } from "@cendekia/ui/lib/utils";
import {
  CaretLeftIcon,
  CaretRightIcon,
  CheckCircleIcon,
  CloudSlashIcon,
  FlagIcon,
  GridFourIcon,
} from "@phosphor-icons/react";
import { useEffect, useEffectEvent, useState } from "react";

import { FormError } from "~/api/errors";
import { AskDialog } from "~/components/forms/ask-dialog";
import { useNow } from "~/hooks/use-now";
import { saveExamDraft } from "~/lib/exam-drafts";

import { finishExam, reportAway } from "../hooks/room-api";
import { useExamAnswers, type ExamAnswers } from "../hooks/use-exam-answers";
import { openNumbers } from "../model/answer";
import { clockText, secondsUntil } from "../model/clock";
import { ExamFrame } from "./exam-frame";
import { NumberGrid } from "./number-grid";
import { QuestionView } from "./question-view";

/** From here on the clock stands out. */
const lastMinutes = 5 * 60;

/** One question at a time, with the time left, what is saved, and a way to every other question. */
export function ExamRoom({
  child,
  exam,
  questions,
  deadline,
  onLook,
  onFinished,
}: {
  child: string;
  exam: StudentExam;
  questions: readonly StudentExamQuestion[];
  deadline: number;
  /** Asks the server where the exam stands. */
  onLook: () => void;
  onFinished: (exam: StudentExam) => void;
}) {
  const work = useExamAnswers(child, exam.id, questions);
  const left = secondsUntil(deadline, useNow(1000));
  const over = left === 0;
  useTimeUp(over, work, onLook);
  useAway(child, exam.id, onLook);
  const [index, go] = useState(0);
  const [asking, ask] = useState<"grid" | "finish">();
  const question = questions[index];
  if (!question) return null;
  const open = openNumbers(questions, work.answers);
  const unsure = work.unsure.includes(question.id);
  const show = (next: number) => {
    void work.flush();
    go(next);
    ask(undefined);
  };
  async function finish() {
    if (!(await work.flush())) throw new FormError(m.exr_not_sent());
    return finishExam(child, exam.id);
  }
  return (
    <ExamFrame>
      <header className="sticky top-0 z-10 -mx-4 -mt-4 mb-4 flex flex-col gap-1 border-b bg-canvas px-4 py-3 sm:-mt-6">
        <div className="flex items-center justify-between gap-3">
          <h1 className="min-w-0 truncate font-semibold">{exam.title}</h1>
          <p
            role="timer"
            aria-label={m.exr_time_left()}
            className={cn(
              "shrink-0 text-xl font-semibold tabular",
              left <= lastMinutes && "text-destructive-ink",
            )}
          >
            {clockText(left)}
          </p>
        </div>
        <Saved work={work} />
        <output className="sr-only">
          {left <= lastMinutes && left > 0 ? m.exr_last_minutes() : ""}
        </output>
      </header>
      {over && (
        <p role="alert" className="mb-4 rounded-lg bg-warning-soft px-4 py-3 text-sm font-medium">
          {work.waits ? m.exr_over_waiting() : m.exr_over()}
        </p>
      )}
      <Card>
        <CardBody className="pt-5">
          <fieldset disabled={over} className="min-w-0">
            <QuestionView
              key={question.id}
              question={question}
              number={index + 1}
              total={questions.length}
              answer={work.answers[question.id] ?? ""}
              onAnswer={(value) => work.answer(question, value)}
            />
          </fieldset>
        </CardBody>
      </Card>
      <div className="mt-4 flex flex-wrap gap-2">
        <Button className="min-h-11" onClick={() => ask("grid")}>
          <GridFourIcon aria-hidden />
          {m.exr_grid()}
        </Button>
        <Button
          className={cn("min-h-11", unsure && "bg-warning-soft text-warning-ink")}
          aria-pressed={unsure}
          onClick={() => work.doubt(question.id)}
        >
          <FlagIcon aria-hidden weight={unsure ? "fill" : "regular"} />
          {m.exr_unsure()}
        </Button>
      </div>
      <nav
        aria-label={m.exr_move()}
        className="sticky bottom-0 -mx-4 mt-auto flex gap-2 border-t bg-canvas px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:-mb-6"
      >
        <Button className="min-h-11 flex-1" disabled={index === 0} onClick={() => show(index - 1)}>
          <CaretLeftIcon aria-hidden />
          {m.exr_previous()}
        </Button>
        {index < questions.length - 1 ? (
          <Button variant="primary" className="min-h-11 flex-1" onClick={() => show(index + 1)}>
            {m.exr_next()}
            <CaretRightIcon aria-hidden />
          </Button>
        ) : (
          <Button
            variant="primary"
            className="min-h-11 flex-1"
            disabled={over}
            onClick={() => ask("finish")}
          >
            {m.exr_hand_in()}
          </Button>
        )}
      </nav>
      {asking === "grid" && (
        <Dialog open onOpenChange={(visible) => !visible && ask(undefined)}>
          <DialogContent aria-describedby={undefined}>
            <DialogHeader>
              <DialogTitle>{m.exr_grid()}</DialogTitle>
            </DialogHeader>
            <DialogBody>
              <NumberGrid {...{ questions, open, index }} unsure={work.unsure} onPick={show} />
            </DialogBody>
            <DialogFooter>
              <Button
                variant="primary"
                className="min-h-11 sm:ml-auto"
                disabled={over}
                onClick={() => ask("finish")}
              >
                {m.exr_hand_in()}
              </Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
      )}
      {asking === "finish" && (
        <AskDialog
          title={m.exr_hand_in_ask()}
          about={
            open.length
              ? m.exr_hand_in_open({
                  count: formatNumber(open.length),
                  numbers: open.join(", "),
                })
              : m.exr_hand_in_about()
          }
          action={m.exr_hand_in()}
          send={finish}
          onDone={(next) => {
            saveExamDraft(child, exam.id, { waiting: {}, unsure: [] });
            onFinished(next);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </ExamFrame>
  );
}

/** Always says whether the answers are safe, and never in the tone of an alarm. */
function Saved({ work: { waits, stuck, refused } }: { work: ExamAnswers }) {
  const Icon = stuck ? CloudSlashIcon : CheckCircleIcon;
  const text = stuck
    ? m.exr_offline({ count: formatNumber(waits) })
    : refused
      ? m.exr_refused({ count: formatNumber(refused) })
      : waits
        ? m.exr_saving()
        : m.exr_saved();
  return (
    <output className="flex items-center gap-1.5 text-sm text-muted-foreground">
      <Icon
        aria-hidden
        className={cn("size-4 shrink-0", stuck ? "text-warning" : "text-success")}
      />
      {text}
    </output>
  );
}

/** When the time is over: sends what still waits, then asks the server, which ends the exam or knows of extra time. */
function useTimeUp(over: boolean, { flush }: ExamAnswers, onLook: () => void) {
  const end = useEffectEvent(async () => {
    await flush();
    onLook();
  });
  useEffect(() => {
    if (!over) return undefined;
    void end();
    const timer = setInterval(() => void end(), 2000);
    return () => clearInterval(timer);
  }, [over]);
}

/** Counts each time the student leaves the page, and looks at the clock of the server when they are back. */
function useAway(child: string, exam: string, onLook: () => void) {
  const back = useEffectEvent(onLook);
  useEffect(() => {
    const change = () => {
      if (document.visibilityState === "hidden") void reportAway(child, exam);
      else back();
    };
    document.addEventListener("visibilitychange", change);
    return () => document.removeEventListener("visibilitychange", change);
  }, [child, exam]);
}
