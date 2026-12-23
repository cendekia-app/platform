import type { GuardianSummaryPage } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody } from "@cendekia/ui/components/card";
import { Input } from "@cendekia/ui/components/input";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";

import { guardians } from "../hooks/guardian-api";
import { guardianProblem, pinLabel, type GuardianAccess } from "../model/guardian";
import { GuardianDetail } from "./guardian-detail";
import { focus, Waiting } from "./waiting";

export function GuardiansPage({ unit, can }: { unit: string | null; can: GuardianAccess }) {
  return (
    <Page>
      <PageHeader title={m.family_title()} />
      <Block className="flex flex-col gap-4">
        {!unit ? (
          <PageMessage>{m.family_choose()}</PageMessage>
        ) : can.list ? (
          <Directory unit={unit} can={can} />
        ) : (
          <PageMessage>{m.family_denied()}</PageMessage>
        )}
      </Block>
    </Page>
  );
}

function Directory({ unit, can }: { unit: string; can: GuardianAccess }) {
  const [search, setSearch] = useState("");
  const [query, setQuery] = useState("");
  const [pages, setPages] = useState<string[]>([]);
  const [token, setToken] = useState(() => crypto.randomUUID());
  const [viewing, view] = useState<string>();
  const [last, setLast] = useState<string>();
  // Neither search terms nor name-bearing cursors belong in query keys or navigation.
  const list = useQuery({
    queryKey: ["guardian-page", unit, token],
    queryFn: () => guardians(unit, query, pages.at(-1)),
    enabled: !viewing,
    gcTime: 0,
  });
  function load(next: string[], term = query) {
    setPages(next);
    setQuery(term);
    setToken(crypto.randomUUID());
  }
  if (viewing)
    return (
      <GuardianDetail
        unit={unit}
        id={viewing}
        can={can}
        back={() => {
          setLast(viewing);
          view(undefined);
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
          {m.family_search()}
          <Input
            type="search"
            value={search}
            minLength={2}
            maxLength={100}
            onChange={(e) => setSearch(e.target.value)}
          />
        </label>
        <Button type="submit" disabled={search.trim().length === 1}>
          {m.pupil_find()}
        </Button>
        {query && (
          <Button
            onClick={() => {
              setSearch("");
              load([], "");
            }}
          >
            {m.pupil_reset()}
          </Button>
        )}
      </form>
      <Results list={list} filtered={!!query} last={last} open={can.read ? view : undefined} />
      <div className="flex flex-wrap justify-between gap-2 empty:hidden">
        {!!pages.length && (
          <Button onClick={() => load(pages.slice(0, -1))}>{m.pupil_prev()}</Button>
        )}
        {next && <Button onClick={() => load([...pages, next])}>{m.pupil_next()}</Button>}
      </div>
    </>
  );
}

function Results({
  list,
  filtered,
  last,
  open,
}: {
  list: UseQueryResult<GuardianSummaryPage>;
  filtered: boolean;
  /** The guardian just viewed; focus returns to that row. */
  last?: string;
  open?: (id: string) => void;
}) {
  if (!list.data) return <Waiting query={list} explain={guardianProblem} />;
  if (!list.data.items.length)
    return <PageMessage>{filtered ? m.family_no_results() : m.family_empty()}</PageMessage>;
  return (
    <Card>
      <CardBody>
        <ul className="divide-y">
          {list.data.items.map((row) => (
            <li key={row.id} className="flex flex-wrap items-center justify-between gap-2 py-3">
              <div className="min-w-0 wrap-anywhere">
                <h2 className="font-semibold">{row.fullName}</h2>
                <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
                  {m.family_child_count({ count: row.linkedStudentCount })}
                  <Badge tone={row.pinStatus === "locked" ? "warning" : "neutral"}>
                    {pinLabel[row.pinStatus]()}
                  </Badge>
                </p>
              </div>
              {open && (
                <Button
                  ref={row.id === last ? focus : undefined}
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
  );
}
