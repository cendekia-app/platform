import type {
  KeptProgress,
  PlanGoal,
  StudentPlan,
  StudentPlans,
} from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { Accordion } from "@cendekia/ui/components/accordion";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { LearningPlan } from "~/components/display/learning-plan";
import { AskDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { momentText, shortPlainDay } from "~/lib/day-text";

import { inclusiveApi, keys } from "../hooks/inclusive-api";
import { planStanding, sorted, standings } from "../model/standing";
import { AnswerSheet } from "./answer-sheet";
import { DraftSheet } from "./draft-sheet";
import { ProgressSheet } from "./progress-sheet";

type Asked =
  | { step: "write" }
  | { step: "share" | "answer" | "end"; plan: StudentPlan }
  | { step: "note"; plan: StudentPlan; goal: PlanGoal }
  | { step: "void"; note: KeptProgress };
type Ask = (asked: Asked) => void;

/** Every learning plan of one pupil and the next step for it (0064 FR-002 to FR-008). */
export function PupilPlansSheet({
  unit,
  student,
  onSaved,
  onClose,
}: {
  unit: string;
  student: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [asked, ask] = useState<Asked>();
  const query = useQuery({
    queryKey: keys.plans(unit, student),
    queryFn: () => inclusiveApi.plans(unit, student),
    gcTime: 0,
  });
  const back = () => ask(undefined);
  const settle = (text: string) => {
    back();
    onSaved(text);
  };
  if (asked && query.data) return <Step {...{ unit, pupil: query.data, asked, settle, back }} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{query.data?.studentName ?? "…"}</SheetTitle>
          <SheetDescription>{m.nav_learning_plans()}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {(pupil) => <Plans pupil={pupil} ask={ask} />}
          </ListState>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function Plans({ pupil, ask }: { pupil: StudentPlans; ask: Ask }) {
  const { making, used, ended } = sorted(pupil.plans);
  return (
    <div className="flex flex-col gap-8">
      {making && <Making plan={making} ask={ask} />}
      {used && <Used plan={used} pupil={pupil} renewable={!making} ask={ask} />}
      {!making && !used && (
        <Button
          variant="primary"
          className="self-start pointer-coarse:min-h-11"
          onClick={() => ask({ step: "write" })}
        >
          {m.inc_new()}
        </Button>
      )}
      {ended.length > 0 && (
        <section className="flex flex-col gap-1">
          <h3 className="font-medium">{m.inc_ended()}</h3>
          <Accordion
            className="-mx-4"
            items={ended.map((plan) => ({
              value: plan.id,
              title: m.lpl_period({
                from: shortPlainDay(plan.begins),
                to: shortPlainDay(plan.review),
              }),
              meta: plan.endReason,
              content: (
                <LearningPlan
                  plan={plan}
                  progress={plan.progress}
                  noteFoot={writerOf}
                  isVoid={voided}
                />
              ),
            }))}
          />
        </section>
      )}
    </div>
  );
}

/** A plan that is written, or waits for a guardian. */
function Making({ plan, ask }: { plan: StudentPlan; ask: Ask }) {
  const isDraft = plan.state === "draft";
  const share = () => ask({ step: "share", plan });
  const change = () => ask({ step: "write" });
  return (
    <PlanPart title={isDraft ? m.inc_making() : m.inc_waiting()} plan={plan}>
      {isDraft && plan.answerNote && (
        <Notice tone="warning" title={m.inc_returned()}>
          <span className="block">{plan.answerNote}</span>
        </Notice>
      )}
      <div className="mb-2 flex flex-wrap gap-2">
        {isDraft ? (
          <>
            {plan.answerNote ? (
              <>
                <Next onClick={change}>{m.inc_change()}</Next>
                <Later onClick={share}>{m.inc_share()}</Later>
              </>
            ) : (
              <>
                <Next onClick={share}>{m.inc_share()}</Next>
                <Later onClick={change}>{m.inc_change()}</Later>
              </>
            )}
          </>
        ) : (
          <Next onClick={() => ask({ step: "answer", plan })}>{m.inc_answer()}</Next>
        )}
        <Later onClick={() => ask({ step: "end", plan })}>{m.inc_drop()}</Later>
      </div>
      <LearningPlan plan={plan} progress={[]} />
    </PlanPart>
  );
}

/** The plan that teachers work with. */
function Used({
  plan,
  pupil,
  renewable,
  ask,
}: {
  plan: StudentPlan;
  pupil: StudentPlans;
  renewable: boolean;
  ask: Ask;
}) {
  const guardian = pupil.guardians.find(({ id }) => id === plan.guardianId)?.name;
  return (
    <PlanPart title={m.inc_used()} plan={plan}>
      {plan.agreedAt && (
        <p className="text-sm text-muted-foreground">
          {guardian
            ? m.inc_agreed_by({ name: guardian, moment: momentText(plan.agreedAt) })
            : m.inc_agreed({ moment: momentText(plan.agreedAt) })}
        </p>
      )}
      <div className="mb-2 flex flex-wrap gap-2">
        {renewable && <Later onClick={() => ask({ step: "write" })}>{m.inc_renew()}</Later>}
        <Later onClick={() => ask({ step: "end", plan })}>{m.inc_end()}</Later>
      </div>
      <LearningPlan
        plan={plan}
        progress={plan.progress}
        goalAction={(goal) => (
          <Button
            className="mt-1 self-start pointer-coarse:min-h-11"
            aria-label={`${m.inc_note()}: ${goal.aim}`}
            onClick={() => ask({ step: "note", plan, goal })}
          >
            {m.inc_note()}
          </Button>
        )}
        isVoid={voided}
        noteFoot={(note) => (
          <>
            {writerOf(note)}
            {note.mine && !note.voidReason && (
              <Button
                variant="ghost"
                className="-ml-3 self-start pointer-coarse:min-h-11"
                aria-label={`${m.hps_void()} ${momentText(note.recordedAt)}`}
                onClick={() => ask({ step: "void", note })}
              >
                {m.hps_void()}
              </Button>
            )}
          </>
        )}
      />
    </PlanPart>
  );
}

const voided = ({ voidReason }: KeptProgress) => !!voidReason;

const writerOf = ({ staffName, voidReason }: KeptProgress) => (
  <>
    {staffName && <span className="text-muted-foreground">{m.hps_by({ name: staffName })}</span>}
    {voidReason && (
      <span className="text-destructive-ink">{m.hps_voided_line({ reason: voidReason })}</span>
    )}
  </>
);

function PlanPart({
  title,
  plan,
  children,
}: {
  title: string;
  plan: StudentPlan;
  children: ReactNode;
}) {
  const { name, tone } = standings[planStanding(plan)];
  return (
    <section aria-label={title} className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-3">
        <h3 className="font-medium">{title}</h3>
        <Badge tone={tone}>{name()}</Badge>
      </div>
      {children}
    </section>
  );
}

type Act = { onClick: () => void; children: ReactNode };
const Next = (props: Act) => (
  <Button variant="primary" className="pointer-coarse:min-h-11" {...props} />
);
const Later = (props: Act) => <Button className="pointer-coarse:min-h-11" {...props} />;

function Step({
  unit,
  pupil,
  asked,
  settle,
  back,
}: {
  unit: string;
  pupil: StudentPlans;
  asked: Asked;
  settle: (text: string) => void;
  back: () => void;
}) {
  const { making, used } = sorted(pupil.plans);
  switch (asked.step) {
    case "write":
      return (
        <DraftSheet
          unit={unit}
          today={pupil.today}
          student={{ id: pupil.studentId, name: pupil.studentName }}
          {...(making && { draft: making })}
          {...(used && { used })}
          onSaved={() => settle(m.inc_saved())}
          onClose={back}
        />
      );
    case "share":
      return (
        <AskDialog
          title={m.inc_share_ask()}
          about={m.inc_share_about()}
          action={m.inc_share()}
          send={() => inclusiveApi.share(unit, asked.plan)}
          onDone={() => settle(m.inc_shared())}
          onClose={back}
        />
      );
    case "answer":
      return (
        <AnswerSheet
          unit={unit}
          plan={asked.plan.id}
          guardians={pupil.guardians}
          onSaved={settle}
          onClose={back}
        />
      );
    case "end":
      return (
        <ReasonDialog
          title={asked.plan.state === "agreed" ? m.inc_end() : m.inc_drop()}
          about={asked.plan.state === "agreed" ? m.inc_end_about() : m.inc_drop_about()}
          action={asked.plan.state === "agreed" ? m.inc_end() : m.inc_drop()}
          example={m.inc_end_example()}
          send={(reason) => inclusiveApi.end(unit, asked.plan.id, reason)}
          onDone={() => settle(m.inc_ended_done())}
          onClose={back}
        />
      );
    case "note":
      return (
        <ProgressSheet
          unit={unit}
          plan={asked.plan.id}
          goal={asked.goal}
          onSaved={() => settle(m.inc_noted())}
          onClose={back}
        />
      );
    case "void":
    default:
      return (
        <ReasonDialog
          title={m.hps_void()}
          about={m.inc_void_about()}
          action={m.hps_void()}
          example={m.hps_void_example()}
          send={(reason) => inclusiveApi.voidNote(unit, asked.note.id, reason)}
          onDone={() => settle(m.hps_voided())}
          onClose={back}
        />
      );
  }
}
