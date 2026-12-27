import type { JournalLesson, JournalWeek } from "@cendekia/api-client/academic";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { CaretLeftIcon, CaretRightIcon, NotebookIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryStates } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";

import { keys, timetableApi, useSchoolYear } from "../hooks/timetable-api";
import {
  addDays,
  byDay,
  canWriteOn,
  joinWeek,
  missing,
  mondayOf,
  perTeacher,
  validDay,
  weekName,
  weekParts,
  type TeacherWeek,
} from "../model/journal";
import { JournalSheet, outcomeName } from "./journal-sheet";
import { YearState } from "./year-frame";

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
  const client = useQueryClient();
  const [asked, ask] = useQueryStates(parameters);
  const [writing, write] = useState<JournalLesson>();
  const current = mondayOf(today);
  const from = validDay(asked.minggu) ? mondayOf(asked.minggu) : current;
  const to = addDays(from, 6);
  const years = useSchoolYear(unit, null);
  // The week decides the year, so last year's journals open too and a week across two years shows both.
  const query = useQuery({
    queryKey: keys.journal(unit, from),
    queryFn: async () => {
      const parts = weekParts(years.items, from, to);
      return joinWeek(
        await Promise.all(parts.map((p) => timetableApi.journal(unit, p.year, p.from, p.to))),
        today,
      );
    },
    enabled: !!years.year,
  });
  const go = (monday: string) => void ask({ minggu: monday === current ? null : monday });
  const refresh = () => void client.invalidateQueries({ queryKey: keys.journal(unit, from) });
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_teaching_journal()}
        actions={<WeekPicker from={from} to={to} current={current} onChange={go} />}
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

function WeekPicker({
  from,
  to,
  current,
  onChange: go,
}: {
  from: string;
  to: string;
  current: string;
  onChange: (monday: string) => void;
}) {
  return (
    <div className="flex items-center gap-1.5">
      <Button size="icon" aria-label={m.jrn_previous()} onClick={() => go(addDays(from, -7))}>
        <CaretLeftIcon />
      </Button>
      <output className="min-w-36 flex-1 text-center text-sm font-medium tabular">
        {weekName(from, to)}
      </output>
      <Button
        size="icon"
        aria-label={m.jrn_next()}
        disabled={from >= current}
        onClick={() => go(addDays(from, 7))}
      >
        <CaretRightIcon />
      </Button>
    </div>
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

const hours = ({ firstHour, lastHour }: JournalLesson) =>
  firstHour === lastHour
    ? m.tt_hour({ number: formatNumber(firstHour) })
    : m.jrn_hours({ from: formatNumber(firstHour), to: formatNumber(lastHour) });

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
          const name = `${lesson.classGroupName}, ${lesson.subjectName}, ${hours(lesson)}`;
          return (
            <li
              key={`${lesson.teachingId}-${lesson.firstHour}`}
              className="flex flex-wrap items-start gap-x-4 gap-y-2 py-3"
            >
              <div className="w-40 shrink-0">
                <p className="font-medium">
                  {lesson.classGroupName} · {lesson.subjectName}
                </p>
                <p className="text-muted-foreground tabular">{hours(lesson)}</p>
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
