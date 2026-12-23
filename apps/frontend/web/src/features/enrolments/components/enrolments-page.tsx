import type {
  ClassGroup,
  Enrolment,
  ListEnrolmentsStatus,
  Semester,
} from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { api } from "../hooks/enrolments-api";
import { AddStudent } from "./add-student";
import { MoveStudent } from "./move-student";
import { control, Message, numbers, Search, usePager } from "./search";

export function EnrolmentsPage({
  unit,
  read,
  create,
  move,
}: {
  unit: string | null;
  read: boolean;
  create: boolean;
  move: boolean;
}) {
  return (
    <Page>
      <PageHeader title={m.nav_enrolments()} />
      <Block className="flex flex-col gap-4">
        {!unit ? (
          <PageMessage>{m.group_choose()}</PageMessage>
        ) : read ? (
          <Terms unit={unit} create={create} move={move} />
        ) : (
          <PageMessage alert>{m.period_denied()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function Terms({ unit, create, move }: { unit: string; create: boolean; move: boolean }) {
  const [selection, select] = useState("");
  const [today] = useState(() => new Date().toISOString().slice(0, 10));
  const years = useQuery({ queryKey: ["enrolment-years", unit], queryFn: () => api.terms(unit) });
  if (!years.data || years.error)
    return <Message error={years.error} retry={() => void years.refetch()} />;
  const terms = years.data.flatMap((year) => year.semesters.map((term) => ({ year, term })));
  const current =
    terms.find(({ term }) => term.id === selection) ??
    terms.find(
      ({ year, term }) =>
        year.status === "active" && term.startsOn <= today && term.endsOn >= today,
    ) ??
    terms.find(({ year }) => year.status === "active") ??
    terms[0];
  if (!current) return <PageMessage>{m.period_empty()}</PageMessage>;
  return (
    <>
      <label>
        {m.enrol_term()}
        <select
          className={control}
          value={current.term.id}
          onChange={(e) => select(e.target.value)}
        >
          {terms.map(({ year, term }) => (
            <option key={term.id} value={term.id}>
              {m.enrol_option({ year: year.name, number: term.number })}
            </option>
          ))}
        </select>
      </label>
      <Roster
        key={current.term.id}
        unit={unit}
        term={current.term}
        create={create && current.year.status !== "closed"}
        move={move && current.year.status !== "closed"}
      />
    </>
  );
}

function Roster({
  unit,
  term,
  create,
  move,
}: {
  unit: string;
  term: Semester;
  create: boolean;
  move: boolean;
}) {
  const groups = useQuery({
    queryKey: ["enrolment-groups", unit, term.schoolYearId],
    queryFn: () => api.groups(unit, term.schoolYearId),
    gcTime: 0,
  });
  const [group, setGroup] = useState("");
  const [status, setStatus] = useState<ListEnrolmentsStatus>();
  const [q, search] = useState("");
  const [moving, setMoving] = useState<Enrolment>();
  const [moved, setMoved] = useState(false);
  const pager = usePager();
  const params = {
    semesterId: term.id,
    classGroupId: group || undefined,
    status,
    q: q || undefined,
    cursor: pager.cursor,
  };
  const rows = useQuery({
    queryKey: ["enrolments", unit, params],
    queryFn: () => api.list(unit, params),
    gcTime: 0,
  });
  if (!groups.data || groups.error)
    return <Message error={groups.error} retry={() => void groups.refetch()} />;
  return (
    <>
      <Filters
        groups={groups.data}
        group={group}
        status={status}
        setGroup={(value) => {
          setGroup(value);
          pager.reset();
        }}
        setStatus={(value) => {
          setStatus(value);
          pager.reset();
        }}
      />
      <Search
        onSearch={(text) => {
          search(text);
          pager.reset();
        }}
      />
      {create && (
        <AddStudent
          unit={unit}
          term={term}
          groups={groups.data.filter((g) => !g.archived)}
          initial={group}
        />
      )}
      {!rows.data?.items.length || rows.error ? (
        <Card className="p-5">
          <Message empty={!!rows.data} error={rows.error} retry={() => void rows.refetch()} />
        </Card>
      ) : (
        <List
          items={rows.data.items}
          groups={groups.data}
          move={
            move
              ? (row) => {
                  setMoved(false);
                  setMoving(row);
                }
              : undefined
          }
        />
      )}
      {moved && <output>{m.enrol_moved()}</output>}
      {moving && (
        <MoveStudent
          unit={unit}
          term={term}
          groups={groups.data.filter((g) => !g.archived)}
          row={moving}
          close={(saved) => {
            setMoving(undefined);
            setMoved(saved);
            if (saved) void rows.refetch();
          }}
        />
      )}
      {pager.buttons(rows.data?.nextCursor)}
    </>
  );
}

function Filters({
  groups,
  group,
  status,
  setGroup,
  setStatus,
}: {
  groups: ClassGroup[];
  group: string;
  status?: ListEnrolmentsStatus;
  setGroup: (id: string) => void;
  setStatus: (status?: ListEnrolmentsStatus) => void;
}) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <label>
        {m.enrol_class()}
        <select className={control} value={group} onChange={(e) => setGroup(e.target.value)}>
          <option value="">{m.enrol_all()}</option>
          {groups.map((g) => (
            <option key={g.id} value={g.id}>
              {g.name}
            </option>
          ))}
        </select>
      </label>
      <label>
        {m.enrol_status()}
        <select
          className={control}
          value={status ?? ""}
          onChange={(e) => setStatus((e.target.value as ListEnrolmentsStatus) || undefined)}
        >
          <option value="">{m.enrol_all()}</option>
          <option value="active">{m.enrol_active()}</option>
          <option value="ended">{m.enrol_ended()}</option>
        </select>
      </label>
    </div>
  );
}

function List({
  items,
  groups,
  move,
}: {
  items: Enrolment[];
  groups: ClassGroup[];
  move?: (row: Enrolment) => void;
}) {
  const names = new Map(groups.map((group) => [group.id, group.name]));
  return (
    <Card>
      <CardBody>
        <ul className="divide-y wrap-anywhere">
          {items.map((row) => (
            <li key={row.id} className="grid gap-1 py-3 sm:flex sm:items-center sm:gap-6">
              <div className="sm:flex-1">
                <strong>{row.studentName}</strong>
                <p className="text-muted-foreground">{numbers(row.studentNis, row.studentNisn)}</p>
              </div>
              <span>{names.get(row.classGroupId) ?? "—"}</span>
              <span>{row.status === "active" ? m.enrol_active() : m.enrol_ended()}</span>
              {move && row.status === "active" && (
                <Button
                  variant="secondary"
                  className="justify-self-start"
                  aria-label={m.enrol_move_named({ name: row.studentName })}
                  onClick={() => move(row)}
                >
                  {m.enrol_move()}
                </Button>
              )}
            </li>
          ))}
        </ul>
      </CardBody>
    </Card>
  );
}
