import { formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { BanknotesIcon } from "@heroicons/react/24/outline";
import { useMemo, useState, type ReactNode } from "react";

import { Money } from "~/components/dashboard/money";
import { Block } from "~/components/page/page";
import { useRepositories } from "~/providers/repositories";

import type { WithdrawalRequest } from "../model/withdrawal-repository";
import { DeskBadge } from "./desk-status";
import { GuardianPinDialog } from "./guardian-pin-dialog";
import { WithdrawalDetailSheet } from "./withdrawal-detail-sheet";

type Filter = "pending" | "approved" | "closed";

function inFilter(row: WithdrawalRequest, filter: Filter): boolean {
  if (filter === "pending") return row.status === "pending";
  if (filter === "approved") return row.status === "approved";
  return row.status !== "pending" && row.status !== "approved";
}

type DeskBoardProps = {
  unit: string;
  rows: WithdrawalRequest[];
  openId: string | null;
  onOpen: (id: string | null) => void;
  canApprove: boolean;
  canCancel: boolean;
  more: ReactNode;
};

/**
 * Work list of withdrawal desk requests. The only way forward is the guardian's PIN at the desk
 * (spec 0013 BR-002); the person who recorded a request cannot run the desk for it (BR-001).
 */
export function DeskBoard({
  unit,
  rows,
  openId,
  onOpen,
  canApprove,
  canCancel,
  more,
}: DeskBoardProps) {
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<Filter>("pending");
  const [pinOpen, setPinOpen] = useState(false);
  // A row just decided stays on screen with its result, even when the list no longer carries it.
  const [decided, setDecided] = useState<WithdrawalRequest | null>(null);
  const { withdrawals } = useRepositories();

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows
      .filter((row) => inFilter(row, filter))
      .filter((row) =>
        `${row.student} ${row.className ?? ""} ${row.receiptNumber ?? ""}`
          .toLowerCase()
          .includes(q),
      );
  }, [rows, filter, query]);

  const listed = rows.find((row) => row.id === openId);
  const selected = decided?.id === openId ? decided : listed;
  const headerIcon = useMemo(() => <BanknotesIcon aria-hidden />, []);

  const statusTabs = {
    value: filter,
    onChange: setFilter,
    label: m.withdrawal_filter_label(),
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
    onOpen(null);
    setDecided(null);
    setPinOpen(false);
  };

  return (
    <Block>
      <Card>
        <CardHeader icon={headerIcon} title={m.nav_withdrawals()} />
        <Toolbar
          inset
          search={query}
          onSearch={setQuery}
          placeholder={m.withdrawal_search_placeholder()}
          status={statusTabs}
        />
        <WithdrawalList rows={shown} filter={filter} onSelect={onOpen} />
        {more && <div className="flex justify-center p-3">{more}</div>}
      </Card>

      {selected && !pinOpen && (
        <WithdrawalDetailSheet
          unit={unit}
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
          demoPinHint={withdrawals.demoPinHint}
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

function WithdrawalList({
  rows,
  filter,
  onSelect,
}: {
  rows: WithdrawalRequest[];
  filter: Filter;
  onSelect: (id: string) => void;
}) {
  if (!rows.length) {
    return (
      <EmptyState
        title={filter === "pending" ? m.withdrawal_empty_pending() : m.withdrawal_empty_other()}
      />
    );
  }
  return (
    <div className="overflow-x-auto pb-2">
      <div
        aria-hidden
        className="mx-3 hidden items-center gap-3 rounded-lg bg-muted/60 px-3 py-2 text-xs font-medium text-muted-foreground @3xl:grid @3xl:grid-cols-[minmax(0,2fr)_9rem_9rem_4.5rem_8rem_8rem]"
      >
        <span>{m.withdrawal_col_student()}</span>
        <span>{m.withdrawal_col_source()}</span>
        <span>{m.withdrawal_col_requester()}</span>
        <span>{m.withdrawal_col_time()}</span>
        <span className="text-right">{m.withdrawal_col_amount()}</span>
        <span>{m.withdrawal_col_status()}</span>
      </div>
      <ul className="divide-y">
        {rows.map((row) => (
          <li key={row.id}>
            <button
              type="button"
              data-focus-key={`desk-${row.id}`}
              onClick={() => onSelect(row.id)}
              className="grid w-full grid-cols-1 gap-2 px-5 py-3.5 text-left transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus @3xl:grid-cols-[minmax(0,2fr)_9rem_9rem_4.5rem_8rem_8rem] @3xl:items-center @3xl:gap-3"
            >
              <span className="flex min-w-0 items-center gap-3">
                <Avatar name={row.student} size="md" aria-hidden />
                <span className="min-w-0">
                  <span className="block truncate font-medium text-foreground">{row.student}</span>
                  <span className="mt-0.5 flex flex-wrap items-center gap-1">
                    {row.className && <Tag>{row.className}</Tag>}
                    {row.receiptNumber && <Tag>{row.receiptNumber}</Tag>}
                  </span>
                </span>
              </span>
              <span className="text-sm text-muted-foreground">{row.sourceLabel ?? "-"}</span>
              <span className="truncate text-sm text-muted-foreground">{row.requester}</span>
              <span className="text-sm text-muted-foreground tabular">
                {formatTime(new Date(row.requestedAt))}
              </span>
              <span className="text-sm font-semibold text-foreground tabular @3xl:text-right">
                <Money value={row.amount} />
              </span>
              <span>
                <DeskBadge status={row.status} />
              </span>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
