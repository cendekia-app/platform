import type { Assignment } from "@cendekia/api-client/learning";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { ArrowUpTrayIcon } from "@heroicons/react/20/solid";
import { PaperPlaneTiltIcon, PencilSimpleIcon, RowsIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Told } from "~/components/display/told";
import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { SaveBar } from "~/components/forms/save-bar";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { RubricPickDialog } from "~/components/rubric/rubric-pick-dialog";

import { keys, learningApi } from "../hooks/learning-api";
import { useWork } from "../hooks/use-work";
import { workTable } from "../model/work";
import { AssignmentForm } from "./assignment-form";
import { AssignmentState } from "./assignment-state";
import { ImportSheet } from "./import-sheet";
import { SendSheet } from "./send-sheet";
import { WorkList } from "./work-list";

type Props = {
  unit: string;
  id: string;
  canWrite: boolean;
  screens: boolean;
  /** The school scores with rubrics and this person may. */
  rubrics: boolean;
  onDirty: (dirty: boolean) => void;
  onBack: () => void;
};

/** The work of one class for one assignment. */
export function WorkPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.assignment(unit, id),
    queryFn: () => learningApi.assignment(unit, id),
    // Children's results leave memory with the screen, and never change under a teacher's hands on a tab switch.
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (query.data) return <Work {...props} assignment={query.data} />;
  return (
    <LoadingPage
      query={query}
      title={m.nav_assignments()}
      back={m.lrn_works_back()}
      onBack={onBack}
    />
  );
}

type Asking = "edit" | "rubric" | "import" | "send" | "short" | "discard";

function Work({
  unit,
  assignment,
  canWrite,
  screens,
  rubrics,
  onDirty,
  onBack,
}: Props & { assignment: Assignment }) {
  const work = useWork(unit, assignment);
  const [asking, ask] = useState<Asking>();
  const { title, topic, instructions, classGroupName, dueOn, items } = assignment;
  const editable = canWrite && assignment.mine;
  const dirty = work.work.changes > 0;
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);

  const open = items.filter(({ done }) => !done).length;
  const hasScore = items.some(({ score }) => score !== undefined);
  const send = editable && waitsToSend(assignment) && (
    <Button
      variant="primary"
      disabled={dirty}
      onClick={() => ask(open || !hasScore ? "short" : "send")}
    >
      <PaperPlaneTiltIcon aria-hidden />
      {assignment.sentAt ? m.exm_send_again() : m.exm_send()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.lrn_works_back()} onBack={onBack}>
            {m.exm_answers_title({ title, name: classGroupName })}
          </BackTitle>
        }
        meta={[
          <AssignmentState key="state" line={assignment} />,
          m.lrn_due({ day: formatDate(new Date(dueOn)) }),
          assignment.onScreen && <Tag key="screen">{m.exm_screen()}</Tag>,
        ].filter(Boolean)}
        actions={
          <>
            {editable && <Changes {...{ assignment, dirty, rubrics }} onAsk={ask} />}
            <ExportMenu
              subject={m.lrn_export({ title, name: classGroupName })}
              table={() => workTable(assignment)}
            />
            {send && <span className="contents max-sm:hidden">{send}</span>}
          </>
        }
      />
      <Block className="flex flex-1 flex-col gap-3">
        <WorkList {...{ assignment, work, editable }} />
        <Card>
          <dl className="flex flex-col gap-3 px-5 py-4 text-sm">
            <Told name={m.lrn_topic()} text={topic} />
            {instructions && <Told name={m.lrn_instructions()} text={instructions} />}
          </dl>
        </Card>
        {editable && dirty && <SaveBar work={work.work} action={m.lrn_work_save()} />}
      </Block>
      {send && !dirty && <ActionDock>{send}</ActionDock>}
      {asking && (
        <Asked
          {...{ unit, assignment, work, asking, screens, open, onBack }}
          onClose={() => ask(undefined)}
        />
      )}
    </Page>
  );
}

