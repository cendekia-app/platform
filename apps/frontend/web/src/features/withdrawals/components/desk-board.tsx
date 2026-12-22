import { formatDateTime, formatRupiah, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ApprovalBlock } from "@cendekia/ui/components/approval-block";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PrinterIcon, ShieldCheckIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { BanknotesIcon } from "@heroicons/react/24/outline";
import { useMemo, useState, type ReactNode } from "react";

import { Money } from "~/components/dashboard/money";
import { FlowTrail } from "~/components/flow/flow-trail";
import { MoneyResult } from "~/components/flow/money-result";
import { Block } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { useRepositories } from "~/providers/repositories";

import {
  canVerifyAtDesk,
  type WithdrawalRequest,
  type WithdrawalStatus,
} from "../model/withdrawal-repository";
import { GuardianPinDialog } from "./guardian-pin-dialog";

type Filter = "pending" | "approved" | "closed";

function inFilter(row: WithdrawalRequest, filter: Filter): boolean {
  if (filter === "pending") return row.status === "pending";
  if (filter === "approved") return row.status === "approved";
  return row.status !== "pending" && row.status !== "approved";
}

function statusMeta(status: WithdrawalStatus): { label: string; tone: BadgeTone } {
  switch (status) {
    case "pending":
      return { label: m.withdrawal_status_pending(), tone: "warning" };
    case "approved":
      return { label: m.withdrawal_status_approved(), tone: "success" };
    case "declined":
      return { label: m.withdrawal_status_declined(), tone: "danger" };
    case "expired":
      return { label: m.withdrawal_status_expired(), tone: "neutral" };
    default:
      return { label: m.withdrawal_status_cancelled(), tone: "neutral" };
  }
}

