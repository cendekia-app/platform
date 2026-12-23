import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";

import { reads, supportGrants } from "../hooks/audit-api";
import { openedData, purposes, supportUntil, whoDid } from "../model/describe";
import { isNarrowed, type Filter, type Person } from "../model/filter";
import { EventCell, PersonCell, TimeCell } from "./person-cell";

const columns: DataColumn[] = [
  { label: m.audit_read_data(), main: true },
  { label: m.console_audit_actor(), width: "w-52", hide: "@2xl" },
  { label: m.console_time(), width: "w-24 @lg:w-32", strong: true },
];

export function ReadsList({
  unit,
  filter,
  people,
  canSeeGrants,
}: {
  unit: string;
  filter: Filter;
  people: readonly Person[];
  canSeeGrants: boolean;
}) {
  const [pages, setPages] = useState<string[]>([]);
  const query = useQuery({
    queryKey: ["audit-reads", unit, filter, pages.at(-1)],
    queryFn: () => reads(unit, filter, pages.at(-1)),
    gcTime: 0,
  });
  const grants = useQuery({
    queryKey: ["audit-support-grants", unit],
    queryFn: () => supportGrants(unit),
    enabled: canSeeGrants && query.data?.items.some((read) => read.purpose === "support") === true,
    gcTime: 0,
  });
  const next = query.data?.nextCursor;
  return (
    <>
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.items.length === 0 ? (
            isNarrowed(filter) ? (
              <EmptyState title={m.audit_no_match()} description={m.audit_no_match_next()} />
            ) : (
              <EmptyState title={m.audit_reads_none()} description={m.audit_reads_none_next()} />
            )
          ) : undefined
        }
      >
        {(page) => (
          <DataList
            columns={columns}
            rows={page.items.map((read) => {
              const who = whoDid(read, people);
              const until = supportUntil(read, grants.data ?? []);
              const facts = [
                purposes[read.purpose](),
                read.targetCount > 1 && m.audit_read_count({ count: read.targetCount }),
                until && m.audit_support_until({ time: formatDateTime(until) }),
              ];
              return {
                key: read.id,
                tone: read.purpose === "support" ? "warning" : undefined,
                cells: [
                  <EventCell
                    key="data"
                    title={openedData(read)}
                    name={who.name}
                    note={facts.filter(Boolean).join(" · ")}
                  />,
                  <PersonCell key="who" {...who} />,
                  <TimeCell key="at" at={read.occurredAt} />,
                ],
              };
            })}
          />
        )}
      </ListState>
      <Pager
        previous={pages.length ? () => setPages(pages.slice(0, -1)) : undefined}
        next={next ? () => setPages([...pages, next]) : undefined}
      />
    </>
  );
}
