import type { GoalProgress, PlanAccommodation, PlanGoal } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import { momentText, plainDay } from "~/lib/day-text";
import { goalLevels, helpKinds, type PlanContent } from "~/lib/learning-plan";

import { Facts } from "./fact-list";

/** A learning plan as its support teacher and the guardian read it, with what was noted on every goal. */
export function LearningPlan<P extends GoalProgress>({
  plan,
  progress,
  goalAction,
  noteFoot,
  isVoid,
}: {
  plan: PlanContent;
  progress: readonly P[];
  goalAction?: (goal: PlanGoal) => ReactNode;
  noteFoot?: (note: P) => ReactNode;
  /** Only the school sees notes that were taken back. */
  isVoid?: (note: P) => boolean;
}) {
  return (
    <div className="flex flex-col gap-5 text-sm wrap-anywhere text-foreground">
      <Words title={m.lpl_strengths()} text={plan.strengths} />
      <Words title={m.lpl_barriers()} text={plan.barriers} />
      <Words title={m.lpl_needs()} text={plan.needs} />
      {plan.goals.length > 0 && (
        <Part title={m.lpl_goals()}>
          <ul className="flex flex-col divide-y">
            {plan.goals.map((goal) => (
              <li key={goal.id} className="flex flex-col gap-1 py-3 first:pt-0">
                <span className="font-medium">{goal.aim}</span>
                <Detail label={m.lpl_steps()} text={goal.steps} />
                <Detail label={m.lpl_measure()} text={goal.measure} />
                {goalAction?.(goal)}
                <Notes
                  items={progress.filter(({ goalId }) => goalId === goal.id)}
                  foot={noteFoot}
                  isVoid={isVoid}
                />
              </li>
            ))}
          </ul>
        </Part>
      )}
      {plan.accommodations.length > 0 && (
        <Part title={m.lpl_helps()}>
          <HelpList items={plan.accommodations} />
        </Part>
      )}
      <Facts
        items={[
          { label: m.lpl_assessed(), value: plainDay(plan.assessedOn) },
          { label: m.lpl_begins(), value: plainDay(plan.begins) },
          { label: m.lpl_review(), value: plainDay(plan.review) },
        ]}
      />
    </div>
  );
}

/** What a teacher does for the pupil, one line each. */
export function HelpList({ items }: { items: readonly PlanAccommodation[] }) {
  return (
    <ul className="flex flex-col gap-2 text-sm wrap-anywhere">
      {items.map(({ kind, detail }) => (
        <li key={kind + detail}>
          <span className="font-medium">{helpKinds[kind]()}:</span> {detail}
        </li>
      ))}
    </ul>
  );
}

function Notes<P extends GoalProgress>({
  items,
  foot,
  isVoid = () => false,
}: {
  items: readonly P[];
  foot?: ((note: P) => ReactNode) | undefined;
  isVoid?: ((note: P) => boolean) | undefined;
}) {
  if (items.length === 0) return null;
  return (
    <ul className="mt-2 flex flex-col gap-3 border-l-2 pl-3">
      {items.map((note) => (
        <li key={note.id} className="flex flex-col gap-1">
          <span className="flex flex-wrap items-center gap-2">
            {isVoid(note) ? (
              <Badge>{m.brd_state_cancelled()}</Badge>
            ) : (
              <Badge tone={goalLevels[note.level].tone}>{goalLevels[note.level].name()}</Badge>
            )}
            <span className="text-muted-foreground tabular">{momentText(note.recordedAt)}</span>
          </span>
          {note.note && (
            <span className={cn(isVoid(note) && "text-muted-foreground line-through")}>
              {note.note}
            </span>
          )}
          {foot?.(note)}
        </li>
      ))}
    </ul>
  );
}

const Part = ({ title, children }: { title: string; children: ReactNode }) => (
  <section className="flex flex-col gap-1.5">
    <h4 className="text-muted-foreground">{title}</h4>
    {children}
  </section>
);

const Words = ({ title, text }: { title: string; text: string }) =>
  text && (
    <Part title={title}>
      <p className="whitespace-pre-line">{text}</p>
    </Part>
  );

const Detail = ({ label, text }: { label: string; text: string }) =>
  text && (
    <span className="text-muted-foreground">
      {label}: {text}
    </span>
  );