/** Whether the scores belong in the grade book and are not there yet. */
const waitsToSend = ({ scored, items, sentAt, sentCurrent }: Assignment) =>
  scored && items.length > 0 && !(sentAt && sentCurrent);

function Changes({
  assignment: { recorded, scored, rubric },
  dirty,
  rubrics,
  onAsk,
}: {
  assignment: Assignment;
  dirty: boolean;
  rubrics: boolean;
  onAsk: (asking: Asking) => void;
}) {
  return (
    <>
      {!recorded && !dirty && (
        <Button variant="ghost" onClick={() => onAsk("discard")}>
          {m.lrn_discard()}
        </Button>
      )}
      {!dirty && (
        <Button onClick={() => onAsk("edit")}>
          <PencilSimpleIcon aria-hidden />
          {m.tt_edit()}
        </Button>
      )}
      {rubrics && scored && !dirty && (
        <Button onClick={() => onAsk("rubric")}>
          <RowsIcon aria-hidden />
          {m.rub_name()}
        </Button>
      )}
      {/* Typed scores are refused where a rubric gives them. */}
      {scored && !rubric && (
        <Button onClick={() => onAsk("import")}>
          <ArrowUpTrayIcon aria-hidden />
          {m.kit_import()}
        </Button>
      )}
    </>
  );
}

/** What the open question or form needs to do its work. */
function Asked({
  unit,
  assignment,
  work,
  asking,
  screens,
  open,
  onBack,
  onClose,
}: {
  unit: string;
  assignment: Assignment;
  work: ReturnType<typeof useWork>;
  asking: Asking;
  screens: boolean;
  /** How many pupils still miss something. */
  open: number;
  onBack: () => void;
  onClose: () => void;
}) {
  const saved = (next: Assignment) => {
    work.replace(next);
    onClose();
  };
  switch (asking) {
    case "edit":
      return (
        <AssignmentForm
          title={m.lrn_work_edit()}
          submit={m.lrn_work_edit_save()}
          text={assignment}
          screens={screens}
          send={(_, text) => learningApi.saveAssignment(unit, assignment, text)}
          onSaved={saved}
          onClose={() => {
            onClose();
            work.reload();
          }}
        />
      );
    case "rubric":
      return (
        <RubricPickDialog
          unit={unit}
          targets={[
            {
              value: assignment.id,
              label: assignment.title,
              worth: 100,
              criteria: assignment.rubric,
            },
          ]}
          send={(_, rubricId) => learningApi.setRubric(unit, assignment, rubricId)}
          onSaved={(next) => {
            saved(next);
            toast.success(m.rub_attached());
          }}
          onClose={() => {
            onClose();
            work.reload();
          }}
        />
      );
    case "import":
      return (
        <ImportSheet
          pupils={assignment.items}
          onBring={(found) => {
            work.bring(found);
            onClose();
          }}
          onClose={onClose}
        />
      );
    case "short":
      return (
        <MissingDialog
          title={open ? m.lrn_short({ count: formatNumber(open) }) : m.lrn_no_score()}
          lines={[open ? m.lrn_short_about() : m.lrn_no_score_about()]}
          onClose={onClose}
        />
      );
    case "send":
      return (
        <SendSheet
          unit={unit}
          assignment={assignment}
          onSent={(sent) => {
            saved(sent.assignment);
            toast.success(m.exm_sent({ count: formatNumber(sent.taken) }));
          }}
          onClose={() => {
            onClose();
            work.reload();
          }}
        />
      );
    default:
      return (
        <AskDialog
          title={m.lrn_discard_ask({ title: assignment.title, name: assignment.classGroupName })}
          about={m.lrn_discard_about()}
          action={m.lrn_discard()}
          send={() => learningApi.discard(unit, assignment)}
          onDone={() => {
            work.replace(assignment);
            toast.success(m.lrn_discarded());
            onBack();
          }}
          onClose={onClose}
        />
      );
  }
}
