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
import { Select } from "@cendekia/ui/components/select";
import { UserPlusIcon } from "@phosphor-icons/react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { DataList, NameCell, type DataColumn } from "~/components/common/data-list";
import { ExportList } from "~/components/data-transfer/export-list";
import { DirectoryCard, ListState } from "~/components/directory/directory-card";
import { usePrivateList } from "~/components/directory/use-private-list";
import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { api } from "../hooks/enrolments-api";
import { problem } from "../model/problem";
import { AddStudent } from "./add-student";
import { EnrolmentSheet } from "./enrolment-sheet";

type Access = { create: boolean; move: boolean };

export function EnrolmentsPage({
  unit,
  read,
  create,
  move,
}: Access & { unit: string | null; read: boolean }) {
  if (unit && read) return <Terms key={unit} unit={unit} create={create} move={move} />;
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

function Terms({ unit, create, move }: Access & { unit: string }) {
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
      key={current.term.id}
      unit={unit}
      term={current.term}
      groups={groups.data}
      create={create && open}
      move={move && open}
      termFilter={
        <Select
          aria-label={m.enrol_term()}
          className="w-56"
          value={current.term.id}
          onValueChange={select}
          options={terms.map(({ year, term }) => ({
            value: term.id,
            label: m.enrol_option({ year: year.name, number: term.number }),
          }))}
        />
      }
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

function Roster({
  unit,
  term,
  groups,
  create,
  move,
  termFilter,
}: Access & { unit: string; term: Semester; groups: ClassGroup[]; termFilter: ReactNode }) {
  const list = usePrivateList();
  const [group, setGroup] = useState<string>(any);
  const [status, setStatus] = useState<string>(any);
  const [adding, add] = useState(false);
  const [viewing, view] = useState<Enrolment>();
  const query = useQuery({
    queryKey: ["enrolments", unit, term.id, group, status, list.token],
    queryFn: () =>
      api.list(unit, {
        semesterId: term.id,
        classGroupId: group === any ? undefined : group,
        status: status === any ? undefined : (status as ListEnrolmentsStatus),
        q: list.term || undefined,
        cursor: list.cursor,
      }),
    placeholderData: keepPreviousData,
    gcTime: 0,
  });
  const names = new Map(groups.map((row) => [row.id, row.name]));
  const openGroups = groups.filter((row) => !row.archived);
  const filtered = !!list.term || group !== any || status !== any;
  const action = create && openGroups.length > 0 && (
    <Button variant="primary" onClick={() => add(true)}>
      <UserPlusIcon aria-hidden />
      {m.enrol_add()}
    </Button>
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
            {termFilter}
            <ExportList
              source="roster.enrolments"
              filters={{
                semesterId: term.id,
                classGroupId: group === any ? "" : group,
                status: status === any ? "" : status,
                q: list.term,
              }}
            />
            <Select
              aria-label={m.enrol_class()}
              className="w-40"
              value={group}
              onValueChange={(value) => {
                setGroup(value);
                list.restart();
              }}
              options={[
                { value: any, label: m.enrol_all_classes() },
                ...groups.map((row) => ({ value: row.id, label: row.name })),
              ]}
            />
            <Select
              aria-label={m.enrol_status()}
              className="w-40"
              value={status}
              onValueChange={(value) => {
                setStatus(value);
                list.restart();
              }}
              options={[
                { value: any, label: m.enrol_all_statuses() },
                { value: "active", label: m.enrol_active() },
                { value: "ended", label: m.enrol_ended() },
              ]}
            />
          </>
        }
        empty={
          filtered
            ? { title: m.enrol_empty() }
            : {
                title: m.enrol_nobody(),
                description: openGroups.length ? m.enrol_nobody_next() : m.enrol_none(),
              }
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
          initial={group === any ? "" : group}
          close={(saved) => {
            add(false);
            if (saved) toast.success(m.enrol_saved());
          }}
        />
      )}
      {viewing && (
        <EnrolmentSheet
          unit={unit}
          term={term}
          groups={openGroups}
          group={names.get(viewing.classGroupId)}
          row={viewing}
          canMove={move && viewing.status === "active"}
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

const cells = (row: Enrolment, group = "-") => [
  <NameCell key="name" name={row.studentName} />,
  row.studentNis ?? "-",
  row.studentNisn ?? "-",
  group,
  <Badge key="status" tone={row.status === "active" ? "success" : "neutral"}>
    {row.status === "active" ? m.enrol_active() : m.enrol_ended()}
  </Badge>,
];
