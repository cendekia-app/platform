import { formatDateTime, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Block } from "@cendekia/ui/components/page";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState, type ReactNode } from "react";

import { Money } from "~/components/dashboard/money";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { deskCopy } from "./desk-copy";
import { DeskDetailSheet } from "./desk-detail-sheet";
import type { DeskKind, DeskPort, DeskRequest } from "./desk-request";
import { DeskBadge } from "./desk-status";
import { GuardianPinDialog } from "./guardian-pin-dialog";

type Filter = "pending" | "approved" | "closed";

function inFilter(row: DeskRequest, filter: Filter): boolean {
  if (filter === "pending") return row.status === "pending";
  if (filter === "approved") return row.status === "approved";
  return row.status !== "pending" && row.status !== "approved";
}

type DeskBoardProps = {
  unit: string;
  kind: DeskKind;
  port: DeskPort;
  rows: DeskRequest[];
  openId: string | null;
  openedFallback?: DeskRequest | null;
  onOpen: (id: string | null) => void;
  canApprove: boolean;
  canCancel: boolean;
  more: ReactNode;
};

/**
 * Work list of one kind of desk request. The only way forward is the guardian's PIN at the desk
 * (spec 0013 BR-002); the person who recorded a request cannot run the desk for it (BR-001).
 */
export function DeskBoard({
  unit,
  kind,
  port,
  rows,
  openId,
  openedFallback,
  onOpen,
  canApprove,
  canCancel,
  more,
}: DeskBoardProps) {
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<Filter>("pending");
  const [pinOpen, setPinOpen] = useState(false);
  // A row just decided stays on screen with its result, even when the list no longer carries it.
  const [decided, setDecided] = useState<DeskRequest | null>(null);
  const words = deskCopy(kind);
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows
      .filter((row) => inFilter(row, filter))
      .filter((row) =>
        `${row.student} ${row.className ?? ""} ${row.purpose ?? ""} ${row.receiptNumber ?? ""}`
          .toLowerCase()
          .includes(q),
      );
  }, [rows, filter, query]);

  const listed = rows.find((row) => row.id === openId);
  const fallback = openedFallback?.id === openId ? openedFallback : undefined;
  const selected = decided?.id === openId ? decided : (listed ?? fallback);

  const statusTabs = {
    value: filter,
    onChange: setFilter,
    label: words.filter(),
    options: (
      [
        ["pending", m.withdrawal_filter_pending()],
        ["approved", m.withdrawal_filter_approved()],
        ["closed", m.withdrawal_filter_closed()],
      ] as const
    ).map(([value, label]) => ({
      value,
      label,
      count: rows.filter((row) => inFilter(row, value)).length,
    })),
  };

  const close = () => {
    const returnId = openId;
    onOpen(null);
    setDecided(null);
    setPinOpen(false);
    if (returnId) {
      queueMicrotask(() => {
        document.querySelector<HTMLElement>(`[data-focus-key="desk-${returnId}"]`)?.focus();
      });
    }
  };

  return (
    <Block>
      <Card className="@container">
        <Toolbar
          inset
          search={query}
          onSearch={setQuery}
          placeholder={words.search()}
          status={statusTabs}
        />
        <DeskList
          kind={kind}
          rows={shown}
          timeZone={timeZone}
          filter={filter}
          searching={query.trim().length > 0}
          onClearSearch={() => setQuery("")}
          onSelect={onOpen}
        />
        {more && <div className="flex justify-center p-3">{more}</div>}
      </Card>

      {selected && !pinOpen && (
        <DeskDetailSheet
          unit={unit}
          port={port}
          request={selected}
          justDecided={decided?.id === selected.id}
          canApprove={canApprove}
          canCancel={canCancel}
          onClose={close}
          onOpenPin={() => setPinOpen(true)}
          onChanged={setDecided}
        />
      )}

      {selected && pinOpen && (
        <GuardianPinDialog
          key={selected.id}
          unit={unit}
          request={selected}
          port={port}
          onClose={() => setPinOpen(false)}
          onDecided={(done) => {
            setDecided(done);
            setPinOpen(false);
          }}
        />
      )}
    </Block>
  );
}

