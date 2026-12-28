import type { LessonMaterial, LessonPlan } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CopyIcon, PencilSimpleIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import type { Lessons } from "~/hooks/use-lessons";

import { keys, learningApi } from "../hooks/learning-api";
import { PlanPrint } from "./plan-print";
import { PlanSheet } from "./plan-sheet";
import { PlanState } from "./plan-state";

type Props = {
  unit: string;
  id: string;
  lessons: Lessons;
  writes: boolean;
  onOpen: (id: string) => void;
  onBack: () => void;
};

/** One lesson plan to read, print, change or copy. */
export function PlanPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.plan(unit, id),
    queryFn: () => learningApi.plan(unit, id),
  });
  if (query.data) return <Plan {...props} plan={query.data} />;
  return (
    <LoadingPage query={query} title={m.lrn_plan()} back={m.lrn_plans_back()} onBack={onBack} />
  );
}

function Plan({ unit, plan, lessons, writes, onOpen, onBack }: Props & { plan: LessonPlan }) {
  const client = useQueryClient();
  const [asking, ask] = useState<"edit" | "copy" | "print">();
  const subject = lessons.subjectName(plan.subjectId);
  if (asking === "print")
    return <PlanPrint unit={unit} plan={plan} subject={subject} onBack={() => ask(undefined)} />;
  const teaches = lessons.mine.some(({ subjectId }) => subjectId === plan.subjectId);
  const saved = (next: LessonPlan) => {
    client.setQueryData(keys.plan(unit, next.id), next);
    void client.invalidateQueries({ queryKey: keys.plans(unit) });
    void client.invalidateQueries({ queryKey: keys.schedule(unit) });
    ask(undefined);
    toast.success(m.lrn_plan_saved());
    if (next.id !== plan.id) onOpen(next.id);
  };
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.lrn_plans_back()} onBack={onBack}>
            {plan.title}
          </BackTitle>
        }
        meta={[
          <PlanState key="state" complete={plan.complete} />,
          subject,
          plan.grade,
          m.lrn_meetings_of({ count: plan.meetings }),
          !plan.mine && plan.authorName && m.exm_by({ name: plan.authorName }),
        ].filter(Boolean)}
        actions={
          <>
            {writes && teaches && (
              <Button onClick={() => ask("copy")}>
                <CopyIcon aria-hidden />
                {m.lrn_copy()}
              </Button>
            )}
            <Button onClick={() => ask("print")}>
              <PrinterIcon aria-hidden />
              {m.exm_print()}
            </Button>
            {writes && plan.mine && (
              <Button variant="primary" onClick={() => ask("edit")}>
                <PencilSimpleIcon aria-hidden />
                {m.tt_edit()}
              </Button>
            )}
          </>
        }
      />
      <Block>
        <Card>
          <div className="flex flex-col divide-y px-5 text-sm">
            <Part name={m.lrn_goals()}>{plan.goals}</Part>
            <Part name={m.lrn_steps()}>{plan.steps}</Part>
            <Part name={m.lrn_assessment()}>{plan.assessment}</Part>
            {plan.materials.length > 0 && (
              <Part name={m.lrn_materials()}>
                <Materials materials={plan.materials} />
              </Part>
            )}
          </div>
        </Card>
      </Block>
      {(asking === "edit" || asking === "copy") && (
        <PlanSheet
          unit={unit}
          lessons={lessons.mine}
          plan={plan}
          copy={asking === "copy"}
          onSaved={saved}
          onClose={() => {
            ask(undefined);
            void client.invalidateQueries({ queryKey: keys.plan(unit, plan.id) });
          }}
        />
      )}
    </Page>
  );
}

const Part = ({ name, children }: { name: string; children: ReactNode }) => (
  <section className="grid gap-x-8 gap-y-2 py-5 md:grid-cols-[12rem_1fr]">
    <h2 className="font-semibold">{name}</h2>
    <div className="max-w-prose min-w-0 whitespace-pre-line">
      {children || <span className="text-muted-foreground">{m.lrn_part_empty()}</span>}
    </div>
  </section>
);

const Materials = ({ materials }: { materials: readonly LessonMaterial[] }) => (
  <ul className="flex flex-col gap-4 whitespace-normal">
    {Object.entries(materials).map(([place, { title, text, link }]) => (
      <li key={place} className="flex flex-col gap-1">
        <h3 className="font-medium">{title}</h3>
        {text && <p className="whitespace-pre-line">{text}</p>}
        {link && (
          <a
            href={link}
            target="_blank"
            rel="noopener noreferrer"
            className="self-start break-all text-primary-ink underline underline-offset-4"
          >
            {link}
          </a>
        )}
      </li>
    ))}
  </ul>
);
