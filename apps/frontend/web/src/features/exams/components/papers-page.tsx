import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ExamIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryStates } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { QuestionFiles } from "~/components/questions/files";
import { PickUnit } from "~/components/states/pick-unit";
import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";
import { useLessons, type Lessons } from "~/hooks/use-lessons";

import { examApi, keys } from "../hooks/exam-api";
import type { ExamAccess } from "../model/paper";
import { AnswersPage } from "./answers-page";
import { PaperForm } from "./paper-form";
import { PaperPage } from "./paper-page";
import { PaperState } from "./paper-state";

/** `ujian` is the open exam and `kelas` the class whose answers are open. */
const parameters = { ujian: parseAsString, kelas: parseAsString };

type Props = { unit: string | null; can: ExamAccess };

/** Exams on paper (spec 0040). Answers that are not saved keep the page where it is until the person decides. */
export function PapersPage({ unit: scope, can }: Props) {
  const [asked, ask] = useQueryStates(parameters, { history: "push" });
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const page = useHeld(
    { ...asked, unit: scope, unitParameter },
    (a, b) => a.unit === b.unit && a.kelas === b.kelas,
  );
  const { unit, ujian, kelas } = page.shown;
  const lessons = useLessons(unit ?? "");
  if (!unit) return <PickUnit title={m.exm_papers()} />;
  const shared = { unit, lessons, can };
  return (
    <QuestionFiles key={unit} scope={unit} load={(file) => examApi.file(unit, file)}>
      <LeaveGuard
        active={!!page.held}
        moved={page.moved}
        onStay={() => {
          void ask({ ujian, kelas });
          if (unit !== scope) void setUnitParameter(page.shown.unitParameter);
        }}
        onLeave={page.leave}
        title={m.exm_leave()}
        hint={m.grd_leave_hint()}
      />
      {kelas ? (
        <AnswersPage
          key={kelas}
          {...shared}
          id={kelas}
          onDirty={page.hold}
          onBack={() => void ask({ kelas: null })}
        />
      ) : ujian ? (
        <PaperPage
          key={ujian}
          {...shared}
          id={ujian}
          onClass={(id) => void ask({ kelas: id })}
          onBack={() => void ask({ ujian: null })}
        />
      ) : (
        <Papers key={unit} {...shared} onOpen={(id) => void ask({ ujian: id })} />
      )}
    </QuestionFiles>
  );
}

function Papers({
  unit,
  lessons,
  can,
  onOpen,
}: {
  unit: string;
  lessons: Lessons;
  can: ExamAccess;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const [cursors, turn] = useState<readonly string[]>([]);
  const [adding, add] = useState(false);
  const cursor = cursors.at(-1);
  const query = useQuery({
    queryKey: [...keys.papers(unit), cursor],
    queryFn: () => examApi.papers(unit, cursor),
  });
  const next = query.data?.nextCursor;
  const button = can.paper && lessons.mine.length > 0 && (
    <Button variant="primary" onClick={() => add(true)}>
      <PlusIcon aria-hidden />
      {m.exm_paper_add()}
    </Button>
  );
  const empty = query.data?.items.length === 0;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.exm_papers()} actions={!empty && button} />
      <Block>
        <Card>
          <ListState
            query={query}
            explain={errorMessage}
            empty={
              empty ? (
                <EmptyState
                  icon={<ExamIcon />}
                  title={m.exm_papers_empty()}
                  description={button ? m.exm_papers_empty_hint() : m.exm_papers_empty_read()}
                  action={button}
                />
              ) : undefined
            }
          >
            {({ items }) => (
              <DataList
                columns={[
                  { label: m.exm_paper(), main: true },
                  { label: m.exm_subject(), width: "w-40", hide: "@xl" },
                  { label: m.exm_grade(), width: "w-20", hide: "@xl" },
                  { label: m.exm_classes(), width: "w-28", hide: "@2xl" },
                  { label: m.exm_author(), width: "w-40", hide: "@3xl" },
                  { label: m.exm_made(), width: "w-32", hide: "@3xl" },
                  { label: m.exm_status(), width: "w-32" },
                ]}
                rows={items.map((line) => ({
                  key: line.id,
                  onClick: () => onOpen(line.id),
                  cells: [
                    line.title,
                    lessons.subjectName(line.subjectId),
                    line.grade,
                    line.sittings.length
                      ? m.exm_class_count({ count: formatNumber(line.sittings.length) })
                      : "–",
                    line.mine ? m.exm_you() : (line.authorName ?? ""),
                    formatDate(new Date(line.createdAt)),
                    <PaperState key="state" status={line.status} />,
                  ],
                }))}
              />
            )}
          </ListState>
          <Pager
            previous={cursors.length ? () => turn(cursors.slice(0, -1)) : undefined}
            next={next ? () => turn([...cursors, next]) : undefined}
          />
        </Card>
      </Block>
      {adding && (
        <PaperForm
          lessons={lessons.mine}
          send={(key, form) => examApi.addPaper(unit, key, form)}
          onSaved={(paper) => {
            client.setQueryData(keys.paper(unit, paper.id), paper);
            void client.invalidateQueries({ queryKey: keys.papers(unit) });
            onOpen(paper.id);
          }}
          onClose={() => add(false)}
        />
      )}
    </Page>
  );
}
