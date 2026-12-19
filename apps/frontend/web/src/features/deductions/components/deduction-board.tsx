import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ApprovalBlock } from "@cendekia/ui/components/approval-block";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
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
import { Tag, Facts } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { CheckIcon, PrinterIcon, ShieldCheckIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";
import { createPortal } from "react-dom";
import { toast } from "sonner";

import { Money } from "~/components/dashboard/money";
import { Block } from "~/components/page/page";

import {
  canApproveDeductionAtDesk,
  type Decision,
  type DeductionPinResult,
  type DeductionRequest,
  type DeductionStatus,
} from "../model/deduction-repository";
import { DeductionPinDialog } from "./deduction-pin-dialog";

type Filter = "pending" | "approved" | "closed";

function matchesFilter(row: DeductionRequest, filter: Filter): boolean {
  if (filter === "pending") return row.status === "pending";
  if (filter === "approved") return row.status === "approved";
  return row.status !== "pending" && row.status !== "approved";
}

function deductionStatusMeta(status: DeductionStatus): { label: string; tone: BadgeTone } {
  if (status === "pending") return { label: m.deduction_status_pending(), tone: "warning" };
  if (status === "approved") return { label: m.deduction_status_approved(), tone: "success" };
  if (status === "declined") return { label: m.deduction_status_declined(), tone: "danger" };
  if (status === "expired") return { label: m.deduction_status_expired(), tone: "neutral" };
  return { label: m.deduction_status_cancelled(), tone: "neutral" };
}

function DeductionBadge({ status }: { status: DeductionStatus }) {
  const meta = deductionStatusMeta(status);
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}

type Props = {
  rows: DeductionRequest[];
  viewerName: string | null;
  canApprove: boolean;
  canCancel: boolean;
  maxPinAttempts: number;
  demoPinHint?: string;
  onCancel: (id: string, reason: string) => void;
  onRestore: (id: string) => void;
  onVerifyPin: (id: string, pin: string, decision: Decision) => DeductionPinResult;
  attemptsLeft: (id: string) => number;
};

export function DeductionBoard({
  rows,
  viewerName,
  canApprove,
  canCancel,
  maxPinAttempts,
  demoPinHint,
  onCancel,
  onRestore,
  onVerifyPin,
  attemptsLeft,
}: Props) {
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<Filter>("pending");
  const [openId, setOpenId] = useState<string | null>(null);
  const [pinOpen, setPinOpen] = useState(false);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return rows
      .filter((row) => matchesFilter(row, filter))
      .filter((row) =>
        `${row.student} ${row.classCode} ${row.purpose} ${row.id}`.toLowerCase().includes(q),
      );
  }, [rows, filter, query]);

  const selected = rows.find((row) => row.id === openId);

  const pendingCount = rows.filter((row) => matchesFilter(row, "pending")).length;
  const approvedCount = rows.filter((row) => matchesFilter(row, "approved")).length;
  const closedCount = rows.filter((row) => matchesFilter(row, "closed")).length;

  const status = {
    label: m.deduction_filter_label(),
    value: filter,
    onChange: setFilter,
    options: [
      { value: "pending" as const, label: m.deduction_filter_pending(), count: pendingCount },
      { value: "approved" as const, label: m.deduction_filter_approved(), count: approvedCount },
      { value: "closed" as const, label: m.deduction_filter_closed(), count: closedCount },
    ],
  };
  const handleCancel = (request: DeductionRequest, reason: string) => {
    onCancel(request.id, reason);
    setOpenId(null);
    toast(m.deduction_toast_cancelled(), {
      description: request.student,
      action: { label: m.deduction_toast_undo(), onClick: () => onRestore(request.id) },
      duration: 8000,
    });
  };

  return (
    <Block>
      <Card>
        <Toolbar
          className="[&_[role=tablist]]:order-2 [&_[role=tablist]]:max-w-full [&_[role=tablist]]:overflow-x-auto @3xl:[&_[role=tablist]]:order-none"
          inset
          search={query}
          onSearch={setQuery}
          placeholder={m.deduction_search_placeholder()}
          status={status}
        />
        <DeductionList rows={shown} filter={filter} onSelect={setOpenId} />
      </Card>

      {selected && (
        <DeductionDetailSheet
          request={selected}
          viewerName={viewerName}
          canApprove={canApprove}
          canCancel={canCancel}
          onClose={() => setOpenId(null)}
          onCancel={(reason) => handleCancel(selected, reason)}
          onOpenPin={() => setPinOpen(true)}
        />
      )}

      {selected && (
        <DeductionPinDialog
          key={selected.id}
          initialAttempts={attemptsLeft(selected.id)}
          request={selected}
          open={pinOpen}
          maxAttempts={maxPinAttempts}
          demoPinHint={demoPinHint}
          onOpenChange={setPinOpen}
          onVerify={(pin, decision) => onVerifyPin(selected.id, pin, decision)}
          onApproved={(approved) => {
            toast.success(m.deduction_toast_approved(), {
              description: `${approved.student}, ${formatRupiah(approved.amount)}`,
            });
          }}
          onDeclined={(declined) => {
            toast(m.deduction_toast_declined(), { description: declined.student });
          }}
        />
      )}
    </Block>
  );
}

