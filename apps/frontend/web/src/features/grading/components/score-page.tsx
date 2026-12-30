import type { Gradebook, GradebookAssessment, GradebookPupil } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ListChecksIcon, RowsIcon, SlidersHorizontalIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useEffectEvent, useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import type { Semester } from "~/api/semesters";
import { ListState } from "~/components/directory/directory-card";
import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { SaveBar } from "~/components/forms/save-bar";
import { BackTitle } from "~/components/page/back-title";
import { useMediaQuery } from "~/hooks/use-media-query";

import { gradingApi, keys } from "../hooks/grading-api";
import { useScores, type Scores } from "../hooks/use-scores";
import { isComplete } from "../model/scores";
import { bookState } from "../model/state";
import { type Beside, NarrativeList } from "./narrative-list";
import { PlanSheet } from "./plan-sheet";
import { PupilSheet } from "./pupil-sheet";
import { ScoreColumn } from "./score-column";
import { ColumnRubric, type Judging, JudgeCell } from "./score-rubric";
import { ScoreTable } from "./score-table";

export type ScoreAccess = { update: boolean; submit: boolean; back: boolean };

type Props = {
  unit: string;
  semester: Semester;
  teaching: string;
  can: ScoreAccess;
  beside?: Beside;
  onDirty: (dirty: boolean) => void;
  onBack: () => void;
};

/** One subject of one class in one semester. */
export function ScorePage(props: Props) {
  const { unit, semester, teaching, onBack } = props;
  const query = useQuery({
    queryKey: keys.book(unit, semester.id, teaching),
    queryFn: () => gradingApi.book(unit, semester.id, teaching),
    // Children's results leave memory with the screen, and never change under a teacher's hands on a tab switch.
    gcTime: 0,
    refetchOnWindowFocus: false,
  });
  if (query.data) return <Book {...props} book={query.data} />;
  return (
    <Page>
      <PageHeader
        title={
          <BackTitle back={m.grd_back()} onBack={onBack}>
            {m.nav_gradebook()}
          </BackTitle>
        }
      />
      <Block>
        <Card>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </Card>
      </Block>
    </Page>
  );
}

type Asking = "plan" | "rubric" | "submit" | "short" | "return" | Judging | GradebookPupil;

/** What this person may do with the book as it stands. */
function movesOf(book: Gradebook, can: ScoreAccess) {
  const editable =
    can.update && book.mine && book.status === "open" && book.reportStatus === "draft";
  const narrative = book.reporting === "narrative";
  const planned = narrative || book.plan.length > 0;
  return {
    editable,
    planned,
    plan: editable && !narrative && planned,
    rubric: editable && !narrative && book.plan.some((assessment) => !assessment.sourced),
    submit: editable && can.submit && planned && book.items.length > 0,
    giveBack: can.back && book.canReturn && book.status === "submitted",
  };
}

/** How the book is scored: its assessments, and the rubric of a column. */
function SetUp({
  rubric,
  dirty,
  onAsk,
}: {
  rubric: boolean;
  dirty: boolean;
  onAsk: (asking: "plan" | "rubric") => void;
}) {
  return (
    <>
      <Button onClick={() => onAsk("plan")} disabled={dirty}>
        <SlidersHorizontalIcon aria-hidden />
        {m.grd_plan()}
      </Button>
      {rubric && (
        <Button onClick={() => onAsk("rubric")} disabled={dirty}>
          <RowsIcon aria-hidden />
          {m.rub_name()}
        </Button>
      )}
    </>
  );
}

function Book({ unit, semester, book, can, beside, onDirty, onBack }: Props & { book: Gradebook }) {
  const scores = useScores(unit, book);
  const [asking, ask] = useState<Asking>();
  const { editable, planned, ...moves } = movesOf(book, can);
  const dirty = scores.changes > 0;
  const report = useEffectEvent(onDirty);
  useEffect(() => {
    report(dirty);
    return () => report(false);
  }, [dirty]);

  const missing = book.items.filter((pupil) => !isComplete(book, pupil)).length;
  const submit = moves.submit && (
    <Button variant="primary" disabled={dirty} onClick={() => ask(missing ? "short" : "submit")}>
      {m.grd_submit()}
    </Button>
  );
  const giveBack = moves.giveBack && (
    <Button onClick={() => ask("return")}>{m.grd_return()}</Button>
  );
  // A rubric goes on an assessment, so only where there is a plan to change.
  const setUp = moves.plan && <SetUp rubric={moves.rubric} dirty={dirty} onAsk={ask} />;
  const state = bookState(book);
  const close = () => ask(undefined);
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.grd_back()} onBack={onBack}>
            {m.grd_title({ subject: book.subjectName, name: book.classGroupName })}
          </BackTitle>
        }
        meta={[
          <Badge key="state" tone={state.tone}>
            {state.label}
          </Badge>,
          semester.name,
          ...(book.mine || !book.staffName ? [] : [book.staffName]),
        ]}
        actions={
          (setUp || submit || giveBack) && (
            <>
              {setUp}
              {giveBack}
              {submit && <span className="contents max-sm:hidden">{submit}</span>}
            </>
          )
        }
      />
      <Standing book={book} />
      <Block className="flex flex-1 flex-col gap-3">
        {planned ? (
          <Entry
            book={book}
            scores={scores}
            editable={editable}
            beside={beside}
            onPupil={ask}
            onScore={(pupil, assessment) =>
              ask({ studentId: pupil.studentId, assessmentId: assessment.id })
            }
          />
        ) : (
          <NoPlan editable={editable} onPlan={() => ask("plan")} />
        )}
        {editable && dirty && <SaveBar work={scores} action={m.grd_save()} />}
      </Block>
      {submit && !dirty && <ActionDock>{submit}</ActionDock>}
      <Asked
        book={book}
        unit={unit}
        scores={scores}
        asking={asking}
        missing={missing}
        close={close}
      />
    </Page>
  );
}

