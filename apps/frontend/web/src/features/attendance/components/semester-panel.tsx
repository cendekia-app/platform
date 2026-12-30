import type { PupilRecap, SemesterRecap } from "@cendekia/api-client/attendance";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Select } from "@cendekia/ui/components/select";
import { DownloadSimpleIcon } from "@phosphor-icons/react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { downloadTable } from "~/lib/spreadsheet";

import { classDay } from "../hooks/attendance-api";
import { semesterRecap } from "../hooks/review-api";
import { recapWorkbook, shortfall } from "../model/recap";
import { plainDay, schoolToday } from "../model/school-day";
import { SemesterSelect, useSemesters } from "./semester-picker";

/** One class over a semester, with what is missing said apart from what was absent. */
export function SemesterPanel({
  unit,
  open,
  onOpen,
}: {
  unit: string;
  open: string | null;
  onOpen: (id: string) => void;
}) {
  const today = schoolToday();
  const [picked, setPicked] = useState("");
  const { query: years, options, semester } = useSemesters(unit, today, picked);
  // The classes as they were on the semester's last day, so a recap stays readable between semesters.
  const day = semester && (semester.endsOn < today ? semester.endsOn : today);
  const groups = useQuery({
    queryKey: ["attendance-classes", unit, day],
    queryFn: () => classDay(unit, day),
    enabled: !!day,
  });
  const classes = groups.data?.items ?? [];
  const classGroup = (classes.find(({ id }) => id === open) ?? classes[0])?.id ?? "";
  const query = useQuery({
    queryKey: ["attendance-semester", unit, semester?.id, classGroup],
    queryFn: () => semesterRecap(unit, semester?.id ?? "", classGroup),
    enabled: !!semester && !!classGroup,
    // Names and identity numbers leave memory with the screen.
    gcTime: 0,
  });
  return (
    <>
      <div className="grid gap-2 sm:flex">
        <Select
          aria-label={m.presence_pick_class()}
          className="sm:w-40"
          value={classGroup}
          onValueChange={onOpen}
          options={classes.map(({ id, name }) => ({
            value: id,
            label: m.presence_class({ name }),
          }))}
        />
        {semester && <SemesterSelect options={options} value={semester.id} onChange={setPicked} />}
      </div>
      {query.data ? (
        <Recap unit={unit} data={query.data} />
      ) : (
        <Card>
          <Pending
            years={years}
            semester={!!semester}
            groups={groups}
            classGroup={classGroup}
            query={query}
          />
        </Card>
      )}
    </>
  );
}

type Read<T> = Parameters<typeof ListState<T>>[0]["query"];

/** What shows before the recap: the first of the three reads that has not answered, or has nothing. */
function Pending({
  years,
  semester,
  groups,
  classGroup,
  query,
}: {
  years: Read<unknown>;
  semester: boolean;
  groups: Read<unknown>;
  classGroup: string;
  query: Read<unknown>;
}) {
  const read = !semester ? years : !classGroup ? groups : query;
  const nothing = !semester ? m.recap_no_semester() : !classGroup && m.presence_no_class();
  return (
    <ListState
      query={read}
      explain={errorMessage}
      empty={nothing && !!read.data && <EmptyState title={nothing} />}
    >
      {() => null}
    </ListState>
  );
}

function Recap({ unit, data }: { unit: string; data: SemesterRecap }) {
  const short = data.items.filter(({ complete }) => !complete).length;
  // A fresh read, so the file and the audit entry hold the same numbers.
  const download = useMutation({
    gcTime: 0,
    mutationFn: async () => {
      const fresh = await semesterRecap(unit, data.semesterId, data.classGroupId, "export");
      await downloadTable(
        recapWorkbook(fresh),
        `rekap-presensi-${fresh.classGroupName}-${fresh.schoolYear.replace("/", "-")}-${fresh.semesterNumber}`,
        "xlsx",
      );
    },
  });
  return (
    <Card>
      <CardHeader
        title={m.presence_class({ name: data.classGroupName })}
        description={m.recap_through({ day: plainDay(data.through) })}
        actions={
          data.items.length > 0 && (
            <Button
              className="min-h-11"
              loading={download.isPending}
              onClick={() => download.mutate()}
            >
              <DownloadSimpleIcon aria-hidden />
              {m.recap_download()}
            </Button>
          )
        }
      />
      {download.isError && (
        <p role="alert" className="px-4 text-sm text-destructive-ink">
          {errorMessage(download.error)}
        </p>
      )}
      {data.items.length ? (
        <>
          {short > 0 && (
            <CardBody>
              <p className="text-sm text-warning-ink">{m.recap_short({ count: short })}</p>
            </CardBody>
          )}
          <DataList
            columns={[
              { label: m.recap_name(), main: true },
              { label: m.presence_sakit(), width: "w-14", align: "right" },
              { label: m.presence_izin(), width: "w-14", align: "right" },
              { label: m.recap_alpa_short(), width: "w-14", align: "right", strong: true },
              { label: m.presence_telat(), width: "w-14", align: "right", hide: "@xl" },
              { label: m.presence_empty(), width: "w-24", align: "right", hide: "@2xl" },
              { label: m.recap_held_column(), width: "w-24", align: "right", hide: "@2xl" },
            ]}
            rows={data.items.map((pupil) => ({
              key: pupil.studentId,
              tone: pupil.complete ? undefined : ("warning" as const),
              cells: cells(pupil),
            }))}
          />
        </>
      ) : (
        <EmptyState title={m.recap_empty()} />
      )}
    </Card>
  );
}

function cells(pupil: PupilRecap) {
  return [
    <span key="name" className="flex min-w-0 flex-col gap-1">
      <span className="wrap-anywhere">{pupil.name}</span>
      {/* A phone keeps only the Alpa column, and e-Rapor needs all three. */}
      <span className="text-xs text-muted-foreground @sm:hidden">
        {m.recap_sick_excused({ sakit: pupil.sakit, izin: pupil.izin })}
      </span>
      {!pupil.complete && (
        <span className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground">
          <Badge tone="warning">{m.recap_incomplete()}</Badge>
          {shortfall(pupil)}
        </span>
      )}
    </span>,
    formatNumber(pupil.sakit),
    formatNumber(pupil.izin),
    formatNumber(pupil.alpa),
    formatNumber(pupil.late),
    formatNumber(pupil.missing),
    formatNumber(pupil.held),
  ];
}
