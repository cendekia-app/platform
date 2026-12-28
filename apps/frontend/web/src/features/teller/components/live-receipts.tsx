import type { Receipt } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { DetailHeader, FactGrid } from "@cendekia/ui/components/detail-header";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block } from "@cendekia/ui/components/page";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { ReceiptIcon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { useMyReceipts } from "../hooks/use-live-desk";
import { PrintButton } from "./deposit-receipt";
import { CashLink, DeskLayout } from "./desk-layout";

const receiptIcon = <ReceiptIcon />;
const RECENT = 5;

/** Noon in Indonesia, so the calendar day is the same in every zone. */
const day = (on: string) => formatDate(new Date(`${on}T05:00:00Z`));

function statusOf(receipt: Receipt): { label: string; tone: BadgeTone } | undefined {
  switch (receipt.currentStatus) {
    case "pending":
      return { label: m.teller_status_waiting(), tone: "warning" };
    case "credited":
      return { label: m.teller_status_counted(), tone: "success" };
    case "voided":
      return { label: m.withdrawal_status_cancelled(), tone: "neutral" };
    case "corrected":
      return { label: m.cash_correct(), tone: "neutral" };
    default:
      return undefined;
  }
}

function StatusBadge({ receipt }: { receipt: Receipt }) {
  const status = statusOf(receipt);
  return status ? <Badge tone={status.tone}>{status.label}</Badge> : null;
}

function Loading() {
  return (
    <SkeletonGroup label={m.cs_loading()} className="grid gap-2 p-4">
      {Array.from({ length: RECENT }, (_, row) => (
        <Skeleton key={row} className="h-10" />
      ))}
    </SkeletonGroup>
  );
}

/** Two identical deposits can belong to the same pupil. Keep the number visible even on a phone. */
function SlipName({ receipt }: { receipt: Receipt }) {
  return (
    <span className="flex min-w-0 flex-col gap-1 wrap-anywhere">
      {receipt.studentName}
      <span className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs font-normal text-muted-foreground">
        {receipt.className && (
          <span>
            {m.teller_group()} {receipt.className}
          </span>
        )}
        <span>
          <span className="sr-only">{m.teller_receipt_number()} </span>
          <span>{receipt.number}</span>
        </span>
      </span>
    </span>
  );
}

/** The last deposits beside the desk, so the teller can check the one just recorded. */
export function RecentReceipts({ canMine }: { canMine: boolean }) {
  const receipts = useMyReceipts();
  const [open, setOpen] = useState<Receipt>();
  const rows = receipts.data?.pages[0]?.items.slice(0, RECENT) ?? [];
  return (
    <Card>
      <CardHeader icon={receiptIcon} title={m.teller_recent_deposits()} />
      {receipts.isPending ? (
        <Loading />
      ) : receipts.isError ? (
        <ErrorState onRetry={() => void receipts.refetch()} />
      ) : (
        <DataList
          columns={[
            { label: m.teller_student(), main: true },
            { label: m.teller_value(), width: "w-32", align: "right", strong: true },
          ]}
          empty={m.savings_accounts_no_receipts()}
          rows={rows.map((receipt) => ({
            key: receipt.id,
            onClick: () => setOpen(receipt),
            cells: [<SlipName key="student" receipt={receipt} />, formatRupiah(receipt.amount)],
          }))}
        />
      )}
      {canMine && rows.length > 0 && (
        <CardFooter>
          <Link
            to="/teller-desk/mine"
            search={true}
            className="w-full text-left transition-colors hover:text-foreground"
          >
            {m.teller_see_all()}
          </Link>
        </CardFooter>
      )}
      {open && <ReceiptSheet receipt={open} onClose={() => setOpen(undefined)} />}
    </Card>
  );
}

const handoverLink = <CashLink primary />;

/** Every deposit this person recorded, with its status and a reprint. */
export function LiveHistory({ canHand }: { canHand?: boolean }) {
  const receipts = useMyReceipts();
  const [open, setOpen] = useState<Receipt>();
  const rows = receipts.data?.pages.flatMap((page) => page.items) ?? [];
  const columns: DataColumn[] = [
    { label: m.teller_student(), main: true },
    { label: m.teller_date(), width: "w-36", hide: "@2xl" },
    { label: m.teller_status(), width: "w-40", hide: "@lg" },
    { label: m.teller_value(), width: "w-32", align: "right", strong: true },
  ];
  return (
    <DeskLayout title={m.teller_mine()} actions={canHand && handoverLink}>
      <Block>
        <Card>
          {receipts.isPending ? (
            <Loading />
          ) : receipts.isError && !rows.length ? (
            <ErrorState onRetry={() => void receipts.refetch()} />
          ) : rows.length ? (
            <DataList
              columns={columns}
              rows={rows.map((receipt) => ({
                key: receipt.id,
                onClick: () => setOpen(receipt),
                cells: [
                  <SlipName key="student" receipt={receipt} />,
                  day(receipt.issuedOn),
                  <StatusBadge key="status" receipt={receipt} />,
                  <span key="amount">
                    {formatRupiah(receipt.amount)}
                    <span className="mt-1 block text-xs font-normal text-muted-foreground @2xl:hidden">
                      <span className="sr-only">{m.teller_date()} </span>
                      {day(receipt.issuedOn)}
                    </span>
                  </span>,
                ],
              }))}
            />
          ) : (
            <EmptyState icon={receiptIcon} title={m.savings_accounts_no_receipts()} />
          )}
          {receipts.hasNextPage && (
            <CardFooter actions>
              {receipts.isFetchNextPageError && (
                <p role="alert" className="text-sm text-destructive-ink">
                  {m.error_title()}
                </p>
              )}
              <Button
                loading={receipts.isFetchingNextPage}
                onClick={() => void receipts.fetchNextPage()}
              >
                {m.teller_load_more()}
              </Button>
            </CardFooter>
          )}
        </Card>
      </Block>
      {open && <ReceiptSheet receipt={open} onClose={() => setOpen(undefined)} />}
    </DeskLayout>
  );
}

function ReceiptSheet({ receipt, onClose }: { receipt: Receipt; onClose: () => void }) {
  const status = <StatusBadge receipt={receipt} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.teller_receipt_live()}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <DetailHeader
            visual={<Avatar aria-hidden name={receipt.studentName} size="lg" />}
            title={receipt.studentName}
            status={status}
            facts={receipt.className && <Tag>{receipt.className}</Tag>}
            figureLabel={m.teller_amount()}
            figure={formatRupiah(receipt.amount)}
          />
          <FactGrid
            items={[
              { label: m.teller_receipt_number(), value: receipt.number },
              { label: m.teller_date(), value: day(receipt.issuedOn) },
              { label: m.teller_balance_on_slip(), value: formatRupiah(receipt.balanceAfter) },
              {
                label: m.teller_waiting_on_slip(),
                value:
                  receipt.pendingAmount === undefined
                    ? m.teller_waiting_withheld()
                    : formatRupiah(receipt.pendingAmount),
              },
              ...(receipt.correctsReceiptNumber
                ? [{ label: m.teller_corrects(), value: receipt.correctsReceiptNumber }]
                : []),
            ]}
          />
        </SheetBody>
        <SheetFooter>
          <PrintButton depositId={receipt.depositId} />
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
