import type { ExamPupil, ExamSitting } from "@cendekia/api-client/exam";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ArrowUpTrayIcon } from "@heroicons/react/20/solid";
import { PaperPlaneTiltIcon, PencilSimpleIcon, RowsIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState } from "react";
import { toast } from "sonner";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { SaveBar } from "~/components/forms/save-bar";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import { RubricPickDialog } from "~/components/rubric/rubric-pick-dialog";
import type { Lessons } from "~/hooks/use-lessons";
import { useMediaQuery } from "~/hooks/use-media-query";
import { useUnitZone } from "~/hooks/use-unit-zone";

import { examApi, keys } from "../hooks/exam-api";
import { useAnswers, type Answers } from "../hooks/use-answers";
import { missingCount } from "../model/answers";
import { answerTable } from "../model/export";
import { sittingState, type ExamAccess } from "../model/paper";
import { textItems } from "../model/progress";
import { AlikeView } from "./alike-view";
import { AnswerList } from "./answer-list";
import { AnswerTable } from "./answer-table";
import { ScreenTag, SittingBadge } from "./class-list";
import { ImportSheet } from "./import-sheet";
import { ProgressView } from "./progress-view";
import { SendSheet } from "./send-sheet";
import { ArrangeForm } from "./sitting-form";
import { TextsView } from "./texts-view";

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

type Asking = "import" | "send" | "short" | "discard" | "arrange" | "rubric";
type View = "progress" | "answers" | "texts" | "alike";

type ClassProps = {
  unit: string;
  sitting: ExamSitting;
  can: Props["can"];
  answers: ReturnType<typeof useAnswers>;
  zone: ReturnType<typeof useUnitZone>;
};

const essays = ({ paper }: ExamSitting) =>
  paper.items.filter(({ question }) => question.kind === "essay");

function ClassActions({
  sitting,
  editable,
  dirty,
  rubrics,
  onAsk,
}: {
  sitting: ExamSitting;
  rubrics: boolean;
  editable: boolean;
  dirty: boolean;
  onAsk: (asking: Asking) => void;
}) {
  return (
    <>
      {editable && sitting.started === 0 && !dirty && (
        <>
          <Button variant="ghost" onClick={() => onAsk("discard")}>
            {m.exm_take_back()}
          </Button>
          <Button onClick={() => onAsk("arrange")}>
            <PencilSimpleIcon aria-hidden />
            {m.exm_arrange()}
          </Button>
        </>
      )}
      {editable && rubrics && !dirty && essays(sitting).length > 0 && (
        <Button onClick={() => onAsk("rubric")}>
          <RowsIcon aria-hidden />
          {m.rub_name()}
        </Button>
      )}
      {editable && !sitting.screen && (
        <Button onClick={() => onAsk("import")}>
          <ArrowUpTrayIcon aria-hidden />
          {m.kit_import()}
        </Button>
      )}
      <ExportMenu
        subject={m.exm_export({ name: sitting.classGroupName })}
        table={() => answerTable(sitting)}
      />
    </>
  );
}

function ClassViews({
  unit,
  sitting,
  answers,
  can,
  zone,
  editable,
  dirty,
  view,
  setView,
}: ClassProps & {
  editable: boolean;
  dirty: boolean;
  view: View;
  setView: (view: View) => void;
}) {
  const { screen } = sitting;
  if (!screen) return <Entry {...{ sitting, answers, editable }} />;
  return (
    <>
      <Segmented
        className="self-start"
        label={m.exm_views()}
        value={view}
        onChange={(next) => {
          setView(next);
          // Pupils go on while the page is open; what a teacher typed is never replaced.
          if (!dirty) answers.reload();
        }}
        options={[
          { value: "progress", label: m.exm_view_progress() },
          { value: "answers", label: m.exm_answers() },
          ...(textItems(sitting).length
            ? [{ value: "texts" as const, label: m.exm_view_texts() }]
            : []),
          ...(can.result ? [{ value: "alike" as const, label: m.exm_view_alike() }] : []),
        ]}
      />
      {view === "progress" && (
        <ProgressView
          {...{ unit, screen, zone, editable }}
          sitting={sitting.id}
          started={sitting.started}
          onMoved={() => !dirty && answers.reload()}
          onExtended={answers.reload}
        />
      )}
      {view === "answers" && <Entry {...{ sitting, answers, editable }} />}
      {view === "texts" && <TextsView {...{ sitting, answers, editable }} />}
      {view === "alike" && <AlikeView sitting={sitting} />}
    </>
  );
}

