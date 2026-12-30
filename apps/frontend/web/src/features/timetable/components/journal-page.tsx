import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CaretLeftIcon, NotebookIcon } from "@phosphor-icons/react";
import { parseAsString, useQueryStates } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { WeekSwitch } from "~/components/page/week-switch";
import { PickUnit } from "~/components/states/pick-unit";
import { YearState } from "~/components/states/year-state";
import { useJournalWeek } from "~/hooks/use-journal-week";
import { mondayOf, validDay } from "~/lib/week";

import { byDay, canWriteOn, missing, perTeacher, type TeacherWeek } from "../model/journal";
import { JournalSheet, lessonHours, outcomeName, subjectOf } from "./journal-sheet";

const parameters = { minggu: parseAsString, guru: parseAsString };
const date = (iso: string) => new Date(`${iso}T00:00:00Z`);
const columns: DataColumn[] = [
  { label: m.tt_teacher(), main: true },
  { label: m.jrn_written(), width: "w-28", align: "right" },
  { label: m.jrn_missing(), width: "w-32", align: "right", strong: true },
];

/** What was taught, lesson by lesson (spec 0035 FR-005 to FR-007). A principal starts from who still has to write. */
export function JournalPage({
  unit,
  canWrite,
  today,
}: {
  unit: string | null;
  canWrite: boolean;
  today: string;
}) {
  return unit ? (
    <Journal unit={unit} canWrite={canWrite} today={today} />
  ) : (
    <PickUnit title={m.nav_teaching_journal()} />
  );
}

function Journal({ unit, canWrite, today }: { unit: string; canWrite: boolean; today: string }) {
  const [asked, ask] = useQueryStates(parameters);
  const [writing, write] = useState<JournalLesson>();
  const current = mondayOf(today);
  const from = validDay(asked.minggu) ? mondayOf(asked.minggu) : current;
  const { years, query } = useJournalWeek(unit, from);
  const go = (monday: string) => void ask({ minggu: monday === current ? null : monday });
  const refresh = () => void query.refetch();
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_teaching_journal()}
        actions={<WeekSwitch monday={from} last={current} onGo={go} />}
      />
      <YearState years={years}>
        {() => (
          <Block>
            <ListState
              query={query}
              explain={errorMessage}
              empty={
                query.data?.items.length === 0 ? (
                  <Card>
                    <EmptyState
                      icon={<NotebookIcon />}
                      title={m.jrn_none()}
                      description={m.jrn_none_hint()}
                    />
                  </Card>
                ) : undefined
              }
            >
              {(week) => {
                const people = week.scope === "all" ? perTeacher(week) : [];
                const person = people.find(({ staffId }) => staffId === asked.guru);
                if (week.scope === "all" && !person)
                  return (
                    <Teachers
                      rows={people}
                      own={week.staffId}
                      onOpen={(guru) => void ask({ guru }, { history: "push" })}
                    />
                  );
                return (
                  <div className="flex flex-col gap-4">
                    {person && (
                      <div className="flex items-center gap-2">
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label={m.jrn_all_teachers()}
                          onClick={() => void ask({ guru: null })}
                        >
                          <CaretLeftIcon />
                        </Button>
                        <h2 className="text-md font-semibold">{person.name ?? m.tch_gone()}</h2>
                      </div>
                    )}
                    <Days
                      week={week}
                      items={
                        person
                          ? week.items.filter(({ staffId }) => staffId === person.staffId)
                          : week.items
                      }
                      {...(canWrite ? { onWrite: write } : {})}
                    />
                  </div>
                );
              }}
            </ListState>
          </Block>
        )}
      </YearState>
      {writing && (
        <JournalSheet
          unit={unit}
          lesson={writing}
          onSaved={() => {
            write(undefined);
            toast.success(m.jrn_saved({ name: writing.classGroupName }));
            refresh();
          }}
          onClose={() => {
            write(undefined);
            refresh();
          }}
        />
      )}
    </Page>
  );
}

function Teachers({
  rows,
  own,
  onOpen,
}: {
  rows: readonly TeacherWeek[];
  own: string | undefined;
  onOpen: (staffId: string) => void;
}) {
  const left = rows.reduce((sum, row) => sum + row.missing, 0);
  return (
    <Card>
      <CardHeader
        icon={false}
        title={left ? m.jrn_left({ count: formatNumber(left) }) : m.jrn_all_done()}
      />
      <DataList
        columns={columns}
        rows={rows.map((row) => ({
          key: row.staffId,
          onClick: () => onOpen(row.staffId),
          cells: [
            row.staffId === own
              ? m.jrn_you({ name: row.name ?? m.tch_gone() })
              : (row.name ?? m.tch_gone()),
            m.jrn_of({ count: formatNumber(row.written), total: formatNumber(row.due) }),
            row.missing ? (
              <span key="missing" className="text-warning-ink">
                {m.jrn_lessons({ count: formatNumber(row.missing) })}
              </span>
            ) : (
              "–"
            ),
          ],
        }))}
      />
    </Card>
  );
}

function Days({
  week,
  items,
  onWrite,
}: {
  week: JournalWeek;
  items: readonly JournalLesson[];
  onWrite?: (lesson: JournalLesson) => void;
}) {
  const days = byDay(items, week);
  if (!days.length)
    return (
      <Card>
        <EmptyState icon={<NotebookIcon />} title={m.jrn_closed()} />
      </Card>
    );
  return days.map(({ on, lessons }) => (
    <Card key={on}>
      <CardHeader
        icon={false}
        title={formatDate(date(on), { weekday: true })}
        description={on === week.today ? m.jrn_today() : undefined}
      />
      <ul className="flex flex-col divide-y px-5 pb-2 text-sm">
        {lessons.map((lesson) => {
          const { entry } = lesson;
          const open = onWrite && canWriteOn(lesson, week);
          const name = `${lesson.classGroupName}, ${subjectOf(lesson)}, ${lessonHours(lesson)}`;
          return (
            <li
              key={`${lesson.teachingId}-${lesson.groupId}-${lesson.firstHour}`}
              className="flex flex-wrap items-start gap-x-4 gap-y-2 py-3"
            >
              <div className="w-40 shrink-0">
                <p className="font-medium">
                  {lesson.classGroupName} · {subjectOf(lesson)}
                </p>
                <p className="text-muted-foreground tabular">{lessonHours(lesson)}</p>
                {lesson.task && (
                  <p className="wrap-anywhere whitespace-pre-line text-muted-foreground">
                    {m.cv_assignment({ task: lesson.task })}
                  </p>
                )}
              </div>
              <div className="min-w-40 flex-1">
                {entry ? (
                  <>
                    <p className="whitespace-pre-line">{entry.topic}</p>
                    {entry.outcome !== "taught" && (
                      <p className="text-muted-foreground">{outcomeName(entry.outcome)}</p>
                    )}
                    {entry.note && (
                      <p className="whitespace-pre-line text-muted-foreground">{entry.note}</p>
                    )}
                  </>
                ) : (
                  <p
                    className={missing(lesson, week) ? "text-warning-ink" : "text-muted-foreground"}
                  >
                    {missing(lesson, week) ? m.jrn_not_written() : m.jrn_later()}
                  </p>
                )}
              </div>
              {open && (
                <Button
                  size="sm"
                  variant={entry ? "ghost" : "secondary"}
                  aria-label={entry ? m.jrn_change_of({ name }) : m.jrn_write_of({ name })}
                  onClick={() => onWrite(lesson)}
                >
                  {entry ? m.tt_edit() : m.jrn_write()}
                </Button>
              )}
            </li>
          );
        })}
      </ul>
    </Card>
  ));
}
