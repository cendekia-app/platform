import type { DataSubjectRequest } from "@cendekia/api-client/privacy";
import { formatDate, formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";

import { closedRequests, openRequests } from "../hooks/privacy-api";
import type { Access } from "../model/access";
import { due, isNotOpen, isOpen, requestTypes, statuses, subjectKinds } from "../model/requests";
import { NewRequestSheet } from "./new-request-sheet";
import { NotOpenYet } from "./not-open-yet";
import { RequestSheet } from "./request-sheet";

type View = "open" | "completed" | "refused";
const columns: DataColumn[] = [
  { label: m.privacy_request(), main: true },
  { label: m.privacy_subject(), width: "w-28", hide: "@2xl" },
  { label: m.privacy_received(), width: "w-32", hide: "@2xl" },
  { label: m.privacy_status(), width: "w-24", hide: "@xl" },
];
const views = [
  { value: "open" as const, label: m.privacy_view_open() },
  { value: "completed" as const, label: m.privacy_status_completed() },
  { value: "refused" as const, label: m.privacy_status_refused() },
];
const empty: Record<View, () => string> = {
  open: m.privacy_none_open,
  completed: m.privacy_none_completed,
  refused: m.privacy_none_refused,
};

/** Requests about personal data, the one due first on top, so a deadline is never found by accident (UX-004). */
export function RequestsPanel({ unit, can }: { unit: string; can: Access }) {
  const cache = useQueryClient();
  const [view, setView] = useState<View>("open");
  const [pages, setPages] = useState<string[]>([]);
  const [adding, setAdding] = useState(false);
  const [opened, setOpened] = useState<string>();
  const query = useQuery({
    queryKey: ["privacy-requests", unit, view, pages.at(-1)],
    queryFn: () =>
      view === "open" ? openRequests(unit) : closedRequests(unit, view, pages.at(-1)),
    gcTime: 0,
    // Keeps the words about time left true on a screen that stays open.
    refetchInterval: 5 * 60_000,
    retry: (count, error) => !isNotOpen(error) && count < 2,
  });
  if (isNotOpen(query.error)) return <NotOpenYet />;
  const next = query.data?.nextCursor;
  const reload = () => cache.invalidateQueries({ queryKey: ["privacy-requests", unit] });
  const add = can.recordRequest && (
    <Button variant="primary" onClick={() => setAdding(true)}>
      <PlusIcon aria-hidden />
      {m.privacy_new_request()}
    </Button>
  );
  return (
    <Card>
      <Toolbar<View>
        inset
        className="border-b"
        status={{
          label: m.privacy_status(),
          value: view,
          onChange: (to) => {
            setPages([]);
            setView(to);
          },
          options: views,
        }}
        actions={add}
      />
      <ListState
        query={query}
        explain={errorMessage}
        empty={
          query.data?.items.length === 0 ? (
            <EmptyState
              title={empty[view]()}
              description={view === "open" ? m.privacy_none_open_next() : undefined}
            />
          ) : undefined
        }
      >
        {(page) => (
          <DataList
            columns={columns}
            rows={page.items.map((row) => ({
              key: row.id,
              onClick: () => setOpened(row.id),
              cells: [
                <RequestCell key="request" row={row} now={query.dataUpdatedAt} />,
                subjectKinds[row.subjectType](),
                formatDate(new Date(row.receivedAt)),
                <Badge key="status" tone={statuses[row.status].tone}>
                  {statuses[row.status].label()}
                </Badge>,
              ],
            }))}
          />
        )}
      </ListState>
      <Pager
        previous={pages.length ? () => setPages(pages.slice(0, -1)) : undefined}
        next={next ? () => setPages([...pages, next]) : undefined}
      />
      {adding && (
        <NewRequestSheet
          unit={unit}
          onClose={(saved) => {
            setAdding(false);
            if (!saved) return;
            setPages([]);
            setView("open");
            void reload();
          }}
        />
      )}
      {opened && (
        <RequestSheet
          unit={unit}
          id={opened}
          can={can}
          onMoved={() => void reload()}
          onClose={() => setOpened(undefined)}
        />
      )}
    </Card>
  );
}

function RequestCell({ row, now }: { row: DataSubjectRequest; now: number }) {
  const left = due(row.dueAt, now);
  return (
    <span className="flex min-w-0 flex-col gap-0.5">
      <span className="truncate">{requestTypes[row.type]()}</span>
      <span className="flex flex-wrap items-center gap-x-2 text-xs font-normal text-muted-foreground">
        {isOpen(row) ? (
          <time
            dateTime={row.dueAt}
            title={formatDateTime(new Date(row.dueAt))}
            className={
              left.tone === "danger"
                ? "font-medium text-destructive-ink"
                : left.tone === "warning"
                  ? "font-medium text-warning-ink"
                  : undefined
            }
          >
            {left.label}
          </time>
        ) : (
          row.closedAt && m.privacy_closed_on({ date: formatDate(new Date(row.closedAt)) })
        )}
        <span className="@xl:hidden">
          {row.status === "in_progress" && statuses.in_progress.label()}
        </span>
      </span>
    </span>
  );
}
