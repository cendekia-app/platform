import type { ClassTimetable, Timetable } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { CalendarIcon, PencilSimpleIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryStates } from "nuqs";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { keys, useSchoolYear, useTimetable } from "../hooks/timetable-api";
import { elsewhere, slot, teachersOf, toneBySubject } from "../model/schedule";
import { ScheduleEditor } from "./schedule-editor";
import { WeekTable, type Tile } from "./week-table";
import { PickUnit, YearSelect, YearState } from "./year-frame";

const views = ["guru", "rombel"] as const;
const parameters = {
  tahun: parseAsString,
  lihat: parseAsStringLiteral(views),
  rombel: parseAsString,
  guru: parseAsString,
};

/** The week of a class or of a teacher (spec 0035 FR-002, FR-003). A teacher lands on their own week. */
export function SchedulePage({
  unit,
  canSave,
  hoursLink,
}: {
  unit: string | null;
  canSave: boolean;
  /** Where to set the lesson hours, for who may. */
  hoursLink?: ReactNode;
}) {
  return unit ? (
    <Schedule unit={unit} canSave={canSave} hoursLink={hoursLink} />
  ) : (
    <PickUnit title={m.nav_schedule()} />
  );
}

function Schedule({
  unit,
  canSave,
  hoursLink,
}: {
  unit: string;
  canSave: boolean;
  hoursLink: ReactNode;
}) {
  const client = useQueryClient();
  const [asked, ask] = useQueryStates(parameters);
  const [editing, edit] = useState(false);
  const years = useSchoolYear(unit, asked.tahun);
  const { items, year } = years;
  const query = useTimetable(unit, year?.id);
  const timetable = query.data;
  const teachers = timetable ? teachersOf(timetable) : [];
  const me = teachers.find(({ id }) => id === timetable?.staffId);
  const view = asked.lihat ?? (me && !canSave ? "guru" : "rombel");
  const row =
    timetable?.classes.find(({ classGroupId }) => classGroupId === asked.rombel) ??
    timetable?.classes[0];
  const teacher = teachers.find(({ id }) => id === asked.guru) ?? me ?? teachers[0];
  const refresh = () => client.invalidateQueries({ queryKey: keys.timetable(unit, year?.id) });
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_schedule()}
        actions={
          year && (
            <>
              <YearSelect
                items={items}
                value={year.id}
                disabled={editing}
                onChange={(tahun) => void ask({ tahun, rombel: null })}
              />
              {canSave &&
                view === "rombel" &&
                !editing &&
                !!row &&
                !!timetable?.hours.days.length && (
                  <Button variant="primary" onClick={() => edit(true)}>
                    <PencilSimpleIcon />
                    {m.tt_edit_schedule()}
                  </Button>
                )}
            </>
          )
        }
      />
      <YearState years={years}>
        {({ id }) => (
          <Block>
            <ListState
              query={query}
              explain={errorMessage}
              empty={timetable && nothing(timetable, canSave, hoursLink)}
            >
              {(shown) =>
                editing && row ? (
                  <ScheduleEditor
                    unit={unit}
                    year={id}
                    timetable={shown}
                    row={row}
                    onSaved={(saved) => {
                      toast.success(m.tt_saved({ name: saved.classGroupName }));
                      void refresh().then(() => edit(false));
                    }}
                    onCancel={() => {
                      edit(false);
                      void refresh();
                    }}
                  />
                ) : (
                  <Card>
                    <Toolbar
                      inset
                      className="border-b"
                      filters={
                        <>
                          <Segmented
                            label={m.tt_view()}
                            value={view}
                            onChange={(lihat) => void ask({ lihat })}
                            options={[
                              { value: "rombel", label: m.tch_class() },
                              { value: "guru", label: m.tt_teacher() },
                            ]}
                          />
                          {view === "rombel" ? (
                            <Select
                              aria-label={m.tch_class()}
                              className="w-36"
                              value={row?.classGroupId ?? ""}
                              onValueChange={(rombel) => void ask({ rombel })}
                              options={shown.classes.map((c) => ({
                                value: c.classGroupId,
                                label: c.classGroupName,
                              }))}
                            />
                          ) : (
                            teacher && (
                              <Select
                                aria-label={m.tt_teacher()}
                                className="w-56"
                                value={teacher.id}
                                onValueChange={(guru) => void ask({ guru })}
                                options={teachers.map((t) => ({
                                  value: t.id,
                                  label: t.name ?? m.tch_gone(),
                                  hint: m.tt_hours_a_week({ count: formatNumber(t.hours) }),
                                }))}
                              />
                            )
                          )}
                        </>
                      }
                    />
                    {view === "guru" ? (
                      <TeacherWeek timetable={shown} staffId={teacher?.id} />
                    ) : (
                      row && <ClassWeek timetable={shown} row={row} />
                    )}
                  </Card>
                )
              }
            </ListState>
          </Block>
        )}
      </YearState>
    </Page>
  );
}

function nothing(timetable: Timetable, canSave: boolean, hoursLink: ReactNode) {
  if (!timetable.classes.length)
    return (
      <Card>
        <EmptyState title={m.tch_no_classes()} description={m.tt_no_classes_hint()} />
      </Card>
    );
  if (timetable.hours.days.length) return undefined;
  return (
    <Card>
      <EmptyState
        icon={<CalendarIcon />}
        title={m.tt_no_schedule()}
        description={canSave ? m.tt_hours_first() : m.tt_wait_schedule()}
        action={canSave && hoursLink}
      />
    </Card>
  );
}

function ClassWeek({ timetable, row }: { timetable: Timetable; row: ClassTimetable }) {
  const subjects = new Map(timetable.teaching.map((t) => [t.id, t]));
  const tones = toneBySubject(timetable);
  if (!row.lessons.length)
    return (
      <EmptyState
        icon={<CalendarIcon />}
        title={m.tt_class_empty({ name: row.classGroupName })}
        description={m.tt_class_empty_hint()}
      />
    );
  const tiles = new Map<string, Tile>();
  for (const { weekday, hour, teachingId } of row.lessons) {
    const subject = subjects.get(teachingId);
    if (subject)
      tiles.set(slot(weekday, hour), {
        title: subject.subjectName,
        sub: subject.staffName ?? m.tch_gone(),
        tone: tones.get(subject.subjectId) ?? "blue",
      });
  }
  return <WeekTable timetable={timetable} tiles={tiles} />;
}

function TeacherWeek({
  timetable,
  staffId,
}: {
  timetable: Timetable;
  staffId: string | undefined;
}) {
  const tones = toneBySubject(timetable);
  const lessons = staffId ? elsewhere(timetable, staffId) : new Map<string, never>();
  if (!lessons.size)
    return (
      <EmptyState
        icon={<CalendarIcon />}
        title={m.tt_no_schedule()}
        description={m.tt_class_empty_hint()}
      />
    );
  const tiles = new Map<string, Tile>();
  for (const [key, found] of lessons) {
    const first = found[0];
    if (first)
      tiles.set(key, {
        title: first.row.classGroupName,
        sub: first.subject.subjectName,
        tone: tones.get(first.subject.subjectId) ?? "blue",
      });
  }
  return <WeekTable timetable={timetable} tiles={tiles} />;
}
