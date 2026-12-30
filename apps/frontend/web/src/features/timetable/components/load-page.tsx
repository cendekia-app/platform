import type { TeacherLoad, TeachingLoad } from "@cendekia/api-client/academic";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { ClockIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryStates } from "nuqs";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { ListState } from "~/components/directory/directory-card";
import { PickUnit } from "~/components/states/pick-unit";
import { YearState } from "~/components/states/year-state";
import { useSchoolYear } from "~/hooks/use-school-year";
import { validDay } from "~/lib/week";

import { keys, timetableApi } from "../hooks/timetable-api";
import { loadTable } from "../model/load";
import { YearSelect } from "./year-frame";

const parameters = { tahun: parseAsString, tanggal: parseAsString };

/** How many lessons each teacher has a week, in the timetable in force on a day (spec 0035 FR-014, FR-015). */
export function LoadPage({ unit }: { unit: string | null }) {
  return unit ? <Load unit={unit} /> : <PickUnit title={m.nav_teaching_load()} />;
}

function Load({ unit }: { unit: string }) {
  const [asked, ask] = useQueryStates(parameters);
  const [today] = useState(() => formatIsoDate(new Date()));
  const day = validDay(asked.tanggal) ? asked.tanggal : today;
  const years = useSchoolYear(unit, asked.tahun);
  const { items, year } = years;
  const query = useQuery({
    queryKey: keys.load(unit, year?.id, day),
    queryFn: () => timetableApi.load(unit, year?.id ?? "", day),
    enabled: !!year,
  });
  const rows = query.data?.items;
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_teaching_load()}
        actions={
          year && (
            <>
              <YearSelect items={items} value={year.id} onChange={(tahun) => void ask({ tahun })} />
              <DatePicker
                label={m.ld_day()}
                value={day}
                today={today}
                onChange={(tanggal) => void ask({ tanggal: tanggal === today ? null : tanggal })}
              />
              {!!rows?.length && (
                <ExportMenu subject={m.ld_subject()} table={() => loadTable(rows)} />
              )}
            </>
          )
        }
      />
      <YearState years={years}>
        {() => (
          <Block>
            <ListState query={query} explain={errorMessage} empty={query.data && why(query.data)}>
              {(load) => (
                <Card>
                  <ul className="flex flex-col divide-y px-5 text-sm">
                    {load.items.map((teacher) => (
                      <Teacher key={teacher.staffId} teacher={teacher} />
                    ))}
                  </ul>
                </Card>
              )}
            </ListState>
          </Block>
        )}
      </YearState>
    </Page>
  );
}

function why({ known, items }: TeachingLoad) {
  if (items.length) return undefined;
  return (
    <Card>
      <EmptyState
        icon={<ClockIcon />}
        title={known ? m.ld_none() : m.ld_unknown()}
        description={known ? m.ld_none_hint() : m.ld_unknown_hint()}
      />
    </Card>
  );
}

const week = ({ lessons, minutes }: { lessons: number; minutes: number }) =>
  m.ld_week({ lessons: formatNumber(lessons), minutes: formatNumber(minutes) });

function Teacher({ teacher }: { teacher: TeacherLoad }) {
  return (
    <li>
      <details>
        <summary className="flex min-h-14 cursor-pointer flex-wrap items-center justify-between gap-x-4 rounded-md py-2 outline-none focus-visible:shadow-focus">
          <span className="font-medium">{teacher.staffName ?? m.tch_gone()}</span>
          <span className="tabular">{week(teacher)}</span>
        </summary>
        <ul className="flex flex-col gap-1 pb-3 text-muted-foreground">
          {teacher.parts.map((part) => (
            <li
              key={`${part.classGroupName} ${part.subjectName} ${part.groupName}`}
              className="flex flex-wrap justify-between gap-x-4"
            >
              <span>
                {[part.classGroupName, part.subjectName, part.groupName]
                  .filter(Boolean)
                  .join(" · ")}
              </span>
              <span className="tabular">{week(part)}</span>
            </li>
          ))}
        </ul>
      </details>
    </li>
  );
}
