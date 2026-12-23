import type { StudentStatus, StudentSummaryPage } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { Input } from "@cendekia/ui/components/input";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { students } from "../hooks/student-api";
import type { GuardianAccess } from "../model/guardian";
import type { Access } from "../model/student-form";
import { statusLabel } from "../model/student-status";
import { StudentDetail } from "./student-detail";
import { StudentEditor } from "./student-editor";
import { control } from "./student-status-dialog";
import { focus } from "./waiting";

type Props = { can: Access; guardians: GuardianAccess };
export function StudentsPage({ unit, ...access }: Props & { unit: string | null }) {
  return (
    <Page>
      <PageHeader title={m.nav_students()} />
      <Block className="flex flex-col gap-4">
        {!unit ? (
          <PageMessage>{m.pupil_choose()}</PageMessage>
        ) : access.can.list ? (
          <Directory unit={unit} {...access} />
        ) : (
          <PageMessage>{m.pupil_denied()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function Directory({ unit, can, guardians }: Props & { unit: string }) {
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [pages, setPages] = useState<string[]>([]);
  const [token, setToken] = useState(() => crypto.randomUUID());
  const [status, setStatus] = useState<StudentStatus>("active");
  const [viewing, view] = useState<string>();
  const [last, setLast] = useState<string>();
  const [adding, add] = useState(false);
  const [saved, setSaved] = useState(false);
  // Neither search terms nor name-bearing cursors belong in query keys or navigation.
  const list = useQuery({
    queryKey: ["student-page", unit, token],
    queryFn: () => students(unit, query, status, pages.at(-1)),
    enabled: !viewing,
    gcTime: 0,
  });
  function load(next: string[], term = query) {
    setPages(next);
    setQuery(term);
    setToken(crypto.randomUUID());
    setSaved(false);
  }
  if (viewing)
    return (
      <StudentDetail
        unit={unit}
        id={viewing}
        can={can}
        guardians={guardians}
        back={() => {
          setLast(viewing);
          view(undefined);
          setSaved(false);
          void list.refetch();
        }}
      />
    );
  const next = list.data?.nextCursor;
  return (
    <>
      <form
        className="flex flex-wrap items-end gap-2"
        method="post"
        autoComplete="off"
        onSubmit={(e) => {
          e.preventDefault();
          load([], search.trim());
        }}
      >
        <label className="grid min-w-0 flex-1 basis-64 gap-1">
          {m.pupil_search()}
          <Input
            type="search"
            value={search}
            minLength={2}
            maxLength={100}
            onChange={(e) => setSearch(e.target.value)}
          />
        </label>
        <Button type="submit" variant="secondary" disabled={search.trim().length === 1}>
          {m.pupil_find()}
        </Button>
        {query && (
          <Button
            type="button"
            variant="secondary"
            onClick={() => {
              setSearch("");
              load([], "");
            }}
          >
            {m.pupil_reset()}
          </Button>
        )}
        {can.create && (
          <Button type="button" onClick={() => add(true)}>
            {m.pupil_new()}
          </Button>
        )}
      </form>
      <StatusFilter
        value={status}
        change={(value) => {
          setStatus(value);
          load([]);
        }}
      />
      {saved && <output>{m.pupil_saved()}</output>}
      <Results
        list={list}
        filtered={!!query || status !== "active"}
        last={last}
        open={can.read ? view : undefined}
      />
      <div className="flex flex-wrap justify-between gap-2 empty:hidden">
        {!!pages.length && (
          <Button variant="secondary" onClick={() => load(pages.slice(0, -1))}>
            {m.pupil_prev()}
          </Button>
        )}
        {next && (
          <Button variant="secondary" onClick={() => load([...pages, next])}>
            {m.pupil_next()}
          </Button>
        )}
      </div>
      {adding && (
        <StudentEditor
          unit={unit}
          can={can}
          close={(success) => {
            add(false);
            setSaved(success);
            if (success) void list.refetch();
          }}
        />
      )}
    </>
  );
}

function StatusFilter({
  value,
  change,
}: {
  value: StudentStatus;
  change: (value: StudentStatus) => void;
}) {
  return (
    <label className="grid gap-1 sm:max-w-xs">
      {m.student_status()}
      <select
        className={control}
        value={value}
        onChange={(e) => change(e.target.value as StudentStatus)}
      >
        {Object.entries(statusLabel).map(([key, label]) => (
          <option key={key} value={key}>
            {label()}
          </option>
        ))}
      </select>
    </label>
  );
}

function Results({
  list,
  filtered,
  last,
  open,
}: {
  list: UseQueryResult<StudentSummaryPage>;
  filtered: boolean;
  /** The student just viewed; focus returns to that row. */
  last?: string;
  open?: (id: string) => void;
}) {
  return list.isPending ? (
    <Card className="p-5">{m.pupil_loading()}</Card>
  ) : list.isError ? (
    <Button onClick={() => void list.refetch()}>{m.staff_retry()}</Button>
  ) : list.data.items.length ? (
    <Card>
      <CardBody>
        <ul className="divide-y">
          {list.data.items.map((row) => (
            <li key={row.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
              <div className="min-w-0 wrap-anywhere">
                <h2 className="font-semibold">{row.fullName}</h2>
                <p className="text-sm text-muted-foreground">
                  {m.pupil_nis()} {row.nis ?? "—"} ·{" "}
                  {row.gender === "male" ? m.staff_male() : m.staff_female()}
                </p>
              </div>
              {open && (
                <Button
                  ref={row.id === last ? focus : undefined}
                  variant="secondary"
                  aria-label={m.student_open_named({ name: row.fullName })}
                  onClick={() => open(row.id)}
                >
                  {m.student_open()}
                </Button>
              )}
            </li>
          ))}
        </ul>
      </CardBody>
    </Card>
  ) : (
    <PageMessage>{filtered ? m.pupil_no_results() : m.pupil_empty()}</PageMessage>
  );
}