function DeskList({
  kind,
  rows,
  timeZone,
  filter,
  searching,
  onClearSearch,
  onSelect,
}: {
  kind: DeskKind;
  rows: DeskRequest[];
  timeZone: TimeZone;
  filter: Filter;
  searching: boolean;
  onClearSearch: () => void;
  onSelect: (id: string) => void;
}) {
  const clearAction = useMemo(
    () =>
      searching ? (
        <Button onClick={onClearSearch}>{m.withdrawal_clear_search()}</Button>
      ) : undefined,
    [searching, onClearSearch],
  );
  if (!rows.length) {
    return (
      <EmptyState
        title={filter === "pending" ? m.withdrawal_empty_pending() : m.withdrawal_empty_other()}
        action={clearAction}
      />
    );
  }
  return (
    <div className="overflow-x-auto pb-2">
      <div
        aria-hidden
        className="mx-1 grid grid-cols-[minmax(0,1fr)_auto] items-center gap-3 rounded-lg bg-muted/60 px-3 py-2 text-xs font-medium text-muted-foreground @4xl:mx-2 @4xl:grid-cols-[minmax(0,2fr)_9rem_9rem_6rem_7.5rem_9.5rem]"
      >
        <span>{m.withdrawal_col_student()}</span>
        <span className="hidden @4xl:block">{deskCopy(kind).detail()}</span>
        <span className="hidden @4xl:block">{m.withdrawal_col_requester()}</span>
        <span className="hidden @4xl:block">{m.withdrawal_col_time()}</span>
        <span className="text-right">{m.withdrawal_col_amount()}</span>
        <span className="hidden @4xl:block">{m.withdrawal_col_status()}</span>
      </div>
      <ul className="divide-y">
        {rows.map((row) => (
          <li key={row.id}>
            <button
              type="button"
              data-focus-key={`desk-${row.id}`}
              onClick={() => onSelect(row.id)}
              className="grid w-full grid-cols-[minmax(0,1fr)_auto] items-center gap-3 px-4 py-3.5 text-left transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus @4xl:grid-cols-[minmax(0,2fr)_9rem_9rem_6rem_7.5rem_9.5rem] @4xl:px-5"
            >
              <span className="flex min-w-0 items-center gap-3">
                <Avatar name={row.student} size="md" aria-hidden />
                <span className="min-w-0">
                  <span className="line-clamp-2 font-medium text-foreground @4xl:line-clamp-1 @4xl:truncate">
                    {row.student}
                  </span>
                  <span className="mt-0.5 flex flex-wrap items-center gap-1">
                    {row.className && <Tag>{row.className}</Tag>}
                    {row.purpose && <Tag className="@4xl:hidden">{row.purpose}</Tag>}
                    {row.receiptNumber && (
                      <Tag className="hidden @xs:inline-flex">{row.receiptNumber}</Tag>
                    )}
                  </span>
                </span>
              </span>
              <span className="hidden truncate text-sm text-muted-foreground @4xl:block">
                {row.purpose ?? row.sourceLabel ?? "-"}
              </span>
              <span className="hidden truncate text-sm text-muted-foreground @4xl:block">
                {row.requester ?? "-"}
              </span>
              <span className="hidden text-sm text-muted-foreground tabular @4xl:block">
                {formatDateTime(new Date(row.requestedAt), { timeZone })}
              </span>
              <span className="flex flex-col items-end gap-1 @4xl:block @4xl:text-right">
                <span className="text-sm font-semibold text-foreground tabular">
                  <Money value={row.amount} />
                </span>
                {/* On a phone the open tab already says "waiting"; the room goes to the name. */}
                {filter !== "pending" && (
                  <span className="@4xl:hidden">
                    <DeskBadge status={row.status} />
                  </span>
                )}
              </span>
              <span className="hidden @4xl:block">
                <DeskBadge status={row.status} />
              </span>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
