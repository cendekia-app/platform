import type { StudentExam, StudentExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Notice } from "@cendekia/ui/components/notice";
import { cn } from "@cendekia/ui/lib/utils";
import { CaretLeftIcon, CaretRightIcon, GridFourIcon } from "@phosphor-icons/react";
import { useEffect, useEffectEvent, useState } from "react";

import { FormError } from "~/api/errors";
import { AskDialog } from "~/components/forms/ask-dialog";
import { useNow } from "~/hooks/use-now";
import { type ExamDraft, saveExamDraft } from "~/lib/exam-drafts";

import { finishExam } from "../hooks/room-api";
import { useClosedClipboard } from "../hooks/use-closed-clipboard";
import { useExamAnswers, type ExamAnswers } from "../hooks/use-exam-answers";
import { usePresence } from "../hooks/use-presence";
import { isText, openNumbers } from "../model/answer";
import { secondsUntil } from "../model/clock";
import { HiddenMark } from "./hidden-mark";
import { NumberGrid, NumberLegend, NumberStrip } from "./number-grid";
import { QuestionPane } from "./question-pane";
import { ReviewView } from "./review-view";
import { RoomBar, type TextSize } from "./room-bar";
import { RoomCover } from "./room-cover";

/** One question at a time, with the time left, what is saved, and a way to every other question. */
export function ExamRoom({
  child,
  exam,
  questions,
  trace,
  draft,
  deadline,
  onLook,
  onFinished,
}: {
  child: string;
  exam: StudentExam;
  questions: readonly StudentExamQuestion[];
  /** Makes the hidden mark of this student. */
  trace: number;
  /** What this device still kept from before. */
  draft: ExamDraft;
  deadline: number;
  /** Asks the server where the exam stands. */
  onLook: () => void;
  onFinished: (exam: StudentExam) => void;
}) {
  const work = useExamAnswers(child, exam.id, questions, draft);
  const presence = usePresence({ child, exam, deadline, onLook });
  const clipboard = useClosedClipboard(presence);
  const left = secondsUntil(deadline, useNow(1000));
  const over = left === 0;
  useTimeUp(over, work, onLook);
  /** One past the last question is the look back before handing in. */
  const [index, go] = useState(0);
  const [size, setSize] = useState<TextSize>("1");
  const [asking, ask] = useState<"grid" | "finish">();
  const total = questions.length;
  const question = questions[index];
  const open = openNumbers(questions, work.answers);
  const { standing, leaves, covered, guarded } = presence;
  const closed = covered || standing === "held" || standing === "moved";
  const show = (next: number) => {
    if (next < 0 || next > total) return;
    void work.flush();
    go(next);
    ask(undefined);
  };
  const map = {
    questions,
    open,
    unsure: work.unsure,
    index,
    onPick: show,
  };
  async function finish() {
    if (!(await work.flush())) throw new FormError(m.exr_not_sent());
    return finishExam(child, exam.id);
  }
  return (
    <div
      className={cn(
        "flex min-h-dvh flex-col bg-canvas text-foreground md:h-dvh md:overflow-hidden",
        guarded && "select-none print:hidden",
      )}
      {...clipboard.props}
    >
      <RoomBar title={exam.title} {...{ left, work, size }} onSize={setSize} />
      {closed ? (
        <main className="flex flex-1 flex-col">
          <RoomCover {...{ standing, leaves, onLook }} />
        </main>
      ) : (
        <>
          {guarded && <HiddenMark trace={trace} />}
          <NumberStrip {...map} />
          <div className="flex min-h-0 flex-1">
            <main className="@container flex min-w-0 flex-1 flex-col">
              {over && (
                <Notice
                  tone="warning"
                  className="m-4 mb-0"
                  title={work.waits ? m.exr_over_waiting() : m.exr_over()}
                />
              )}
              {question ? (
                <QuestionPane
                  key={question.id}
                  {...{ question, total, work, size }}
                  number={index + 1}
                  disabled={over}
                  onAnswer={(value) => {
                    if (isText(question.kind))
                      clipboard.typed(work.answers[question.id] ?? "", value);
                    work.answer(question, value);
                  }}
                  onMove={(step) => show(index + step)}
                />
              ) : (
                <ReviewView {...map} />
              )}
            </main>
            {question && (
              <aside
                aria-label={m.exr_grid()}
                className="hidden w-72 shrink-0 overflow-y-auto py-6 pr-6 lg:block"
              >
                <div className="flex flex-col gap-5 rounded-xl bg-card p-4 shadow-card">
                  <NumberGrid {...map} />
                  <NumberLegend total={total} open={open.length} unsure={work.unsure.length} />
                </div>
              </aside>
            )}
          </div>
          <nav
            aria-label={m.exr_move()}
            className="sticky bottom-0 z-20 flex items-center gap-2 border-t bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] lg:px-6"
          >
            <Button className="min-h-11" disabled={index === 0} onClick={() => show(index - 1)}>
              <CaretLeftIcon aria-hidden />
              <span className="max-sm:sr-only">{m.exr_previous()}</span>
            </Button>
            {question && (
              <Button
                className="min-h-11 flex-1 lg:invisible"
                aria-label={m.exr_grid()}
                onClick={() => ask("grid")}
              >
                <GridFourIcon aria-hidden />
                {formatNumber(index + 1)} / {formatNumber(total)}
              </Button>
            )}
            {question ? (
              <Button variant="primary" className="min-h-11" onClick={() => show(index + 1)}>
                {index < total - 1 ? m.exr_next() : m.exr_check()}
                <CaretRightIcon aria-hidden />
              </Button>
            ) : (
              <Button
                variant="primary"
                className="ml-auto min-h-11"
                disabled={over}
                onClick={() => ask("finish")}
              >
                {m.exr_hand_in()}
              </Button>
            )}
          </nav>
        </>
      )}
      {asking === "grid" && !closed && (
        <Dialog open onOpenChange={(visible) => !visible && ask(undefined)}>
          <DialogContent aria-describedby={undefined}>
            <DialogHeader>
              <DialogTitle>{m.exr_grid()}</DialogTitle>
            </DialogHeader>
            <DialogBody className="flex flex-col gap-5">
              <NumberLegend total={total} open={open.length} unsure={work.unsure.length} />
              <NumberGrid {...map} />
              <Button className="min-h-11" onClick={() => show(total)}>
                {m.exr_check()}
              </Button>
            </DialogBody>
          </DialogContent>
        </Dialog>
      )}
      {asking === "finish" && !closed && (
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
            void saveExamDraft(child, exam.id);
            onFinished(next);
          }}
          onClose={() => ask(undefined)}
        />
      )}
    </div>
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
