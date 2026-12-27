import type { ClassReportLine, GradebookLine } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Progress } from "@cendekia/ui/components/progress";
import { Select } from "@cendekia/ui/components/select";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { BookOpenIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { gradingApi, keys } from "../hooks/grading-api";
import { bookState } from "../model/state";

const mine = "mine";

/** The subjects a person teaches, or those of one class, with how far each one is. */
export function BookList({
  unit,
  semester,
  teaches,
  classGroup,
  picker,
  onClass,
  onOpen,
  onPlan,
}: {
  unit: string;
  semester: string;
  teaches: boolean;
  classGroup: string | null;
  picker: ReactNode;
  onClass: (id: string | null) => void;
  onOpen: (teaching: string) => void;
  onPlan?: () => void;
}) {
  // Classes a homeroom teacher, principal or operator may read; a subject teacher gets none, and that is fine.
  const classes = useQuery({
    queryKey: keys.reports(unit, semester),
    queryFn: () => gradingApi.reports(unit, semester),
    retry: false,
  });
  const readable = classes.data ?? [];
  const chosen = classGroup ?? (teaches ? null : (readable[0]?.classGroupId ?? null));
  const waiting = !teaches && !chosen && classes.data === undefined;
  const none = !teaches && classes.data?.length === 0;
  return (
    <Card>
      <Toolbar
        inset
        className="border-b"
        filters={
          <>
            {picker}
            {readable.length > 0 && (
              <ClassSelect teaches={teaches} classes={readable} chosen={chosen} onClass={onClass} />
            )}
          </>
        }
      />
      {none ? (
        <EmptyState title={m.grd_no_classes()} />
      ) : waiting ? (
        <ListState query={classes} explain={errorMessage}>
          {() => null}
        </ListState>
      ) : (
        <Books unit={unit} semester={semester} chosen={chosen} onOpen={onOpen} onPlan={onPlan} />
      )}
    </Card>
  );
}

function ClassSelect({
  teaches,
  classes,
  chosen,
  onClass,
}: {
  teaches: boolean;
  classes: readonly ClassReportLine[];
  chosen: string | null;
  onClass: (id: string | null) => void;
}) {
  return (
    <Select
      aria-label={m.grd_class()}
      className="w-40"
      value={chosen ?? mine}
      onValueChange={(value) => onClass(value === mine ? null : value)}
      options={[
        ...(teaches ? [{ value: mine, label: m.grd_mine() }] : []),
        ...classes.map((c) => ({ value: c.classGroupId, label: c.classGroupName })),
      ]}
    />
  );
}

function Books({
  unit,
  semester,
  chosen,
  onOpen,
  onPlan,
}: {
  unit: string;
  semester: string;
  chosen: string | null;
  onOpen: (teaching: string) => void;
  onPlan?: () => void;
}) {
  const books = useQuery({
    queryKey: keys.books(unit, semester, chosen ?? undefined),
    queryFn: () => gradingApi.books(unit, semester, chosen ?? undefined),
  });
  return (
    <ListState
      query={books}
      explain={errorMessage}
      empty={
        books.data?.length === 0 ? (
          <EmptyState
            icon={<BookOpenIcon />}
            title={chosen ? m.grd_class_empty() : m.grd_mine_empty()}
            description={chosen ? m.grd_class_empty_hint() : m.grd_mine_empty_hint()}
            action={onPlan && <Button onClick={onPlan}>{m.grd_go_plan()}</Button>}
          />
        ) : undefined
      }
    >
      {(rows) => (
        <DataList
          columns={chosen ? classColumns : mineColumns}
          rows={rows.map((row) => ({
            key: row.teachingId,
            onClick: () => onOpen(row.teachingId),
            cells: cells(row, !!chosen),
          }))}
        />
      )}
    </ListState>
  );
}

const progress: DataColumn = { label: m.grd_progress(), width: "w-36", hide: "@xl" };
const status: DataColumn = { label: m.grd_status(), width: "w-32", strong: true };
const mineColumns: DataColumn[] = [{ label: m.grd_subject(), main: true }, progress, status];
const classColumns: DataColumn[] = [
  { label: m.grd_subject(), main: true },
  { label: m.grd_teacher(), width: "w-44", hide: "@2xl" },
  progress,
  status,
];

function cells(row: GradebookLine, inClass: boolean): ReactNode[] {
  const state = bookState(row);
  const all = [
    <span key="name" className="flex min-w-0 items-center gap-2">
      <span className="min-w-0">{row.subjectName}</span>
      {!inClass && <Tag>{row.classGroupName}</Tag>}
    </span>,
    <span key="done" className="flex w-full flex-col gap-1.5">
      {m.grd_of({ done: formatNumber(row.complete), all: formatNumber(row.pupils) })}
      <Progress
        aria-hidden
        size="sm"
        className="max-w-28"
        value={row.complete}
        max={row.pupils || 1}
        tone={row.pupils > 0 && row.complete === row.pupils ? "success" : "primary"}
      />
    </span>,
    <Badge key="state" tone={state.tone}>
      {state.label}
    </Badge>,
  ];
  if (inClass) all.splice(1, 0, <span key="staff">{row.staffName ?? m.tch_gone()}</span>);
  return all;
}