function DeskBadge({ status }: { status: WithdrawalStatus }) {
  const meta = statusMeta(status);
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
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

const focusOnMount = (node: HTMLInputElement | null) => node?.focus();

function WithdrawalDetailSheet({
  unit,
  request,
  justDecided,
  canApprove,
  canCancel,
  onClose,
  onOpenPin,
  onChanged,
}: {
  unit: string;
  request: WithdrawalRequest;
  justDecided: boolean;
  canApprove: boolean;
  canCancel: boolean;
  onClose: () => void;
  onOpenPin: () => void;
  onChanged: (request: WithdrawalRequest) => void;
}) {
  const { withdrawals } = useRepositories();
  const [cancelling, setCancelling] = useState(false);
  const [reason, setReason] = useState("");
  const [short, setShort] = useState(false);
  const [offline, setOffline] = useState(false);
  const [receiptFailed, setReceiptFailed] = useState(false);
  const write = useCashWrite<WithdrawalRequest>(unit, (done) => {
    setCancelling(false);
    onChanged(done);
  });

  const pending = request.status === "pending";
  const canRunPin = canVerifyAtDesk(request, canApprove);
  const result = justDecided && request.status === "approved";

  const receipt = async () => {
    setReceiptFailed(false);
    try {
      const url = URL.createObjectURL(await withdrawals.receipt(unit, request.id));
      const link = document.createElement("a");
      link.href = url;
      link.download = `${request.receiptNumber ?? "bukti-penarikan"}.pdf`;
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    } catch {
      setReceiptFailed(true);
    }
  };

  const cancel = () => {
    const text = reason.trim();
    setShort(text.length < 10);
    if (text.length < 10) return;
    setOffline(!navigator.onLine);
    if (!navigator.onLine) return;
    write.send((headers) => withdrawals.cancel(request.id, text, headers), request.version);
  };

  const facts = [
    ...(request.balance === null
      ? []
      : pending
        ? [
            { label: m.withdrawal_fact_balance_now(), value: formatRupiah(request.balance) },
            {
              label: m.withdrawal_fact_balance_after(),
              value: formatRupiah(request.balance - request.amount),
            },
          ]
        : [{ label: m.withdrawal_fact_balance_now(), value: formatRupiah(request.balance) }]),
    { label: m.withdrawal_fact_source(), value: request.sourceLabel ?? "-" },
    ...(pending
      ? [
          {
            label: m.withdrawal_fact_expires(),
            value: formatDateTime(new Date(request.expiresAt)),
          },
        ]
      : []),
  ];

  const trail = {
    pending: request.requestedByViewer ? m.withdrawal_next_desk() : m.withdrawal_next_desk_you(),
    approved: m.withdrawal_next_paid(),
    declined: m.withdrawal_next_declined(),
    cancelled: m.withdrawal_next_cancelled(),
    expired: m.withdrawal_next_expired(),
  }[request.status];

  const receiptButton = (
    <Button variant="primary" className="sm:ml-auto" onClick={() => void receipt()}>
      <PrinterIcon />
      {m.withdrawal_print_receipt()}
    </Button>
  );

  return (
    <Sheet open onOpenChange={(open) => !open && !write.busy && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.withdrawal_sheet_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          {result ? (
            <MoneyResult
              title={m.withdrawal_done_paid()}
              who={[request.student, request.className].filter(Boolean).join(", ")}
              amount={request.amount}
              receiptLabel={m.withdrawal_done_receipt()}
              receiptNumber={request.receiptNumber}
              next={m.withdrawal_next_paid()}
              actions={
                <>
                  <Button variant="primary" onClick={() => void receipt()}>
                    <PrinterIcon />
                    {m.withdrawal_print_receipt()}
                  </Button>
                  <Button onClick={onClose}>{m.withdrawal_done_close()}</Button>
                  {receiptFailed && <p role="alert">{m.error_unexpected()}</p>}
                </>
              }
            />
          ) : (
            <div className="@container flex flex-col gap-5">
              <DetailHeader
                visual={<Avatar name={request.student} size="lg" aria-hidden />}
                title={request.student}
                status={<DeskBadge status={request.status} />}
                facts={
                  <>
                    {request.className && (
                      <Tag>{m.withdrawal_class_tag({ classCode: request.className })}</Tag>
                    )}
                    {request.receiptNumber && <Tag>{request.receiptNumber}</Tag>}
                  </>
                }
                figureLabel={m.withdrawal_col_amount()}
                figure={<Money value={request.amount} size="lg" />}
              />
              <FactGrid items={facts} />
              {(request.note || request.cancelReason) && (
                <p className="text-sm text-muted-foreground">
                  {request.cancelReason ?? request.note}
                </p>
              )}
              <section>
                <h2 className="mb-2 text-sm font-medium">{m.withdrawal_approval_heading()}</h2>
                <ApprovalBlock
                  parties={[
                    {
                      role: m.withdrawal_party_requester(),
                      name: request.requester ?? "-",
                      // A pending request is from today, so the time is enough and leaves room for the name.
                      when: (pending ? formatTime : formatDateTime)(new Date(request.requestedAt)),
                      state: "done",
                    },
                    {
                      role: m.withdrawal_party_guardian(),
                      name: m.withdrawal_party_pin_desk(),
                      state:
                        request.status === "approved"
                          ? "done"
                          : request.status === "declined"
                            ? "rejected"
                            : "waiting",
                    },
                  ]}
                  note={
                    pending && request.requestedByViewer
                      ? m.withdrawal_same_requester_note()
                      : undefined
                  }
                />
              </section>
              <FlowTrail done={statusMeta(request.status).label} next={trail} />
              {cancelling && (
                <Field
                  label={m.withdrawal_cancel_reason()}
                  error={short ? m.withdrawal_cancel_reason_short() : undefined}
                >
                  <Input
                    ref={focusOnMount}
                    value={reason}
                    maxLength={200}
                    disabled={write.busy}
                    onChange={(event) => setReason(event.target.value)}
                  />
                </Field>
              )}
              {offline && (
                <p role="alert" className="text-sm text-destructive-ink">
                  {m.withdrawal_offline()}
                </p>
              )}
              {receiptFailed && <p role="alert">{m.error_unexpected()}</p>}
              <CashWriteState write={write} />
            </div>
          )}
        </SheetBody>
        {!result && pending && (canRunPin || canCancel) && (
          <SheetFooter>
            {cancelling ? (
              <>
                <Button variant="ghost" disabled={write.busy} onClick={() => setCancelling(false)}>
                  {m.withdrawal_keep()}
                </Button>
                <Button
                  variant="danger"
                  className="sm:ml-auto"
                  loading={write.busy && !write.retry}
                  onClick={cancel}
                >
                  {m.withdrawal_cancel_confirm()}
                </Button>
              </>
            ) : (
              <>
                {canCancel && (
                  <Button variant="danger" onClick={() => setCancelling(true)}>
                    <XMarkIcon />
                    {m.withdrawal_cancel()}
                  </Button>
                )}
                {canRunPin && (
                  <Button variant="primary" className="sm:ml-auto" onClick={onOpenPin}>
                    <ShieldCheckIcon />
                    {m.withdrawal_pin_action()}
                  </Button>
                )}
              </>
            )}
          </SheetFooter>
        )}
        {!result && request.status === "approved" && <SheetFooter>{receiptButton}</SheetFooter>}
      </SheetContent>
    </Sheet>
  );
}
