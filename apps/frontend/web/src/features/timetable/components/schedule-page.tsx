import type { Timetable } from "@cendekia/api-client/academic";
import { formatNumber, formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Menu, MenuContent, MenuItem, MenuTrigger } from "@cendekia/ui/components/menu";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { CalendarIcon, PencilSimpleIcon, PrinterIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryStates } from "nuqs";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { YearState } from "~/components/states/year-state";
import { useSchoolYear } from "~/hooks/use-school-year";
import { validDay } from "~/lib/week";

import { usePupilGroups, useTimetable } from "../hooks/timetable-api";
import { classSheet, teacherSheet, teachersOf, type WeekSheet } from "../model/schedule";
import { CoverPanel } from "./cover-panel";
import { ScheduleEditor } from "./schedule-editor";
import { SchedulePrint } from "./schedule-print";
import { WeekTable } from "./week-table";
import { YearSelect } from "./year-frame";

const views = ["guru", "rombel"] as const;
const parameters = {
  tab: parseAsStringLiteral(["kelas", "pengganti"] as const),
  tanggal: parseAsString,
  tahun: parseAsString,
  lihat: parseAsStringLiteral(views),
  rombel: parseAsString,
  guru: parseAsString,
};

/** The week of a class or of a teacher (spec 0035 FR-002, FR-003). A teacher lands on their own week. */
export function SchedulePage({
  unit,
  canSave,
  school,
  hoursLink,
  groupsLink,
}: {
  unit: string | null;
  canSave: boolean;
  /** The school's name, for the printed sheet. */
  school: string;
  /** Where to set the lesson hours, for who may. */
  hoursLink?: ReactNode;
  /** To the pupil groups of a class, for who may read them. */
  groupsLink?: (classGroupId: string) => ReactNode;
}) {
  return unit ? (
    <Schedule
      unit={unit}
      canSave={canSave}
      school={school}
      hoursLink={hoursLink}
      {...(groupsLink ? { groupsLink } : {})}
    />
  ) : (
    <PickUnit title={m.nav_schedule()} />
  );
}

/** The tabs of the page: the class week, or the day's substitutes. */
function Views({ cover, onTab }: { cover: boolean; onTab: (tab: "kelas" | "pengganti") => void }) {
  return (
    <Toolbar<"kelas" | "pengganti">
      status={{
        label: m.nav_schedule(),
        value: cover ? "pengganti" : "kelas",
        onChange: onTab,
        options: [
          { value: "kelas", label: m.cv_class() },
          { value: "pengganti", label: m.cv_title() },
        ],
      }}
    />
  );
}

function Schedule({
  unit,
  canSave,
  school,
  hoursLink,
  groupsLink,
}: {
  unit: string;
  canSave: boolean;
  /** The school's name, for the printed sheet. */
  school: string;
  hoursLink: ReactNode;
  groupsLink?: (classGroupId: string) => ReactNode;
}) {
  const client = useQueryClient();
  const [asked, ask] = useQueryStates(parameters);
  const cover = canSave && asked.tab === "pengganti";
  const [today] = useState(() => formatIsoDate(new Date()));
  const day = validDay(asked.tanggal) ? asked.tanggal : today;
  const [editing, edit] = useState(false);
  const [printing, print] = useState<readonly WeekSheet[]>();
  const years = useSchoolYear(unit, asked.tahun);
  const { items, year } = years;
  const query = useTimetable(unit, year?.id);
  const timetable = query.data;
  const { teachers, teacher, view, row, sheet } = shownOf(timetable, asked, canSave);
  const refresh = () => client.invalidateQueries({ queryKey: ["academic", unit] });
  const managing = canSave && !editing;
  const actions = () =>
    year && (
      <>
        <YearSelect
          items={items}
          value={year.id}
          disabled={editing}
          onChange={(tahun) => void ask({ tahun, rombel: null })}
        />
        {!cover && !editing && timetable && !!sheet?.tiles.size && (
          <PrintMenu timetable={timetable} sheet={sheet} onPrint={print} />
        )}
        {!cover && managing && view === "rombel" && hasHours(timetable) && (
          <Button variant="primary" onClick={() => edit(true)}>
            <PencilSimpleIcon />
            {m.tt_edit_schedule()}
          </Button>
        )}
      </>
    );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_schedule()} actions={actions()} />
      <YearState years={years}>
        {({ id }) => (
          <>
            {managing && <Views cover={cover} onTab={(tab) => void ask({ tab, tanggal: day })} />}
            {!cover && groupsLink && view === "rombel" && row && (
              <Ungrouped unit={unit} year={id} row={row} link={groupsLink(row.classGroupId)} />
            )}
            <Block>
              <ListState
                query={query}
                explain={errorMessage}
                empty={timetable && nothing(timetable, canSave, hoursLink)}
              >
                {(shown) =>
                  cover ? (
                    <CoverPanel
                      key={id}
                      unit={unit}
                      year={id}
                      timetable={shown}
                      day={day}
                      onDay={(tanggal) => void ask({ tanggal })}
                    />
                  ) : editing && row ? (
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
                    <Shown
                      timetable={shown}
                      view={view}
                      row={row}
                      teacher={teacher}
                      teachers={teachers}
                      sheet={sheet}
                      onAsk={(next) => void ask(next)}
                    />
                  )
                }
              </ListState>
            </Block>
          </>
        )}
      </YearState>
      {printing && timetable && year && (
        <SchedulePrint
          school={school}
          year={year.name}
          timetable={timetable}
          sheets={printing}
          onDone={() => print(undefined)}
        />
      )}
    </Page>
  );
}

