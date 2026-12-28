import type { ExamPaper, ExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { DotsThreeIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { AskDialog } from "~/components/forms/ask-dialog";
import { BackTitle } from "~/components/page/back-title";
import { LoadingPage } from "~/components/page/loading-page";
import type { Lessons } from "~/hooks/use-lessons";
import { useUnitZone } from "~/hooks/use-unit-zone";

import { examApi, keys } from "../hooks/exam-api";
import { headOf, usePaper, usePaperQuery } from "../hooks/use-paper";
import { nextStep, type ExamAccess } from "../model/paper";
import { AnalysisView } from "./analysis-view";
import { ClassList } from "./class-list";
import { PaperForm } from "./paper-form";
import { PaperItems, type Adding } from "./paper-items";
import { PaperPrint } from "./paper-print";
import { PaperState } from "./paper-state";
import { PasteSheet } from "./paste-sheet";
import { PickSheet } from "./pick-sheet";
import { QuestionSheet } from "./question-sheet";
import { SittingForm } from "./sitting-form";

type Props = {
  unit: string;
  id: string;
  lessons: Lessons;
  can: ExamAccess;
  onClass: (sitting: string) => void;
  onBack: () => void;
};

/** One exam: its questions, its papers to print, the classes that take it and what the answers say. */
export function PaperPage(props: Props) {
  const { unit, id, onBack } = props;
  const query = usePaperQuery(unit, id);
  if (query.data) return <Exam {...props} paper={query.data} />;
  return (
    <LoadingPage query={query} title={m.exm_paper()} back={m.exm_papers_back()} onBack={onBack} />
  );
}

type View = "questions" | "classes" | "analysis";
type Asking = Adding | "edit" | "finalize" | "reopen" | "discard" | "class";

function Exam({ unit, paper, lessons, can, onClass, onBack }: Props & { paper: ExamPaper }) {
  const draft = usePaper(unit, paper);
  const final = paper.status === "final";
  const owner = can.paper && paper.mine;
  const teaches = lessons.mine.some(({ subjectId }) => subjectId === paper.subjectId);
  const gives = final && can.result && teaches;
  const [view, setView] = useState<View>(final && paper.sittings.length ? "classes" : "questions");
  const [asking, ask] = useState<Asking>();
  const [printing, print] = useState(false);
  if (printing)
    return (
      <PaperPrint
        unit={unit}
        paper={paper}
        subject={lessons.subjectName(paper.subjectId)}
        onBack={() => print(false)}
      />
    );
  const step = nextStep(paper);
  const primary = primaryStep(step, owner, gives);
  const main = primary && (
    <Button variant="primary" onClick={() => ask(primary.asking)}>
      {primary.label()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={
          <BackTitle back={m.exm_papers_back()} onBack={onBack}>
            {paper.title}
          </BackTitle>
        }
        meta={[
          <PaperState key="state" status={paper.status} />,
          lessons.subjectName(paper.subjectId),
          paper.grade,
          m.exm_minutes_of({ count: paper.minutes }),
        ].filter(Boolean)}
        actions={
          <>
            {owner && <MoreMenu paper={paper} onAsk={ask} />}
            {paper.items.length > 0 && (
              <Button onClick={() => print(true)}>
                <PrinterIcon aria-hidden />
                {m.exm_print()}
              </Button>
            )}
            {main && <span className="contents max-sm:hidden">{main}</span>}
          </>
        }
      />
      <Block className="flex flex-col gap-3">
        <Views
          {...{ unit, paper, draft, final, view, setView, onClass }}
          editable={owner && !final}
          onAdd={ask}
          onGive={gives ? () => ask("class") : undefined}
        />
      </Block>
      {main && <ActionDock>{main}</ActionDock>}
      <Asked
        {...{ unit, paper, lessons, asking, draft }}
        screens={can.screens}
        locks={can.locks}
        onClose={() => ask(undefined)}
        onGiven={(sitting) => {
          draft.reload();
          onClass(sitting);
        }}
        onGone={onBack}
      />
    </Page>
  );
}

/** The questions, the classes that take it, and how they did. */
function Views({
  unit,
  paper,
  draft,
  final,
  editable,
  view,
  setView,
  onAdd,
  onGive,
  onClass,
}: {
  unit: string;
  paper: ExamPaper;
  draft: ReturnType<typeof usePaper>;
  final: boolean;
  editable: boolean;
  view: View;
  setView: (view: View) => void;
  onAdd: (asking: Adding) => void;
  onGive: (() => void) | undefined;
  onClass: Props["onClass"];
}) {
  return (
    <>
      {final && (
        <Segmented
          className="self-start"
          label={m.exm_views()}
          value={view}
          onChange={setView}
          options={[
            { value: "questions", label: m.exm_view_questions() },
            { value: "classes", label: m.exm_view_classes() },
            { value: "analysis", label: m.exm_view_analysis() },
          ]}
        />
      )}
      {view === "questions" && <PaperItems paper={paper} draft={draft} {...{ editable, onAdd }} />}
      {view === "classes" && <ClassList paper={paper} onOpen={onClass} onGive={onGive} />}
      {view === "analysis" && <AnalysisView unit={unit} paper={paper} />}
    </>
  );
}

/** The step in the title bar. Choosing questions waits in the list, answers wait behind each class. */
function primaryStep(step: ReturnType<typeof nextStep>, owner: boolean, gives: boolean) {
  if (step === "finalize" && owner) return { asking: "finalize", label: m.exm_finalize } as const;
  if (step === "class" && gives) return { asking: "class", label: m.exm_give } as const;
  return undefined;
}

function MoreMenu({ paper, onAsk }: { paper: ExamPaper; onAsk: (asking: Asking) => void }) {
  const open = paper.status === "draft";
  if (!open && paper.sittings.some(({ started }) => started > 0)) return null;
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button size="icon" className="@max-3xl:flex-none" aria-label={m.exm_more()}>
          <DotsThreeIcon aria-hidden weight="bold" />
        </Button>
      </MenuTrigger>
      <MenuContent align="end">
        {open ? (
          <>
            <MenuItem onSelect={() => onAsk("edit")}>{m.exm_paper_edit()}</MenuItem>
            <MenuItem tone="danger" onSelect={() => onAsk("discard")}>
              {m.exm_discard()}
            </MenuItem>
          </>
        ) : (
          <MenuItem onSelect={() => onAsk("reopen")}>{m.exm_reopen()}</MenuItem>
        )}
      </MenuContent>
    </Menu>
  );
}

function Asked({
  unit,
  paper,
  lessons,
  screens,
  locks,
  asking,
  draft,
  onClose,
  onGiven,
  onGone,
}: {
  unit: string;
  paper: ExamPaper;
  lessons: Lessons;
  screens: boolean;
  locks: boolean;
  asking: Asking | undefined;
  draft: ReturnType<typeof usePaper>;
  onClose: () => void;
  onGiven: (sitting: string) => void;
  onGone: () => void;
}) {
  const client = useQueryClient();
  const zone = useUnitZone(unit);
  const saved = (text: string) => (next: ExamPaper) => {
    draft.replace(next);
    onClose();
    toast.success(text);
  };
  const dismissed = () => {
    onClose();
    draft.reload();
  };
  const added = (questions: ExamQuestion[]) => {
    void client.invalidateQueries({ queryKey: keys.questions(unit) });
    draft.add(questions.map(({ id }) => id));
    onClose();
  };
  const sheet = { unit, lessons: lessons.mine, place: paper, fixed: true, onSaved: added, onClose };
  switch (asking) {
    case "pick":
      return <PickSheet unit={unit} paper={paper} onPick={added} onClose={onClose} />;
    case "write":
      return <QuestionSheet {...sheet} />;
    case "paste":
      return <PasteSheet {...sheet} />;
    case "class":
      return (
        <SittingForm
          {...{ unit, zone, screens, locks, paper }}
          lessons={lessons.mine}
          onSaved={({ id }) => onGiven(id)}
          onClose={onClose}
        />
      );
    case "edit":
      return (
        <PaperForm
          lessons={lessons.mine}
          paper={paper}
          send={(_, form) =>
            examApi.savePaper(unit, paper, { ...headOf(paper), ...form, items: draft.picks })
          }
          onSaved={saved(m.exm_paper_saved())}
          onClose={onClose}
        />
      );
    case "finalize":
      return (
        <AskDialog
          title={m.exm_finalize_ask()}
          about={m.exm_finalize_about()}
          action={m.exm_finalize()}
          send={() => examApi.finalize(unit, paper)}
          onDone={saved(m.exm_finalized())}
          onClose={dismissed}
        />
      );
    case "reopen":
      return (
        <AskDialog
          title={m.exm_reopen_ask()}
          about={m.exm_reopen_about()}
          action={m.exm_reopen()}
          send={() => examApi.reopen(unit, paper)}
          onDone={saved(m.exm_reopened())}
          onClose={dismissed}
        />
      );
    case "discard":
      return (
        <AskDialog
          title={m.exm_discard_ask({ title: paper.title })}
          about={m.exm_discard_about()}
          action={m.exm_discard()}
          send={() => examApi.discardPaper(unit, paper)}
          onDone={() => {
            void client.invalidateQueries({ queryKey: keys.papers(unit) });
            toast.success(m.exm_discarded());
            onGone();
          }}
          onClose={dismissed}
        />
      );
    default:
      return null;
  }
}