function DeductionList({
  rows,
  filter,
  onSelect,
}: {
  rows: DeductionRequest[];
  filter: Filter;
  onSelect: (id: string) => void;
}) {
  if (!rows.length) {
    return (
      <EmptyState
        title={filter === "pending" ? m.deduction_empty_pending() : m.deduction_empty_other()}
      />
    );
  }
  return (
    <div className="border-t">
      <div
        aria-hidden
        className="grid grid-cols-[1fr_auto] items-center gap-3 border-b bg-subtle px-4 py-2 text-xs font-medium text-muted-foreground @3xl:grid @3xl:grid-cols-[minmax(0,2fr)_11rem_8.5rem_4.5rem_7.5rem_10rem]"
      >
        <span>{m.deduction_col_student()}</span>
        <span className="hidden @3xl:block">{m.deduction_col_purpose()}</span>
        <span className="hidden @3xl:block">{m.deduction_col_requester()}</span>
        <span className="hidden @3xl:block">{m.deduction_col_time()}</span>
        <span className="text-right">{m.deduction_col_amount()}</span>
        <span className="hidden @3xl:block">{m.deduction_col_status()}</span>
      </div>
      <ul className="divide-y">
        {rows.map((row) => (
          <li key={row.id}>
            <button
              type="button"
              onClick={() => onSelect(row.id)}
              className="grid w-full grid-cols-[minmax(0,1fr)_auto] items-center gap-2 px-4 py-3 text-left transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus @3xl:grid-cols-[minmax(0,2fr)_11rem_8.5rem_4.5rem_7.5rem_10rem] @3xl:items-center @3xl:gap-3"
            >
              <span className="flex min-w-0 items-center gap-3">
                <Avatar name={row.student} size="md" aria-hidden />
                <span className="min-w-0">
                  <span className="block truncate font-medium text-foreground">{row.student}</span>
                  <span className="mt-0.5 flex flex-wrap items-center gap-1.5">
                    <Tag>{row.classCode}</Tag>
                    <span className="text-xs text-muted-foreground tabular">{row.id}</span>
                  </span>
                </span>
              </span>
              <span className="hidden truncate text-sm text-muted-foreground @3xl:block">
                {row.purpose}
              </span>
              <span className="hidden truncate text-sm text-muted-foreground @3xl:block">
                {row.requester}
              </span>
              <span className="hidden text-sm text-muted-foreground tabular @3xl:block">
                {row.at}
              </span>
              <span className="text-sm font-semibold text-foreground tabular @3xl:text-right">
                <Money value={row.amount} />
              </span>
              <span className="hidden @3xl:block">
                <DeductionBadge status={row.status} />
              </span>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}

function DeductionDetailSheet({
  request,
  viewerName,
  canApprove,
  canCancel,
  onClose,
  onCancel,
  onOpenPin,
}: {
  request: DeductionRequest;
  viewerName: string | null;
  canApprove: boolean;
  canCancel: boolean;
  onClose: () => void;
  onCancel: (reason: string) => void;
  onOpenPin: () => void;
}) {
  const isSameRequester = request.status === "pending" && viewerName === request.requester;
  const canRunPin = canApproveDeductionAtDesk(request, viewerName, canApprove);

  const visual = useMemo(
    () => <Avatar name={request.student} size="lg" aria-hidden />,
    [request.student],
  );
  const figure = useMemo(() => <Money value={request.amount} size="lg" />, [request.amount]);
  const statusBadge = useMemo(() => <DeductionBadge status={request.status} />, [request.status]);
  const headerFacts = useMemo(
    () => <Facts>{[m.deduction_class_tag({ classCode: request.classCode }), request.id]}</Facts>,
    [request.classCode, request.id],
  );

  const facts = [
    { label: m.deduction_fact_balance_now(), value: <Money value={request.balance} /> },
    {
      label: m.deduction_fact_balance_after(),
      value: <Money value={request.balance - request.amount} />,
    },
    { label: m.deduction_fact_purpose(), value: request.purpose },
    { label: m.deduction_fact_expires(), value: request.expires },
  ];

  const guardianState =
    request.status === "approved"
      ? ("done" as const)
      : request.status === "declined"
        ? ("rejected" as const)
        : ("waiting" as const);

  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.deduction_sheet_title()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="@container flex flex-col gap-5">
            <DetailHeader
              visual={visual}
              title={request.student}
              status={statusBadge}
              facts={headerFacts}
              figureLabel={m.deduction_col_amount()}
              figure={figure}
            />
            <FactGrid items={facts} />
            <section>
              <h2 className="mb-2 text-sm font-medium">{m.deduction_approval_heading()}</h2>
              <ApprovalBlock
                parties={[
                  {
                    role: m.deduction_party_requester(),
                    name: request.requester,
                    when: request.at,
                    state: "done",
                  },
                  {
                    role: m.deduction_party_guardian(),
                    name: request.guardian,
                    state: guardianState,
                    when: request.status === "pending" ? m.deduction_party_pin_desk() : undefined,
                  },
                ]}
                note={isSameRequester ? m.deduction_same_requester_note() : undefined}
              />
            </section>
          </div>
        </SheetBody>
        <DetailSheetFooter
          request={request}
          canCancel={canCancel}
          canRunPin={canRunPin}
          onCancel={onCancel}
          onOpenPin={onOpenPin}
        />
      </SheetContent>
    </Sheet>
  );
}

function DetailSheetFooter({
  request,
  canCancel,
  canRunPin,
  onCancel,
  onOpenPin,
}: {
  request: DeductionRequest;
  canCancel: boolean;
  canRunPin: boolean;
  onCancel: (reason: string) => void;
  onOpenPin: () => void;
}) {
  const { status } = request;
  const [reason, setReason] = useState<string | null>(null);
  if (status === "pending" && canCancel && reason !== null) {
    return (
      <SheetFooter>
        <Field label={m.deduction_cancel_reason()}>
          <Input required value={reason} onChange={(event) => setReason(event.target.value)} />
        </Field>
        <Button variant="ghost" onClick={() => setReason(null)}>
          {m.deduction_pin_back()}
        </Button>
        <Button variant="danger" disabled={!reason.trim()} onClick={() => onCancel(reason.trim())}>
          {m.deduction_cancel()}
        </Button>
      </SheetFooter>
    );
  }
  if (status === "pending") {
    return (
      <SheetFooter>
        {canCancel && (
          <Button variant="danger" onClick={() => setReason("")}>
            <XMarkIcon />
            {m.deduction_cancel()}
          </Button>
        )}
        <Button variant="primary" className="sm:ml-auto" disabled={!canRunPin} onClick={onOpenPin}>
          <ShieldCheckIcon />
          {m.deduction_pin_action()}
        </Button>
      </SheetFooter>
    );
  }
  if (status === "approved") {
    return (
      <SheetFooter>
        <span className="flex items-center gap-1.5 text-sm text-muted-foreground">
          <CheckIcon className="size-4 text-success" aria-hidden />
          {m.deduction_balance_updated()}
        </span>
        <Button className="sm:ml-auto" onClick={printReceipt}>
          <PrinterIcon />
          {m.deduction_print_receipt()}
        </Button>
        {createPortal(
          <article className="doc-print">
            <div className="doc-sheet p-5">
              <h1>
                {m.deduction_receipt()} {request.id}
              </h1>
              <p>
                {m.deduction_col_student()} — {request.student}, {request.classCode}
              </p>
              <p>
                {m.deduction_col_purpose()} — {request.purpose}
              </p>
              <p>
                {m.deduction_col_amount()} — {formatRupiah(request.amount)}
              </p>
              <p>
                {m.deduction_fact_balance_after()} —{" "}
                {formatRupiah(request.balance - request.amount)}
              </p>
            </div>
          </article>,
          document.body,
        )}
      </SheetFooter>
    );
  }
  return null;
}

function printReceipt() {
  document.body.classList.add("doc-printing");
  try {
    window.print();
  } finally {
    document.body.classList.remove("doc-printing");
  }
}