/** A pupil in none of a division's groups has no lesson in that hour; the school is told (spec 0035 FR-010). */
function Ungrouped({
  unit,
  year,
  row,
  link,
}: {
  unit: string;
  year: string;
  row: Timetable["classes"][number];
  link: ReactNode;
}) {
  const query = usePupilGroups(unit, row.classGroupId, year);
  return (
    <ListState query={query} explain={errorMessage}>
      {({ divisions }) => (
        <MissingPupils
          ids={divisions.flatMap((division) => division.withoutStudentIds)}
          name={row.classGroupName}
          link={link}
        />
      )}
    </ListState>
  );
}

function MissingPupils({ ids, name, link }: { ids: string[]; name: string; link: ReactNode }) {
  const left = new Set(ids);
  if (!left.size) return null;
  return (
    <Notice
      tone="warning"
      title={m.tt_ungrouped({ count: formatNumber(left.size), name })}
      action={link}
    >
      {m.tt_ungrouped_hint()}
    </Notice>
  );
}

const hasHours = (timetable: Timetable | undefined) =>
  !!timetable?.classes.length && timetable.hours.days.length > 0;

type View = (typeof views)[number];
type Asked = { lihat: View | null; rombel: string | null; guru: string | null };

/** Whose week the address asks for: a teacher starts at their own, everybody else at the first class. */
function shownOf(timetable: Timetable | undefined, asked: Asked, canSave: boolean) {
  const teachers = timetable ? teachersOf(timetable) : [];
  const me = teachers.find(({ id }) => id === timetable?.staffId);
  const view = asked.lihat ?? (me && !canSave ? "guru" : "rombel");
  const row =
    timetable?.classes.find(({ classGroupId }) => classGroupId === asked.rombel) ??
    timetable?.classes[0];
  const teacher = teachers.find(({ id }) => id === asked.guru) ?? me ?? teachers[0];
  const sheet =
    timetable &&
    (view === "guru"
      ? teacher && teacherSheet(timetable, teacher)
      : row && classSheet(timetable, row));
  return { teachers, teacher, view, row, sheet } as const;
}

function PrintMenu({
  timetable,
  sheet,
  onPrint,
}: {
  timetable: Timetable;
  sheet: WeekSheet;
  onPrint: (sheets: readonly WeekSheet[]) => void;
}) {
  const every = timetable.classes.filter(({ lessons }) => lessons.length > 0);
  return (
    <Menu>
      <MenuTrigger asChild>
        <Button>
          <PrinterIcon />
          {m.tt_print()}
        </Button>
      </MenuTrigger>
      <MenuContent align="end">
        <MenuItem onSelect={() => onPrint([sheet])}>
          {m.tt_print_one({ name: sheet.name })}
        </MenuItem>
        <MenuItem
          disabled={!every.length}
          onSelect={() => onPrint(every.map((c) => classSheet(timetable, c)))}
        >
          {m.tt_print_all({ count: formatNumber(every.length) })}
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}

/** One class or one teacher, and the choice between them. */
function Shown({
  timetable,
  view,
  row,
  teacher,
  teachers,
  sheet,
  onAsk: ask,
}: {
  timetable: Timetable;
  onAsk: (next: Partial<Asked>) => void;
} & ReturnType<typeof shownOf>) {
  return (
    <Card>
      <Toolbar
        inset
        filters={
          <>
            <Segmented
              label={m.tt_view()}
              value={view}
              onChange={(lihat) => ask({ lihat })}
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
                onValueChange={(rombel) => ask({ rombel })}
                options={timetable.classes.map((c) => ({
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
                  onValueChange={(guru) => ask({ guru })}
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
      <Week
        timetable={timetable}
        sheet={sheet}
        empty={
          view === "rombel" && row
            ? m.tt_class_empty({ name: row.classGroupName })
            : m.tt_no_schedule()
        }
      />
    </Card>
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

/** One week on screen, or why there is nothing to show. */
function Week({
  timetable,
  sheet,
  empty,
}: {
  timetable: Timetable;
  sheet: WeekSheet | undefined;
  empty: string;
}) {
  if (!sheet?.tiles.size)
    return (
      <EmptyState icon={<CalendarIcon />} title={empty} description={m.tt_class_empty_hint()} />
    );
  return <WeekTable timetable={timetable} tiles={sheet.tiles} />;
}
