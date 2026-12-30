import type { PupilGroups, Timetable } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { UsersThreeIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { parseAsString, useQueryStates } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { YearState } from "~/components/states/year-state";
import { useSchoolYear } from "~/hooks/use-school-year";

import { usePupilGroups, useTimetable } from "../hooks/timetable-api";
import { DivisionDialog } from "./division-dialog";
import { YearSelect } from "./year-frame";

const parameters = { tahun: parseAsString, rombel: parseAsString };

/** How each class splits for a lesson, and who is in none of the groups (spec 0035 FR-009, FR-010). */
export function GroupsPage({ unit, canSave }: { unit: string | null; canSave: boolean }) {
  return unit ? (
    <Groups unit={unit} canSave={canSave} />
  ) : (
    <PickUnit title={m.nav_pupil_groups()} />
  );
}

type Division = PupilGroups["divisions"][number];

function useClassGroups(unit: string) {
  const [asked, ask] = useQueryStates(parameters);
  const years = useSchoolYear(unit, asked.tahun);
  const { year } = years;
  const timetable = useTimetable(unit, year?.id);
  const classes = timetable.data?.classes ?? [];
  const row = classes.find(({ classGroupId }) => classGroupId === asked.rombel) ?? classes[0];
  const query = usePupilGroups(unit, row?.classGroupId, year?.id);
  const subjects =
    timetable.data?.teaching.filter((t) => t.classGroupId === row?.classGroupId) ?? [];
  return { ask, years, timetable, classes, row, query, subjects };
}

function Groups({ unit, canSave }: { unit: string; canSave: boolean }) {
  const client = useQueryClient();
  const [editing, edit] = useState<Division | "new">();
  const { ask, years, timetable, classes, row, query, subjects } = useClassGroups(unit);
  const { items, year } = years;
  const read = query.data;
  const done = () => {
    edit(undefined);
    void client.invalidateQueries({ queryKey: ["academic", unit] });
  };
  const add = canSave && !!subjects.length && read && read.divisions.length < 10 && (
    <Button variant="primary" onClick={() => edit("new")}>
      {m.pg_add()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_pupil_groups()}
        actions={
          year && (
            <>
              <YearSelect
                items={items}
                value={year.id}
                onChange={(tahun) => void ask({ tahun, rombel: null })}
              />
              {row && (
                <ClassSelect
                  classes={classes}
                  value={row.classGroupId}
                  onChange={(rombel) => void ask({ rombel })}
                />
              )}
              {!!read?.divisions.length && add}
            </>
          )
        }
      />
      <YearState years={years}>
        {() => (
          <Block>
            <ListState
              query={timetable}
              explain={errorMessage}
              empty={
                classes.length === 0 ? (
                  <Card>
                    <EmptyState title={m.tch_no_classes()} description={m.tt_no_classes_hint()} />
                  </Card>
                ) : undefined
              }
            >
              {() => (
                <ListState query={query} explain={errorMessage}>
                  {(shown) =>
                    shown.divisions.length ? (
                      <div className="flex flex-col gap-4">
                        {shown.divisions.map((division) => (
                          <DivisionCard
                            key={division.id}
                            read={shown}
                            division={division}
                            subjects={subjects}
                            {...(canSave ? { onEdit: () => edit(division) } : {})}
                          />
                        ))}
                      </div>
                    ) : (
                      <Card>
                        <EmptyState
                          icon={<UsersThreeIcon />}
                          title={m.pg_none({ name: row?.classGroupName ?? "" })}
                          description={subjects.length ? m.pg_none_hint() : m.tt_no_teaching_hint()}
                          action={add}
                        />
                      </Card>
                    )
                  }
                </ListState>
              )}
            </ListState>
          </Block>
        )}
      </YearState>
      {editing && read && year && (
        <DivisionDialog
          unit={unit}
          schoolYearId={year.id}
          read={read}
          division={editing === "new" ? undefined : editing}
          subjects={subjects}
          onSaved={(removed) => {
            toast.success(removed ? m.pg_removed() : m.pg_saved());
            done();
          }}
          onClose={done}
        />
      )}
    </Page>
  );
}

function ClassSelect({
  classes,
  value,
  onChange,
}: {
  classes: Timetable["classes"];
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <Select
      aria-label={m.tch_class()}
      className="w-36"
      value={value}
      onValueChange={onChange}
      options={classes.map((c) => ({ value: c.classGroupId, label: c.classGroupName }))}
    />
  );
}

function DivisionCard({
  read,
  division,
  subjects,
  onEdit,
}: {
  read: PupilGroups;
  division: Division;
  subjects: Timetable["teaching"];
  onEdit?: () => void;
}) {
  const names = new Map(read.pupils.map(({ id, name }) => [id, name]));
  const listed = (ids: readonly string[]) => ids.map((id) => names.get(id)).join(", ");
  const without = division.withoutStudentIds;
  return (
    <Card aria-label={division.name}>
      <CardHeader
        icon={false}
        title={division.name}
        actions={
          onEdit && (
            <Button
              size="sm"
              variant="secondary"
              aria-label={m.pg_edit_of({ name: division.name })}
              onClick={onEdit}
            >
              {m.tt_edit()}
            </Button>
          )
        }
      />
      {without.length > 0 && (
        <div className="mx-5 mt-2 rounded-md bg-tone-amber-soft px-3 py-2 text-sm text-tone-amber-ink">
          <p className="font-medium">{m.pg_without({ count: formatNumber(without.length) })}</p>
          <p>{listed(without)}</p>
        </div>
      )}
      <ul className="flex flex-col divide-y px-5 pb-2 text-sm">
        {division.groups.map((group) => (
          <li key={group.id} className="flex flex-col gap-1 py-3">
            <p className="font-medium">
              {group.name} · {subjects.find((t) => t.id === group.teachingId)?.subjectName}
            </p>
            <p className="text-muted-foreground">
              {group.staffName ?? m.tch_gone()} ·{" "}
              {m.pg_pupils({ count: formatNumber(group.studentIds.length) })}
            </p>
            <p>{listed(group.studentIds)}</p>
          </li>
        ))}
      </ul>
    </Card>
  );
}
