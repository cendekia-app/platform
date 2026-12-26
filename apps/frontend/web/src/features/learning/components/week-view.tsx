import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { NotebookIcon } from "@phosphor-icons/react";

import { byDay, type Meeting, type TeacherPlans } from "../model/week";
import { PlanState } from "./plan-state";

const hoursOf = ({ hours }: Meeting) => {
  if (!hours) return m.lrn_off_timetable();
  const [from, to] = hours;
  return from === to
    ? m.tt_hour({ number: formatNumber(from) })
    : m.jrn_hours({ from: formatNumber(from), to: formatNumber(to) });
};

/** The lessons of a week, day by day, each with its plan. */
export function WeekView({
  meetings,
  today,
  onOpen,
  onPlan,
}: {
  meetings: readonly Meeting[];
  today: string;
  onOpen: (planId: string) => void;
  onPlan?: (meeting: Meeting) => void;
}) {
  if (!meetings.length)
    return (
      <Card>
        <EmptyState
          icon={<NotebookIcon />}
          title={m.lrn_week_empty()}
          description={m.lrn_week_empty_hint()}
        />
      </Card>
    );
  return byDay(meetings).map(({ day, items }) => (
    <Card key={day}>
      <CardHeader
        icon={false}
        title={formatDate(new Date(day), { weekday: true })}
        description={day === today ? m.jrn_today() : undefined}
      />
      <ul className="flex flex-col divide-y px-5 pb-2 text-sm">
        {items.map((meeting) => (
          <li
            key={`${meeting.teachingId}-${meeting.hours?.[0]}`}
            className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3"
          >
            <div className="w-44 shrink-0">
              <p className="font-medium">
                {m.lrn_lesson({ subject: meeting.subjectName, name: meeting.className })}
              </p>
              <p className="text-muted-foreground tabular">{hoursOf(meeting)}</p>
            </div>
            <Planned meeting={meeting} onOpen={onOpen} onPlan={onPlan} />
          </li>
        ))}
      </ul>
    </Card>
  ));
}

function Planned({
  meeting,
  onOpen,
  onPlan,
}: {
  meeting: Meeting;
  onOpen: (planId: string) => void;
  onPlan: ((meeting: Meeting) => void) | undefined;
}) {
  const { plan, subjectName, className } = meeting;
  const name = m.lrn_lesson({ subject: subjectName, name: className });
  return (
    <>
      <div className="flex min-w-40 flex-1 flex-wrap items-center gap-2">
        {plan ? (
          <>
            <button
              type="button"
              className="text-left font-medium text-primary-ink underline-offset-4 outline-none hover:underline focus-visible:shadow-focus"
              onClick={() => onOpen(plan.planId)}
            >
              {plan.planTitle}
            </button>
            {!plan.complete && <PlanState complete={false} />}
          </>
        ) : (
          <span className="text-muted-foreground">{m.lrn_no_plan()}</span>
        )}
      </div>
      {onPlan && (
        <Button
          size="sm"
          variant={plan ? "ghost" : "secondary"}
          aria-label={plan ? m.lrn_change_of({ name }) : m.lrn_plan_of({ name })}
          onClick={() => onPlan(meeting)}
        >
          {plan ? m.lrn_change() : m.lrn_plan_it()}
        </Button>
      )}
    </>
  );
}

const columns: DataColumn[] = [
  { label: m.tt_teacher(), main: true },
  { label: m.lrn_planned(), width: "w-28", align: "right" },
  { label: m.lrn_unplanned(), width: "w-32", align: "right", strong: true },
];

/** For a principal: how far each teacher is this week. */
export function TeacherList({
  rows,
  onOpen,
}: {
  rows: readonly TeacherPlans[];
  onOpen: (staffId: string) => void;
}) {
  return (
    <Card>
      {rows.length ? (
        <DataList
          columns={columns}
          rows={rows.map(({ staffId, name, lessons, planned }) => ({
            key: staffId,
            onClick: () => onOpen(staffId),
            cells: [
              name ?? m.tch_gone(),
              m.jrn_of({ count: formatNumber(planned), total: formatNumber(lessons) }),
              lessons > planned ? m.jrn_lessons({ count: formatNumber(lessons - planned) }) : "–",
            ],
          }))}
        />
      ) : (
        <EmptyState icon={<NotebookIcon />} title={m.lrn_week_empty()} />
      )}
    </Card>
  );
}
