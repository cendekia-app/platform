import type { ExamPupil, ExamSitting } from "@cendekia/api-client/exam";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ArrowUpTrayIcon } from "@heroicons/react/20/solid";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { SaveBar } from "~/components/forms/save-bar";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import type { Lessons } from "~/hooks/use-lessons";
import { useMediaQuery } from "~/hooks/use-media-query";

import { examApi, keys } from "../hooks/exam-api";
import { useAnswers, type Answers } from "../hooks/use-answers";
import { missingCount } from "../model/answers";
import { answerTable } from "../model/export";
import { sittingState, type ExamAccess } from "../model/paper";
import { AnswerList } from "./answer-list";
import { AnswerTable } from "./answer-table";
import { SittingBadge } from "./class-list";
import { ImportSheet } from "./import-sheet";
import { SendSheet } from "./send-sheet";

type Props = {
  unit: string;
  id: string;
  lessons: Lessons;
  can: ExamAccess;
  onDirty: (dirty: boolean) => void;
  onBack: () => void;
};

/** The answers of one class to one exam. */
export function AnswersPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = useQuery({
    queryKey: keys.sitting(unit, id),
    queryFn: () => examApi.sitting(unit, id),
    // Children's results leave memory with the screen, and never change under a teacher's hands on a tab switch.
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (query.data) return <Class {...props} sitting={query.data} />;
  return (
    <LoadingPage query={query} title={m.exm_answers()} back={m.exm_paper_back()} onBack={onBack} />
  );
}

type Asking = "import" | "send" | "short" | "discard";

function Class({ unit, sitting, can, onDirty, onBack }: Props & { sitting: ExamSitting }) {
  const answers = useAnswers(unit, sitting);
  const [asking, ask] = useState<Asking>();
  const { paper, items: pupils } = sitting;
  const editable = can.result && sitting.mine;
  const dirty = answers.work.changes > 0;
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);

  const missing = pupils.filter(({ complete }) => !complete).length;
  const send = editable && waitsToSend(sitting) && (
    <Button variant="primary" disabled={dirty} onClick={() => ask(missing ? "short" : "send")}>
      <PaperPlaneTiltIcon aria-hidden />
      {sitting.sentAt ? m.exm_send_again() : m.exm_send()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.exm_paper_back()} onBack={onBack}>
            {m.exm_answers_title({ title: paper.title, name: sitting.classGroupName })}
          </BackTitle>
        }
        meta={[
          <SittingBadge key="state" state={sittingState(sitting)} />,
          formatDate(new Date(sitting.heldOn)),
        ]}
        actions={
          <>
            {editable && sitting.started === 0 && !dirty && (
              <Button variant="ghost" onClick={() => ask("discard")}>
                {m.exm_take_back()}
              </Button>
            )}
            {editable && (
              <Button onClick={() => ask("import")}>
                <ArrowUpTrayIcon aria-hidden />
                {m.kit_import()}
              </Button>
            )}
            <ExportMenu
              subject={m.exm_export({ name: sitting.classGroupName })}
              table={() => answerTable(sitting)}
            />
            {send && <span className="contents max-sm:hidden">{send}</span>}
          </>
        }
      />
      <Block className="flex flex-1 flex-col gap-3">
        <Entry sitting={sitting} answers={answers} editable={editable} />
        {editable && dirty && <SaveBar work={answers.work} action={m.exm_answers_save()} />}
      </Block>
      {send && !dirty && <ActionDock>{send}</ActionDock>}
      {asking && (
        <Asked
          unit={unit}
          sitting={sitting}
          answers={answers}
          asking={asking}
          missing={missing}
          onClose={() => ask(undefined)}
          onBack={onBack}
        />
      )}
    </Page>
  );
}

/** Whether the grade book does not have these answers yet. */
const waitsToSend = ({ items, sentAt, sentCurrent }: ExamSitting) =>
  items.length > 0 && !(sentAt && sentCurrent);

/** What the open question or form needs to do its work. */
function Asked({
  unit,
  sitting,
  answers,
  asking,
  missing,
  onClose,
  onBack,
}: {
  unit: string;
  sitting: ExamSitting;
  answers: Answers;
  asking: Asking;
  missing: number;
  onClose: () => void;
  onBack: () => void;
}) {
  switch (asking) {
    case "import":
      return (
        <ImportSheet
          sitting={sitting}
          onBring={(found) => {
            answers.bring(found);
            onClose();
          }}
          onClose={onClose}
        />
      );
    case "short":
      return (
        <MissingDialog
          title={m.exm_short({ count: formatNumber(missing) })}
          lines={[m.exm_short_about()]}
          onClose={onClose}
        />
      );
    case "send":
      return (
        <SendSheet
          unit={unit}
          sitting={sitting}
          onSent={(sent) => {
            answers.replace(sent.sitting);
            onClose();
            toast.success(m.exm_sent({ count: formatNumber(sent.taken) }));
          }}
          onClose={() => {
            onClose();
            answers.reload();
          }}
        />
      );
    default:
      return (
        <AskDialog
          title={m.exm_take_back_ask({ name: sitting.classGroupName })}
          about={m.exm_take_back_about()}
          action={m.exm_take_back()}
          send={() => examApi.discardSitting(unit, sitting)}
          onDone={() => {
            answers.replace(sitting);
            toast.success(m.exm_taken_back());
            onBack();
          }}
          onClose={onClose}
        />
      );
  }
}

function Entry({
  sitting,
  answers,
  editable,
}: {
  sitting: ExamSitting;
  answers: Answers;
  editable: boolean;
}) {
  const wide = useMediaQuery("(min-width: 768px)");
  const [term, search] = useState("");
  // The pupils who were incomplete when the filter was set stay listed while they are filled in.
  const [left, leave] = useState<ReadonlySet<string>>();
  const items = sitting.paper.items;
  const missing = sitting.items.filter(
    (pupil) => missingCount(items, pupil, answers.drafts[pupil.studentId]) > 0,
  );
  const shows = (pupil: ExamPupil) =>
    (!left || left.has(pupil.studentId)) &&
    `${pupil.name} ${pupil.nis}`.toLowerCase().includes(term.trim().toLowerCase());
  const pupils = sitting.items.filter(shows);
  const View = wide ? AnswerTable : AnswerList;
  return (
    <Card>
      {sitting.items.length > 0 && (
        <Toolbar
          inset
          className="border-b"
          search={term}
          onSearch={search}
          placeholder={m.grd_search()}
          status={{
            value: left ? "missing" : "all",
            onChange: (value: "all" | "missing") =>
              leave(value === "missing" ? new Set(missing.map((p) => p.studentId)) : undefined),
            options: [
              { value: "all", label: m.grd_everyone() },
              { value: "missing", label: m.grd_only_missing(), count: missing.length },
            ],
          }}
        />
      )}
      {pupils.length ? (
        <View items={items} pupils={pupils} answers={answers} editable={editable} />
      ) : (
        <EmptyState
          title={
            sitting.items.length === 0
              ? m.grd_no_pupils()
              : left && !term
                ? m.exm_all_complete()
                : m.grd_no_match()
          }
        />
      )}
    </Card>
  );
}