function ClassDialogs({
  unit,
  sitting,
  can,
  answers,
  zone,
  asking,
  missing,
  setView,
  onBack,
  onClose: close,
}: ClassProps & {
  asking: Asking;
  missing: number;
  setView: (view: View) => void;
  onBack: () => void;
  onClose: () => void;
}) {
  return (
    <>
      {asking === "import" && (
        <ImportSheet
          sitting={sitting}
          onBring={(found) => {
            answers.bring(found);
            close();
          }}
          onClose={close}
        />
      )}
      {asking === "rubric" && (
        <RubricPickDialog
          unit={unit}
          targets={essays(sitting).map(({ number, maxPoints, rubric }) => ({
            value: String(number),
            label: m.exm_number_of({ number }),
            worth: maxPoints,
            criteria: rubric,
          }))}
          send={(number, rubricId) => examApi.setRubric(unit, sitting, Number(number), rubricId)}
          onSaved={(next) => {
            answers.replace(next);
            close();
            toast.success(m.rub_attached());
          }}
          onClose={() => {
            close();
            answers.reload();
          }}
        />
      )}
      {asking === "arrange" && (
        <ArrangeForm
          {...{ unit, zone, sitting }}
          screens={can.screens}
          locks={can.locks}
          onSaved={(next) => {
            answers.replace(next);
            setView(next.screen ? "progress" : "answers");
            close();
            toast.success(m.exm_arranged());
          }}
          onClose={() => {
            close();
            answers.reload();
          }}
        />
      )}
      {asking === "short" && (
        <MissingDialog
          title={m.exm_short({ count: formatNumber(missing) })}
          lines={[m.exm_short_about()]}
          onClose={close}
        />
      )}
      {asking === "send" && (
        <SendSheet
          unit={unit}
          sitting={sitting}
          onSent={(sent) => {
            answers.replace(sent.sitting);
            close();
            toast.success(m.exm_sent({ count: formatNumber(sent.taken) }));
          }}
          onClose={() => {
            close();
            answers.reload();
          }}
        />
      )}
      {asking === "discard" && (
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
          onClose={close}
        />
      )}
    </>
  );
}

function Class({ unit, sitting, can, onDirty, onBack }: Props & { sitting: ExamSitting }) {
  const answers = useAnswers(unit, sitting);
  const [asking, ask] = useState<Asking>();
  const zone = useUnitZone(unit);
  const { screen } = sitting;
  const [view, setView] = useState<View>(() =>
    screen && Date.now() < Date.parse(screen.closesAt) ? "progress" : "answers",
  );
  const { paper, items: pupils } = sitting;
  const editable = can.result && sitting.mine;
  const dirty = answers.work.changes > 0;
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);

  const missing = pupils.filter(({ complete }) => !complete).length;
  const close = () => ask(undefined);
  const send = editable &&
    view !== "progress" &&
    pupils.length > 0 &&
    !(sitting.sentAt && sitting.sentCurrent) && (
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
          screen && <ScreenTag key="screen" />,
        ].filter(Boolean)}
        actions={
          <>
            <ClassActions {...{ sitting, editable, dirty }} rubrics={can.rubrics} onAsk={ask} />
            {send && <span className="contents max-sm:hidden">{send}</span>}
          </>
        }
      />
      <Block className="flex flex-1 flex-col gap-3">
        <ClassViews {...{ unit, sitting, answers, can, zone, editable, dirty, view, setView }} />
        {editable && dirty && <SaveBar work={answers.work} action={m.exm_answers_save()} />}
      </Block>
      {send && !dirty && <ActionDock>{send}</ActionDock>}
      {asking && (
        <ClassDialogs
          {...{ unit, sitting, can, answers, zone, asking, missing, setView, onBack }}
          onClose={close}
        />
      )}
    </Page>
  );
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
