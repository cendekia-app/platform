import type { LessonPlan } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { PrinterIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Letterhead, Paper, PaperPreview, PrintJob } from "~/components/documents/paper";
import { BackTitle } from "~/components/page/back-title";
import { useLetterhead } from "~/hooks/use-letterhead";

type SheetProps = {
  plan: LessonPlan;
  subject: string;
  school: { name: string; number: string; address: string };
};

/** The plan for the teacher's file, or its texts for the pupils. An unfinished plan prints as a draft. */
export function PlanPrint({
  unit,
  plan,
  subject,
  onBack,
}: {
  unit: string;
  plan: LessonPlan;
  subject: string;
  onBack: () => void;
}) {
  const school = useLetterhead(unit);
  const [view, show] = useState<"plan" | "handout">("plan");
  const [printing, print] = useState(false);
  const handouts = plan.materials.some(({ text }) => text);
  const draft = view === "plan" && !plan.complete;
  const Sheet = view === "plan" ? PlanPaper : Handout;
  const sheet = school.data && <Sheet plan={plan} subject={subject} school={school.data} />;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.lrn_plan_back()} onBack={onBack}>
            {m.exm_print_title({ title: plan.title })}
          </BackTitle>
        }
        actions={
          <Button variant="primary" disabled={!sheet} onClick={() => print(true)}>
            <PrinterIcon aria-hidden />
            {m.exm_print()}
          </Button>
        }
      />
      <Block className="flex flex-col gap-3">
        {handouts && (
          <Segmented
            className="self-start"
            label={m.exm_sheets()}
            value={view}
            onChange={show}
            options={[
              { value: "plan", label: m.lrn_plan() },
              { value: "handout", label: m.lrn_materials() },
            ]}
          />
        )}
        <Card>
          <ListState query={school} explain={errorMessage}>
            {() => (
              <div className="bg-muted p-3 sm:p-6">
                <PaperPreview draft={draft}>{sheet}</PaperPreview>
              </div>
            )}
          </ListState>
        </Card>
      </Block>
      {printing && (
        <PrintJob draft={draft} onDone={() => print(false)}>
          {sheet}
        </PrintJob>
      )}
    </Page>
  );
}

const Line = ({ name, value }: { name: string; value: string }) => (
  <div className="flex gap-2">
    <dt className="w-32 shrink-0">{name}</dt>
    <dd>: {value}</dd>
  </div>
);

function PlanPaper({ plan, subject, school }: SheetProps) {
  const links = plan.materials.map(({ title, link }) => (link ? `${title}: ${link}` : title));
  return (
    <Paper>
      <Letterhead {...school} />
      <h2 className="doc-text-title mt-4 text-center uppercase">{m.lrn_plan()}</h2>
      <dl className="mt-3 flex flex-col gap-0.5">
        <Line name={m.exm_subject()} value={subject} />
        <Line name={m.exm_grade()} value={plan.grade} />
        <Line name={m.lrn_title()} value={plan.title} />
        <Line name={m.lrn_time()} value={m.lrn_meetings_of({ count: plan.meetings })} />
        {plan.authorName && <Line name={m.lrn_written_by()} value={plan.authorName} />}
      </dl>
      {[
        { name: m.lrn_goals(), text: plan.goals },
        { name: m.lrn_steps(), text: plan.steps },
        { name: m.lrn_assessment(), text: plan.assessment },
        { name: m.lrn_materials(), text: links.join("\n") },
      ]
        .filter(({ text }) => text)
        .map(({ name, text }) => (
          <section key={name} className="mt-4">
            <h3 className="font-bold">{name}</h3>
            <p className="whitespace-pre-line">{text}</p>
          </section>
        ))}
    </Paper>
  );
}

function Handout({ plan, subject, school }: SheetProps) {
  return (
    <Paper>
      <Letterhead {...school} />
      <h2 className="doc-text-title mt-4 text-center uppercase">{plan.title}</h2>
      <p className="text-center">{m.lrn_handout_for({ subject, grade: plan.grade })}</p>
      {Object.entries(plan.materials).map(
        ([place, { title, text, link }]) =>
          text && (
            <section key={place} className="mt-4">
              <h3 className="font-bold">{title}</h3>
              <p className="whitespace-pre-line">{text}</p>
              {link && <p>{link}</p>}
            </section>
          ),
      )}
    </Paper>
  );
}
