import type { StudentSummaryPage } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { Input } from "@cendekia/ui/components/input";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";

import { students } from "../hooks/student-api";
import type { Access } from "../model/student-form";
import { StudentEditor } from "./student-editor";

export function StudentsPage({ unit, can }: { unit: string | null; can: Access }) {
  return (
    <Page>
      <PageHeader title={m.pupil_title()} />
      <Block className="grid gap-4">
        {!unit ? (
          <p>{m.pupil_choose()}</p>
        ) : can.list ? (
          <Directory unit={unit} can={can} />
        ) : (
          <p>{m.pupil_denied()}</p>
        )}
      </Block>
    </Page>
  );
}

function Directory({ unit, can }: { unit: string; can: Access }) {
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [pages, setPages] = useState<string[]>([]);
  const [token, setToken] = useState(() => crypto.randomUUID());
  const [editor, open] = useState<{ id?: string }>();
  const [saved, setSaved] = useState(false);
  // Neither search terms nor name-bearing cursors belong in query keys or navigation.
  const list = useQuery({
    queryKey: ["student-page", unit, token],
    queryFn: () => students(unit, query, pages.at(-1)),
    gcTime: 0,
  });
  function load(next: string[], term = query) {
    setPages(next);
    setQuery(term);
    setToken(crypto.randomUUID());
    setSaved(false);
  }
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
          <Button type="button" onClick={() => open({})}>
            {m.pupil_new()}
          </Button>
        )}
      </form>
      {saved && <output>{m.pupil_saved()}</output>}
      <Results
        list={list}
        filtered={!!query}
        edit={can.read && can.edit ? (id) => open({ id }) : undefined}
      />
      <div className="flex flex-wrap justify-between gap-2">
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
      {editor && (
        <StudentEditor
          unit={unit}
          can={can}
          id={editor.id}
          close={(success) => {
            open(undefined);
            setSaved(success);
            if (success) void list.refetch();
          }}
        />
      )}
    </>
  );
}

function Results({
  list,
  filtered,
  edit,
}: {
  list: UseQueryResult<StudentSummaryPage>;
  filtered: boolean;
  edit?: (id: string) => void;
}) {
  return list.isPending ? (
    <p>{m.pupil_loading()}</p>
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
              {edit && (
                <Button variant="secondary" onClick={() => edit(row.id)}>
                  {m.pupil_edit_action()}
                </Button>
              )}
            </li>
          ))}
        </ul>
      </CardBody>
    </Card>
  ) : (
    <p>{filtered ? m.pupil_no_results() : m.pupil_empty()}</p>
  );
}
