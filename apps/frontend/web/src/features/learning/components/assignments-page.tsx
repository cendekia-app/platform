import type { AssignmentLine } from "@cendekia/api-client/learning";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { ClipboardTextIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryStates } from "nuqs";
import { type ReactNode, useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { LeaveGuard } from "~/components/flow/leave-guard";
import { SemesterSelect } from "~/components/forms/semester-select";
import { PickUnit } from "~/components/states/pick-unit";
import { useUnitParameter } from "~/hooks";
import { useHeld } from "~/hooks/use-held";
import { useLessons } from "~/hooks/use-lessons";
import { useSemester } from "~/hooks/use-semester";

import { keys, learningApi } from "../hooks/learning-api";
import { AssignmentState } from "./assignment-state";
import { GiveSheet } from "./give-sheet";
import { WorkPage } from "./work-page";

/** `tugas` is the open assignment. */
const parameters = { tugas: parseAsString, semester: parseAsString };

type Props = {
  unit: string | null;
  canWrite: boolean;
  /** Whether the school lets pupils hand in on screen. */
  screens: boolean;
  rubrics: boolean;
};

/** Assignments (spec 0041). Work that is not saved keeps the page where it is until the person decides. */
export function AssignmentsPage({ unit: scope, canWrite, screens, rubrics }: Props) {
  const [asked, ask] = useQueryStates(parameters, { history: "push" });
  const [unitParameter, setUnitParameter] = useUnitParameter();
  const page = useHeld(
    { ...asked, unit: scope, unitParameter },
    (a, b) => a.unit === b.unit && a.tugas === b.tugas,
  );
  const { unit, tugas, semester } = page.shown;
  if (!unit) return <PickUnit title={m.nav_assignments()} />;
  return (
    <>
      <LeaveGuard
        active={!!page.held}
        moved={page.moved}
        onStay={() => {
          void ask({ tugas, semester });
          if (unit !== scope) void setUnitParameter(page.shown.unitParameter);
        }}
        onLeave={page.leave}
        title={m.lrn_leave()}
        hint={m.grd_leave_hint()}
      />
      {tugas ? (
        <WorkPage
          key={tugas}
          unit={unit}
          id={tugas}
          canWrite={canWrite}
          screens={screens}
          rubrics={rubrics}
          onDirty={page.hold}
          onBack={() => void ask({ tugas: null })}
        />
      ) : (
        <Assignments
          key={`${unit} ${semester}`}
          {...{ unit, canWrite, screens, semester }}
          onSemester={(id) => void ask({ semester: id })}
          onOpen={(id) => void ask({ tugas: id })}
        />
      )}
    </>
  );
}

function Assignments({
  unit,
  canWrite,
  screens,
  semester: asked,
  onSemester,
  onOpen,
}: {
  unit: string;
  canWrite: boolean;
  screens: boolean;
  semester: string | null;
  onSemester: (id: string) => void;
  onOpen: (id: string) => void;
}) {
  const client = useQueryClient();
  const lessons = useLessons(unit);
  const { query: terms, items: semesters, semester } = useSemester(unit, asked);
  const [cursors, turn] = useState<readonly string[]>([]);
  const [giving, give] = useState(false);
  const cursor = cursors.at(-1);
  const semesterId = semester?.id ?? "";
  const query = useQuery({
    queryKey: [...keys.assignments(unit), semesterId, cursor],
    queryFn: () => learningApi.assignments(unit, semesterId, cursor),
    enabled: semesterId !== "",
  });
  const writes = canWrite && lessons.mine.length > 0;
  const button = writes && (
    <Button variant="primary" onClick={() => give(true)}>
      <PlusIcon aria-hidden />
      {m.lrn_give()}
    </Button>
  );
  const empty = query.data?.items.length === 0;
  const noTerm = terms.isSuccess && !semester;
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_assignments()} actions={!empty && !noTerm && button} />
      {semester && semesters.length > 1 && (
        <SemesterSelect items={semesters} value={semester.id} onChange={onSemester} />
      )}
      <Block>
        <Card>
          {noTerm ? (
            <EmptyState title={m.lrn_no_semester()} />
          ) : (
            <ListState
              query={query}
              explain={errorMessage}
              empty={empty ? <NoWork writes={writes} action={button} /> : undefined}
            >
              {({ items }) => (
                <Lines items={items} subjectName={lessons.subjectName} onOpen={onOpen} />
              )}
            </ListState>
          )}
          <Pages cursors={cursors} next={query.data?.nextCursor} onTurn={turn} />
        </Card>
      </Block>
      {giving && (
        <GiveSheet
          unit={unit}
          lessons={lessons.mine}
          semesters={semesters}
          screens={screens}
          onGiven={([first, ...others]) => {
            void client.invalidateQueries({ queryKey: keys.assignments(unit) });
            give(false);
            toast.success(m.lrn_given({ count: formatNumber(others.length + 1) }));
            if (first && first.semesterId !== semesterId) onSemester(first.semesterId);
          }}
          onClose={() => give(false)}
        />
      )}
    </Page>
  );
}

function Pages({
  cursors,
  next,
  onTurn,
}: {
  cursors: readonly string[];
  next: string | undefined;
  onTurn: (cursors: readonly string[]) => void;
}) {
  return (
    <Pager
      previous={cursors.length ? () => onTurn(cursors.slice(0, -1)) : undefined}
      next={next ? () => onTurn([...cursors, next]) : undefined}
    />
  );
}

function NoWork({ writes, action }: { writes: boolean; action: ReactNode }) {
  return (
    <EmptyState
      icon={<ClipboardTextIcon />}
      title={m.lrn_works_empty()}
      description={writes ? m.lrn_works_empty_hint() : m.lrn_works_empty_read()}
      action={action}
    />
  );
}

function Lines({
  items,
  subjectName,
  onOpen,
}: {
  items: readonly AssignmentLine[];
  subjectName: (id: string) => string;
  onOpen: (id: string) => void;
}) {
  return (
    <DataList
      columns={[
        { label: m.lrn_work(), main: true },
        { label: m.exm_class(), width: "w-20" },
        { label: m.exm_subject(), width: "w-36", hide: "@2xl" },
        { label: m.tt_teacher(), width: "w-40", hide: "@3xl" },
        { label: m.lrn_due_on(), width: "w-32", hide: "@xl" },
        { label: m.lrn_state_in(), width: "w-32", hide: "@2xl" },
        { label: m.exm_status(), width: "w-36" },
      ]}
      rows={items.map((line) => ({
        key: line.id,
        onClick: () => onOpen(line.id),
        cells: [
          // The class column is gone on a phone, where the same work for two classes would look alike.
          <span key="title" className="flex min-w-0 flex-col items-start gap-1">
            {line.title}
            <Tag className="@sm:hidden">{line.classGroupName}</Tag>
          </span>,
          line.classGroupName,
          subjectName(line.subjectId),
          line.mine ? m.exm_you() : (line.staffName ?? m.tch_gone()),
          formatDate(new Date(line.dueOn)),
          m.exm_pupils({ count: formatNumber(line.handedIn) }),
          <AssignmentState key="state" line={line} />,
        ],
      }))}
    />
  );
}
