import type {
  ClassGroup,
  Enrolment,
  ListEnrolmentsStatus,
  Semester,
} from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, NameCell, type DataColumn } from "@cendekia/ui/components/data-list";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { ArrowBendUpRightIcon, UserPlusIcon } from "@phosphor-icons/react";
import { keepPreviousData, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { ExportList } from "~/components/data-transfer/export-list";
import { DirectoryCard, ListState } from "~/components/directory/directory-card";
import { usePrivateList, type PrivateList } from "~/components/directory/use-private-list";
import { PageMessage } from "~/components/states/page-message";

import { api } from "../hooks/enrolments-api";
import { carryOverOpen } from "../model/carry-over";
import { problem } from "../model/problem";
import { AddStudent } from "./add-student";
import { CarryOver } from "./carry-over";
import { EnrolmentSheet } from "./enrolment-sheet";

type Access = {
  create: boolean;
  move: boolean;
  /** Opens the record of a pupil; absent for those who may not read it. */
  openPupil?: ((pupil: { id: string; name: string }) => void) | undefined;
};

export function EnrolmentsPage({
  unit,
  read,
  create,
  move,
  openPupil,
}: Access & { unit: string | null; read: boolean }) {
  if (unit && read)
    return <Terms key={unit} unit={unit} create={create} move={move} openPupil={openPupil} />;
  return (
    <Frame>
      <PageMessage alert={!!unit}>{unit ? m.period_denied() : m.group_choose()}</PageMessage>
    </Frame>
  );
}

function Frame({ action, children }: { action?: ReactNode; children: ReactNode }) {
  return (
    <Page>
      <PageHeader
        title={m.nav_enrolments()}
        actions={action && <span className="contents max-sm:hidden">{action}</span>}
      />
      <Block>{children}</Block>
      {action && <ActionDock>{action}</ActionDock>}
    </Page>
  );
}

function Terms({ unit, create, move, openPupil }: Access & { unit: string }) {
  const [selection, select] = useState("");
  const [today] = useState(() => formatIsoDate(new Date()));
  const years = useQuery({ queryKey: ["enrolment-years", unit], queryFn: () => api.terms(unit) });
  const terms = (years.data ?? []).flatMap((year) =>
    year.semesters.map((term) => ({ year, term })),
  );
  const current =
    terms.find(({ term }) => term.id === selection) ??
    terms.find(
      ({ year, term }) =>
        year.status === "active" && term.startsOn <= today && term.endsOn >= today,
    ) ??
    terms.find(({ year }) => year.status === "active") ??
    terms[0];
  const groups = useQuery({
    queryKey: ["enrolment-groups", unit, current?.term.schoolYearId],
    queryFn: () => api.groups(unit, current?.term.schoolYearId ?? ""),
    enabled: !!current,
    gcTime: 0,
  });
  if (years.data && !current)
    return (
      <Frame>
        <PageMessage>{m.period_empty()}</PageMessage>
      </Frame>
    );
  if (!current || !groups.data)
    return (
      <Frame>
        <Card>
          {years.data ? (
            <ListState query={groups} explain={problem}>
              {() => null}
            </ListState>
          ) : (
            <ListState query={years} explain={problem}>
              {() => null}
            </ListState>
          )}
        </Card>
      </Frame>
    );
  const open = current.year.status !== "closed";
  return (
    <Roster
      key={current.year.id}
      unit={unit}
      term={current.term}
      groups={groups.data}
      create={create && open}
      move={move && open}
      openPupil={openPupil}
      carry={create && carryOverOpen(current.year, current.term, today)}
      termFilter={(restart) => (
        <Select
          aria-label={m.enrol_term()}
          className="w-56"
          value={current.term.id}
          onValueChange={(id) => {
            select(id);
            restart();
          }}
          options={terms.map(({ year, term }) => ({
            value: term.id,
            label: m.enrol_option({ year: year.name, number: term.number }),
          }))}
        />
      )}
    />
  );
}

const columns: DataColumn[] = [
  { label: m.staff_name(), main: true },
  { label: m.pupil_nis(), width: "w-28", hide: "@lg" },
  { label: m.pupil_nisn(), width: "w-28", hide: "@2xl" },
  { label: m.enrol_class(), width: "w-20", strong: true },
  { label: m.enrol_status_short(), width: "w-28" },
];

const any = "all";
const classOptions = (groups: ClassGroup[]) => [
  { value: any, label: m.enrol_all_classes() },
  ...groups.map((row) => ({ value: row.id, label: row.name })),
];
const statusOptions = () => [
  { value: any, label: m.enrol_all_statuses() },
  { value: "active", label: m.enrol_active() },
  { value: "ended", label: m.enrol_ended() },
];

/** One page of the semester's pupils, narrowed by class, status and search. */
function useRoster(unit: string, semesterId: string, list: PrivateList) {
  const [group, setGroup] = useState<string>(any);
  const [status, setStatus] = useState<string>(any);
  const query = useQuery({
    queryKey: ["enrolments", unit, semesterId, group, status, list.token],
    queryFn: () =>
      api.list(unit, {
        semesterId,
        classGroupId: group === any ? undefined : group,
        status: status === any ? undefined : (status as ListEnrolmentsStatus),
        q: list.term || undefined,
        cursor: list.cursor,
      }),
    placeholderData: keepPreviousData,
    gcTime: 0,
  });
  return { query, group, setGroup, status, setStatus };
}

function filterValue(value: string) {
  return value === any ? "" : value;
}

function Roster({
  unit,
  term,
  groups,
  create,
  move,
  carry,
  termFilter,
  openPupil,
}: Access & {
  unit: string;
  term: Semester;
  groups: ClassGroup[];
  /** Pupils of semester 1 may be carried into this one. */
  carry: boolean;
  /** The semester choice; changing it starts the list again from its first page. */
  termFilter: (restart: () => void) => ReactNode;
}) {
  const list = usePrivateList();
  const { query, group, setGroup, status, setStatus } = useRoster(unit, term.id, list);
  const [adding, add] = useState(false);
  const [carrying, carryOn] = useState(false);
  const [viewing, view] = useState<Enrolment>();
  const names = new Map(groups.map((row) => [row.id, row.name]));
  const openGroups = groups.filter((row) => !row.archived);
  const filtered = !!list.term || group !== any || status !== any;
  const nobody = query.data?.items.length === 0 && !filtered;
  const action = create && openGroups.length > 0 && (
    <RosterActions
      carry={carry}
      nobody={nobody}
      onCarry={() => carryOn(true)}
      onAdd={() => add(true)}
    />
  );
  return (
    <Frame action={action}>
      <DirectoryCard
        list={list}
        query={query}
        placeholder={m.enrol_search()}
        explain={problem}
        filters={
          <>
            {termFilter(list.restart)}
            <ExportList
              source="roster.enrolments"
              filters={{
                semesterId: term.id,
                classGroupId: filterValue(group),
                status: filterValue(status),
                q: list.term,
              }}
            />
            <RosterFilters
              groups={groups}
              group={group}
              status={status}
              onGroup={(value) => {
                setGroup(value);
                list.restart();
              }}
              onStatus={(value) => {
                setStatus(value);
                list.restart();
              }}
            />
          </>
        }
        empty={
          filtered
            ? { title: m.enrol_empty() }
            : nobodyYet(carry, openGroups.length > 0, () => carryOn(true))
        }
      >
        {(items) => (
          <DataList
            columns={columns}
            rows={items.map((row) => ({
              key: row.id,
              cells: cells(row, names.get(row.classGroupId)),
              onClick: () => view(row),
            }))}
          />
        )}
      </DirectoryCard>
      {adding && (
        <AddStudent
          unit={unit}
          term={term}
          groups={openGroups}
          initial={filterValue(group)}
          close={(saved) => {
            add(false);
            if (saved) toast.success(m.enrol_saved());
          }}
        />
      )}
      {carrying && <CarryRoster unit={unit} term={term} onClose={() => carryOn(false)} />}
      {viewing && (
        <EnrolmentSheet
          unit={unit}
          term={term}
          groups={openGroups}
          group={names.get(viewing.classGroupId)}
          row={viewing}
          canMove={move && viewing.status === "active"}
          openPupil={
            openPupil && (() => openPupil({ id: viewing.studentId, name: viewing.studentName }))
          }
          close={(saved) => {
            view(undefined);
            if (!saved) return;
            toast.success(m.enrol_moved());
            void query.refetch();
          }}
        />
      )}
    </Frame>
  );
}
function CarryRoster({
  unit,
  term,
  onClose,
}: {
  unit: string;
  term: Semester;
  onClose: () => void;
}) {
  const cache = useQueryClient();
  return (
    <CarryOver
      unit={unit}
      term={term}
      close={(placed) => {
        onClose();
        if (placed === undefined) return;
        toast.success(
          placed ? m.roll_next_semester_done({ n: placed }) : m.roll_next_semester_none(),
        );
        void cache.invalidateQueries({ queryKey: ["enrolments", unit] });
      }}
    />
  );
}

function RosterFilters({
  groups,
  group,
  status,
  onGroup,
  onStatus,
}: {
  groups: ClassGroup[];
  group: string;
  status: string;
  onGroup: (value: string) => void;
  onStatus: (value: string) => void;
}) {
  return (
    <>
      <Select
        aria-label={m.enrol_class()}
        className="w-40"
        value={group}
        onValueChange={onGroup}
        options={classOptions(groups)}
      />
      <Select
        aria-label={m.enrol_status()}
        className="w-40"
        value={status}
        onValueChange={onStatus}
        options={statusOptions()}
      />
    </>
  );
}

/** Adding a pupil leads, except in an empty semester that can take over the last one. */
function RosterActions({
  carry,
  nobody,
  onCarry,
  onAdd,
}: {
  carry: boolean;
  nobody: boolean;
  onCarry: () => void;
  onAdd: () => void;
}) {
  return (
    <>
      {carry && !nobody && <CarryButton variant="secondary" onClick={onCarry} />}
      <Button variant={carry && nobody ? "secondary" : "primary"} onClick={onAdd}>
        <UserPlusIcon aria-hidden />
        {m.enrol_add()}
      </Button>
    </>
  );
}

function CarryButton({
  variant,
  onClick,
}: {
  variant: "primary" | "secondary";
  onClick: () => void;
}) {
  return (
    <Button variant={variant} onClick={onClick}>
      <ArrowBendUpRightIcon aria-hidden />
      {m.roll_next_semester()}
    </Button>
  );
}

const nobodyYet = (carry: boolean, hasClasses: boolean, onCarry: () => void) => ({
  title: m.enrol_nobody(),
  description: carry
    ? m.roll_next_semester_empty()
    : hasClasses
      ? m.enrol_nobody_next()
      : m.enrol_none(),
  action: carry && <CarryButton variant="primary" onClick={onCarry} />,
});

const cells = (row: Enrolment, group = "-") => [
  <NameCell key="name" name={row.studentName} />,
  row.studentNis ?? "-",
  row.studentNisn ?? "-",
  group,
  <Badge key="status" tone={row.status === "active" ? "success" : "neutral"}>
    {row.status === "active" ? m.enrol_active() : m.enrol_ended()}
  </Badge>,
];