function NoPlan({ editable, onPlan }: { editable: boolean; onPlan: () => void }) {
  return (
    <Card>
      <EmptyState
        icon={<ListChecksIcon />}
        title={m.grd_plan_empty()}
        description={editable ? m.grd_plan_empty_hint() : m.grd_plan_empty_read()}
        action={
          editable && (
            <Button variant="primary" onClick={onPlan}>
              {m.grd_plan_start()}
            </Button>
          )
        }
      />
    </Card>
  );
}

/** The sheet or question that was asked for. */
function Asked({
  book,
  unit,
  scores,
  asking,
  missing,
  close,
}: {
  book: Gradebook;
  unit: string;
  scores: Scores;
  asking: Asking | undefined;
  missing: number;
  close: () => void;
}) {
  const done = (text: string) => (next: Gradebook) => {
    scores.replace(next);
    close();
    toast.success(text);
  };
  return (
    <>
      {asking === "plan" && (
        <PlanSheet
          unit={unit}
          book={book}
          onSaved={done(m.grd_plan_saved())}
          onClose={() => {
            close();
            scores.reload();
          }}
        />
      )}
      {asking === "short" && (
        <MissingDialog
          title={m.grd_submit_short({ count: formatNumber(missing) })}
          lines={[
            book.reporting === "narrative"
              ? m.grd_submit_short_words()
              : m.grd_submit_short_about(),
          ]}
          onClose={close}
        />
      )}
      {asking === "submit" && (
        <AskDialog
          title={m.grd_submit_ask({ subject: book.subjectName, name: book.classGroupName })}
          about={m.grd_submit_about({ count: formatNumber(book.items.length) })}
          action={m.grd_submit()}
          send={() => gradingApi.handIn(unit, book)}
          onDone={done(m.grd_submitted())}
          onClose={() => {
            close();
            scores.reload();
          }}
        />
      )}
      {asking === "return" && (
        <ReasonDialog
          title={m.grd_return_ask({ subject: book.subjectName })}
          about={m.grd_return_about()}
          action={m.grd_return()}
          send={(reason) => gradingApi.giveBack(unit, book, reason)}
          onDone={done(m.grd_returned())}
          onClose={() => {
            close();
            scores.reload();
          }}
        />
      )}
      {asking === "rubric" && (
        <ColumnRubric
          unit={unit}
          book={book}
          onSaved={done(m.rub_attached())}
          onClose={() => {
            close();
            scores.reload();
          }}
        />
      )}
      {typeof asking === "object" && "assessmentId" in asking && (
        <JudgeCell
          unit={unit}
          book={book}
          cell={asking}
          onSaved={done(m.grd_saved())}
          onClose={() => {
            close();
            scores.reload();
          }}
        />
      )}
      {typeof asking === "object" && "name" in asking && (
        <PupilSheet
          unit={unit}
          book={book}
          pupil={book.items.find((p) => p.studentId === asking.studentId) ?? asking}
          draft={scores.drafts[asking.studentId]}
          onSaved={(next) => {
            scores.settled(asking.studentId, next);
            close();
            toast.success(m.grd_saved());
          }}
          onClose={close}
        />
      )}
    </>
  );
}

/** Why the scores cannot be changed, or why they came back. */
function Standing({ book }: { book: Gradebook }): ReactNode {
  if (book.reportStatus !== "draft") return <Notice title={m.grd_locked_report()} />;
  if (book.status === "submitted") return book.mine && <Notice title={m.grd_locked()} />;
  if (!book.returnReason) return null;
  return <Notice tone="warning" title={m.grd_returned_note({ reason: book.returnReason })} />;
}

function Entry({
  book,
  scores,
  editable,
  beside,
  onPupil,
  onScore,
}: {
  book: Gradebook;
  scores: Scores;
  editable: boolean;
  beside?: Beside;
  onPupil: (pupil: GradebookPupil) => void;
  onScore: (pupil: GradebookPupil, assessment: GradebookAssessment) => void;
}) {
  const wide = useMediaQuery("(min-width: 768px)");
  const [term, search] = useState("");
  // The pupils who were incomplete when the filter was set stay listed while they are filled in.
  const [left, leave] = useState<ReadonlySet<string>>();
  const missing = book.items.filter(
    (pupil) =>
      !isComplete(book, pupil, scores.drafts[pupil.studentId], scores.words[pupil.studentId]),
  );
  const pupils = book.items.filter(
    (pupil) =>
      (!left || left.has(pupil.studentId)) &&
      `${pupil.name} ${pupil.nis}`.toLowerCase().includes(term.trim().toLowerCase()),
  );
  const shared = {
    book,
    scores,
    editable,
    pupils,
    onPupil: editable ? onPupil : undefined,
    onScore,
  };
  const Sheet = wide ? ScoreTable : ScoreColumn;
  return (
    <Card>
      {book.items.length > 0 && (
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
      {pupils.length === 0 ? (
        <EmptyState
          title={
            book.items.length === 0
              ? m.grd_no_pupils()
              : left && !term
                ? m.grd_all_complete()
                : m.grd_no_match()
          }
        />
      ) : book.reporting === "narrative" ? (
        <NarrativeList {...shared} beside={beside} />
      ) : (
        <Sheet {...shared} />
      )}
    </Card>
  );
}
