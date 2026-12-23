import type { AuditEntry } from "@cendekia/api-client/audit";
import { actionName } from "@cendekia/i18n/audit";
import { m } from "@cendekia/i18n/messages";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";

import { changes } from "../hooks/audit-api";
import { changeSummary, whoDid, type PolicyWords } from "../model/describe";
import { isNarrowed, type Filter, type Person } from "../model/filter";
import { EntrySheet } from "./entry-sheet";
import { EventCell, PersonCell, TimeCell } from "./person-cell";

const columns: DataColumn[] = [
  { label: m.audit_filter_action(), main: true },
  { label: m.console_audit_actor(), width: "w-52", hide: "@2xl" },
  { label: m.console_time(), width: "w-24 @lg:w-32", strong: true },
];

export function ChangesList({
  unit,
  filter,
  people,
  policy,
  onRecord,
}: {
  unit: string;
  filter: Filter;
  people: readonly Person[];
  policy: PolicyWords;
  onRecord: (id: string) => void;
}) {
  const [pages, setPages] = useState<string[]>([]);
  const [open, setOpen] = useState<AuditEntry>();
  const query = useQuery({
    queryKey: ["audit-changes", unit, filter, pages.at(-1)],
    queryFn: () => changes(unit, filter, pages.at(-1)),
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
              <EmptyState title={m.audit_none()} description={m.audit_none_next()} />
            )
          ) : undefined
        }
      >
        {(page) => (
          <DataList
            columns={columns}
            rows={page.items.map((entry) => {
              const who = whoDid(entry, people);
              return {
                key: entry.id,
                onClick: () => setOpen(entry),
                cells: [
                  <EventCell
                    key="event"
                    title={actionName(entry.action)}
                    name={who.name}
                    note={changeSummary(entry, policy)}
                  />,
                  <PersonCell key="who" {...who} />,
                  <TimeCell key="at" at={entry.occurredAt} />,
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
      {open && (
        <EntrySheet
          entry={open}
          who={whoDid(open, people)}
          policy={policy}
          onRecord={filter.record ? undefined : onRecord}
          onClose={() => setOpen(undefined)}
        />
      )}
    </>
  );
}
