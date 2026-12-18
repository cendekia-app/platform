import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ApprovalBlock } from "@cendekia/ui/components/approval-block";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { EmptyState } from "@cendekia/ui/components/empty-state";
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
import { CheckIcon, PrinterIcon, ShieldCheckIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { BanknotesIcon } from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Money } from "~/components/dashboard/money";
import { Block } from "~/components/page/page";

import {
  balanceAfterWithdrawal,
  canVerifyAtDesk,
  type CashSource,
  type PinVerificationResult,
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

function sourceLabel(source: CashSource): string {
  return source === "drawer" ? m.withdrawal_source_drawer() : m.withdrawal_source_safe();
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
  rows: WithdrawalRequest[];
  viewerName: string | null;
  canApprove: boolean;
  canCancel: boolean;
  maxPinAttempts: number;
  demoPinHint?: string;
  onCancel: (id: string) => void;
  onRestore: (id: string) => void;
  onVerifyPin: (id: string, pin: string) => PinVerificationResult;
  onDecline: (id: string) => void;
};

/**
 * Work list of withdrawal desk requests. The only way forward is the guardian's PIN at the desk
 * (spec 0013 BR-002); the person who recorded a request cannot run the desk for it (BR-001).
 */
export function DeskBoard({
  rows,
  viewerName,
  canApprove,
  canCancel,
  maxPinAttempts,
  demoPinHint,
  onCancel,
  onRestore,
  onVerifyPin,
  onDecline,
}: DeskBoardProps) {
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<Filter>("pending");
  const [openId, setOpenId] = useState<string | null>(null);
  const [pinOpen, setPinOpen] = useState(false);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows
      .filter((row) => inFilter(row, filter))
      .filter((row) => `${row.student} ${row.classCode} ${row.id}`.toLowerCase().includes(q));
  }, [rows, filter, query]);

  const selected = rows.find((row) => row.id === openId);
  const headerIcon = useMemo(() => <BanknotesIcon aria-hidden />, []);

  const statusTabs = useMemo(
    () => ({
      value: filter,
      onChange: setFilter,
      label: m.withdrawal_filter_label(),
      options: [
        {
          value: "pending" as const,
          label: m.withdrawal_filter_pending(),
          count: rows.filter((row) => inFilter(row, "pending")).length,
        },
        {
          value: "approved" as const,
          label: m.withdrawal_filter_approved(),
          count: rows.filter((row) => inFilter(row, "approved")).length,
        },
        {
          value: "closed" as const,
          label: m.withdrawal_filter_closed(),
          count: rows.filter((row) => inFilter(row, "closed")).length,
        },
      ],
    }),
    [filter, rows],
  );

  const handleCancel = (request: WithdrawalRequest) => {
    onCancel(request.id);
    setOpenId(null);
    toast(m.withdrawal_toast_cancelled(), {
      description: request.student,
      action: { label: m.withdrawal_toast_undo(), onClick: () => onRestore(request.id) },
      duration: 8000,
    });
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
        <WithdrawalList rows={shown} filter={filter} onSelect={setOpenId} />
      </Card>

      {selected && (
        <WithdrawalDetailSheet
          request={selected}
          viewerName={viewerName}
          canApprove={canApprove}
          canCancel={canCancel}
          onClose={() => setOpenId(null)}
          onCancel={() => handleCancel(selected)}
          onOpenPin={() => setPinOpen(true)}
        />
      )}

      {selected && (
        <GuardianPinDialog
          key={selected.id}
          request={selected}
          open={pinOpen}
          maxAttempts={maxPinAttempts}
          demoPinHint={demoPinHint}
          onOpenChange={setPinOpen}
          onVerify={(pin) => onVerifyPin(selected.id, pin)}
          onApproved={(approved) => {
            toast.success(m.withdrawal_toast_approved(), {
              description: `${approved.student}, ${formatRupiah(approved.amount)}`,
            });
          }}
          onDeclined={(declined) => {
            onDecline(declined.id);
            toast(m.withdrawal_toast_declined(), { description: declined.student });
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
        className="mx-3 hidden items-center gap-3 rounded-lg bg-muted/60 px-3 py-2 text-xs font-medium text-muted-foreground @3xl:grid @3xl:grid-cols-[minmax(0,2fr)_8rem_8.5rem_4.5rem_8rem_10.5rem]"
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
              className="grid w-full grid-cols-1 gap-2 px-5 py-3.5 text-left transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus @3xl:grid-cols-[minmax(0,2fr)_8rem_8.5rem_4.5rem_8rem_10.5rem] @3xl:items-center @3xl:gap-3"
            >
              <span className="flex min-w-0 items-center gap-3">
                <Avatar name={row.student} size="md" aria-hidden />
                <span className="min-w-0">
                  <span className="block truncate font-medium text-foreground">{row.student}</span>
                  <span className="mt-0.5 flex flex-wrap items-center gap-1">
                    <Tag>{row.classCode}</Tag>
                    <Tag>{row.id}</Tag>
                  </span>
                </span>
              </span>
              <span className="text-sm text-muted-foreground">{sourceLabel(row.from)}</span>
              <span className="truncate text-sm text-muted-foreground">{row.requester}</span>
              <span className="text-sm text-muted-foreground tabular">{row.at}</span>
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

function WithdrawalDetailSheet({
  request,
  viewerName,
  canApprove,
  canCancel,
  onClose,
  onCancel,
  onOpenPin,
}: {
  request: WithdrawalRequest;
  viewerName: string | null;
  canApprove: boolean;
  canCancel: boolean;
  onClose: () => void;
  onCancel: () => void;
  onOpenPin: () => void;
}) {
  const isSameRequester = request.status === "pending" && viewerName === request.requester;
  const canRunPin = canVerifyAtDesk(request, viewerName, canApprove);
  const remaining = balanceAfterWithdrawal(request);

  const facts = [
    { label: m.withdrawal_fact_balance_now(), value: formatRupiah(request.balance) },
    { label: m.withdrawal_fact_balance_after(), value: formatRupiah(remaining) },
    { label: m.withdrawal_fact_source(), value: sourceLabel(request.from) },
    { label: m.withdrawal_fact_expires(), value: request.expires },
  ];

  const guardianState =
    request.status === "approved"
      ? ("done" as const)
      : request.status === "declined"
        ? ("rejected" as const)
        : ("waiting" as const);

  const visual = useMemo(
    () => <Avatar name={request.student} size="lg" aria-hidden />,
    [request.student],
  );
  const statusNode = useMemo(() => <DeskBadge status={request.status} />, [request.status]);
  const figureNode = useMemo(() => <Money value={request.amount} size="lg" />, [request.amount]);
  const factTags = useMemo(
    () => (
      <>
        <Tag>{m.withdrawal_class_tag({ classCode: request.classCode })}</Tag>
        <Tag>{request.id}</Tag>
      </>
    ),
    [request.classCode, request.id],
  );

  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.withdrawal_sheet_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="@container flex flex-col gap-5">
            <DetailHeader
              visual={visual}
              title={request.student}
              status={statusNode}
              facts={factTags}
              figureLabel={m.withdrawal_col_amount()}
              figure={figureNode}
            />
            <FactGrid items={facts} />
            <section>
              <h2 className="mb-2 text-sm font-medium">{m.withdrawal_approval_heading()}</h2>
              <ApprovalBlock
                parties={[
                  {
                    role: m.withdrawal_party_requester(),
                    name: request.requester,
                    when: request.at,
                    state: "done",
                  },
                  {
                    role: m.withdrawal_party_guardian(),
                    name: request.guardian,
                    state: guardianState,
                    when: request.status === "pending" ? m.withdrawal_party_pin_desk() : undefined,
                  },
                ]}
                note={isSameRequester ? m.withdrawal_same_requester_note() : undefined}
              />
            </section>
            {request.status === "approved" && (
              <ReceiptPreview request={request} remaining={remaining} />
            )}
          </div>
        </SheetBody>
        <WithdrawalSheetFooter
          status={request.status}
          canCancel={canCancel}
          canRunPin={canRunPin}
          onCancel={onCancel}
          onOpenPin={onOpenPin}
        />
      </SheetContent>
    </Sheet>
  );
}

function WithdrawalSheetFooter({
  status,
  canCancel,
  canRunPin,
  onCancel,
  onOpenPin,
}: {
  status: WithdrawalStatus;
  canCancel: boolean;
  canRunPin: boolean;
  onCancel: () => void;
  onOpenPin: () => void;
}) {
  if (status === "pending") {
    return (
      <SheetFooter>
        {canCancel && (
          <Button variant="danger" onClick={onCancel}>
            <XMarkIcon />
            {m.withdrawal_cancel()}
          </Button>
        )}
        <Button variant="primary" className="sm:ml-auto" disabled={!canRunPin} onClick={onOpenPin}>
          <ShieldCheckIcon />
          {m.withdrawal_pin_action()}
        </Button>
      </SheetFooter>
    );
  }
  if (status === "approved") {
    return (
      <SheetFooter>
        <span className="flex items-center gap-1.5 text-sm text-muted-foreground">
          <CheckIcon className="size-4 text-success" aria-hidden />
          {m.withdrawal_balance_updated()}
        </span>
        <Button className="sm:ml-auto" onClick={() => window.print()}>
          <PrinterIcon />
          {m.withdrawal_print_receipt()}
        </Button>
      </SheetFooter>
    );
  }
  return null;
}

function ReceiptPreview({ request, remaining }: { request: WithdrawalRequest; remaining: number }) {
  return (
    <section
      aria-label={m.withdrawal_receipt_heading()}
      className="rounded-lg border border-dashed bg-subtle p-4 text-sm"
    >
      <div className="mb-3 flex items-center justify-between gap-2">
        <h2 className="font-medium text-foreground">{m.withdrawal_receipt_heading()}</h2>
        <Tag>{request.id}</Tag>
      </div>
      <dl className="flex flex-col gap-2">
        <div className="flex items-baseline justify-between gap-4">
          <dt className="text-muted-foreground">{m.withdrawal_receipt_number()}</dt>
          <dd className="font-medium tabular">{request.id}</dd>
        </div>
        <div className="flex items-baseline justify-between gap-4">
          <dt className="text-muted-foreground">{m.withdrawal_receipt_cash()}</dt>
          <dd className="font-semibold tabular">{formatRupiah(request.amount)}</dd>
        </div>
        <div className="flex items-baseline justify-between gap-4">
          <dt className="text-muted-foreground">{m.withdrawal_receipt_remaining()}</dt>
          <dd className="font-medium tabular">{formatRupiah(remaining)}</dd>
        </div>
      </dl>
    </section>
  );
}
