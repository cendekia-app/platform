import type { ChildPlan } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { HandHeartIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { LearningPlan } from "~/components/display/learning-plan";
import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";

import { answerLearningPlan, childLearningPlansQuery } from "../hooks/child-api";
import { PartCard } from "./part-card";
import { ReaderRow } from "./reader-row";

/** The learning plans the school made for the child; the guardian agrees or asks to talk first (0064 FR-010). */
export function ChildLearningPlans({ child }: { child: string }) {
  const client = useQueryClient();
  const query = useQuery(childLearningPlansQuery(child));
  const [asked, ask] = useState<{ plan: string; agree: boolean }>();
  const close = () => ask(undefined);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: childLearningPlansQuery(child).queryKey });
    toast.success(text);
    close();
  };
  return (
    <>
      <PartCard title={m.lpl_title()} icon={<HandHeartIcon />} query={query} only>
        {({ items }) => (
          <ul className="divide-y divide-border">
            {items.map((plan) => (
              <Plan key={plan.id} plan={plan} onAnswer={(agree) => ask({ plan: plan.id, agree })} />
            ))}
          </ul>
        )}
      </PartCard>
      {asked?.agree && (
        <AskDialog
          title={m.lpl_agree_ask()}
          about={m.lpl_agree_about()}
          action={m.lpl_agree()}
          send={() => answerLearningPlan(child, asked.plan, { agreed: true, note: "" })}
          onDone={() => settle(m.lpl_agreed())}
          onClose={close}
        />
      )}
      {asked && !asked.agree && (
        <FormDialog
          title={m.lpl_talk()}
          description={m.lpl_talk_about()}
          submit={m.lpl_talk_send()}
          send={(_, form) =>
            answerLearningPlan(child, asked.plan, { agreed: false, note: formText(form, "note") })
          }
          onSaved={() => settle(m.lpl_talked())}
          onClose={close}
        >
          {(errors) => (
            <Field label={m.lpl_talk_note()} error={errors.note}>
              <Textarea name="note" required maxLength={500} />
            </Field>
          )}
        </FormDialog>
      )}
    </>
  );
}

const standingOf = ({ state, reviewDue }: ChildPlan): { name: string; tone: BadgeTone } => {
  if (state === "shared") return { name: m.lpl_state_shared(), tone: "warning" };
  if (state === "ended") return { name: m.lpl_state_ended(), tone: "neutral" };
  return reviewDue
    ? { name: m.lpl_state_due(), tone: "info" }
    : { name: m.lpl_state_used(), tone: "success" };
};

function Plan({ plan, onAnswer }: { plan: ChildPlan; onAnswer: (agree: boolean) => void }) {
  const { name, tone } = standingOf(plan);
  return (
    <ReaderRow
      title={m.lpl_period({ from: shortPlainDay(plan.begins), to: shortPlainDay(plan.review) })}
      about={plan.goals.map(({ aim }) => aim).join(", ")}
      subtitle={m.lpl_about()}
      badge={<Badge tone={tone}>{name}</Badge>}
      foot={
        plan.state === "shared" && (
          <>
            <Button className="min-h-11" onClick={() => onAnswer(false)}>
              {m.lpl_talk()}
            </Button>
            <Button
              variant="primary"
              className="min-h-11 sm:ml-auto"
              onClick={() => onAnswer(true)}
            >
              {m.lpl_agree()}
            </Button>
          </>
        )
      }
    >
      {plan.endReason && (
        <p className="mb-5 text-sm text-muted-foreground">
          {m.lpl_ended_because({ reason: plan.endReason })}
        </p>
      )}
      <LearningPlan plan={plan} progress={plan.progress} />
    </ReaderRow>
  );
}
