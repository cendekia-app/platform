import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { Money } from "~/components/dashboard/money";
import { PageMessage } from "~/components/states/page-message";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { useRepositories } from "~/providers/repositories";

import type { PaymentStatus, PurposePayment } from "../model/purpose-payment-repository";
import { PaymentFormSheet } from "./payment-form-sheet";

const statusMeta: Record<PaymentStatus, { label: () => string; tone: BadgeTone }> = {
  pending: { label: m.purpose_payment_status_pending, tone: "warning" },
  paid: { label: m.purpose_payment_status_paid, tone: "success" },
  rejected: { label: m.purpose_payment_status_rejected, tone: "danger" },
};

/**
 * Purpose payments (spec 0013 FR-021 to FR-023): money collected for a purpose goes to its recipient. The treasurer
 * records it; nothing leaves the safe or the bank until the principal approves.
 */
export function PurposePaymentsPage({
  unit,
  canCreate,
}: {
  unit: string | null;
  canCreate: boolean;
}) {
  const [open, setOpen] = useState(false);
  const record = useMemo(
    () => (
      <Button variant="primary" onClick={() => setOpen(true)}>
        <PlusIcon aria-hidden />
        {m.purpose_payment_record()}
      </Button>
    ),
    [],
  );
  const headerAction = useMemo(() => <span className="max-sm:hidden">{record}</span>, [record]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_payments()} actions={unit && canCreate ? headerAction : undefined} />
      <Block>
        {unit ? (
          <Payments unit={unit} recording={open} onRecording={setOpen} />
        ) : (
          <PageMessage>{m.purpose_payment_pick_unit()}</PageMessage>
        )}
      </Block>
      {unit && canCreate && <ActionDock>{record}</ActionDock>}
    </Page>
  );
}

function Payments({
  unit,
  recording,
  onRecording,
}: {
  unit: string;
  recording: boolean;
  onRecording: (open: boolean) => void;
}) {
  const { purposePayments } = useRepositories();
  const payments = useQuery({
    queryKey: ["cash", unit, "purpose-payments"],
    queryFn: () => purposePayments.list(unit),
  });
  const [search, setSearch] = useState("");
  const [picked, setPicked] = useState<PaymentStatus | null>(null);

  if (payments.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-14" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
      </SkeletonGroup>
    );
  }
  if (payments.isError && !payments.data)
    return <ErrorState onRetry={() => void payments.refetch()} />;

  const rows = payments.data;
  const query = search.trim().toLowerCase();
  // Waiting first; with nothing waiting, what was paid is the more useful start.
  const filter = picked ?? (rows.some((row) => row.status === "pending") ? "pending" : "paid");
  const shown = rows.filter(
    (row) =>
      row.status === filter &&
      `${row.purpose} ${row.recipient} ${row.reference}`.toLowerCase().includes(query),
  );
  const status = {
    value: filter,
    onChange: setPicked,
    label: m.purpose_payment_filter_label(),
    options: (
      [
        ["pending", m.purpose_payment_filter_pending()],
        ["paid", m.purpose_payment_status_paid()],
        ["rejected", m.purpose_payment_status_rejected()],
      ] as const
    ).map(([value, label]) => ({
      value,
      label,
      count: rows.filter((row) => row.status === value).length,
    })),
  };
  return (
    <>
      <Card className="@container">
        <Toolbar
          inset
          search={search}
          onSearch={setSearch}
          placeholder={m.purpose_payment_search()}
          status={status}
        />
        {shown.length ? (
          <PaymentList unit={unit} rows={shown} />
        ) : (
          <EmptyState title={query ? m.purpose_payment_search_none() : m.purpose_payment_empty()} />
        )}
      </Card>
      {recording && (
        <PaymentFormSheet
          unit={unit}
          payments={rows}
          onClose={() => onRecording(false)}
          onRecorded={() => setPicked("pending")}
        />
      )}
    </>
  );
}

const columns = "@3xl:grid-cols-[minmax(0,3fr)_minmax(0,3fr)_minmax(0,2fr)_9rem_7rem_11.5rem]";

function PaymentList({ unit, rows }: { unit: string; rows: PurposePayment[] }) {
  const zone = useQuery(unitZoneQuery(unit));
  const timeZone = asTimeZone(zone.data);
  return (
    <div className="pb-2">
      <div
        aria-hidden
        className={`mx-2 hidden items-center gap-3 rounded-lg bg-muted/60 px-3 py-2 text-xs font-medium text-muted-foreground @3xl:grid ${columns}`}
      >
        <span>{m.purpose_payment_field_recipient()}</span>
        <span>{m.purpose_payment_field_purpose()}</span>
        <span>{m.purpose_payment_field_from()}</span>
        <span>{m.purpose_payment_col_date()}</span>
        <span className="text-right">{m.purpose_payment_col_amount()}</span>
        <span>{m.purpose_payment_col_status()}</span>
      </div>
      <ul className="divide-y">
        {rows.map((row) => {
          const meta = statusMeta[row.status];
          return (
            <li
              key={row.id}
              className={`grid grid-cols-[minmax(0,1fr)_auto] gap-x-3 gap-y-1.5 px-4 py-3.5 text-sm @3xl:items-center @3xl:px-5 ${columns}`}
            >
              <div className="min-w-0">
                <span className="font-medium text-foreground">{row.recipient}</span>
                <span className="mt-1 flex flex-wrap gap-1">
                  <Tag>{row.reference}</Tag>
                  <Tag className="@3xl:hidden">{row.purpose}</Tag>
                </span>
                {row.rejection && <p className="mt-1.5 text-destructive-ink">{row.rejection}</p>}
              </div>
              <span className="hidden text-muted-foreground @3xl:block">{row.purpose}</span>
              <span className="hidden text-muted-foreground @3xl:block">
                {row.sourceLabel ?? "-"}
              </span>
              <span className="hidden text-muted-foreground tabular @3xl:block">
                {formatDate(new Date(row.requestedAt), { timeZone })}
              </span>
              <span className="text-right font-semibold tabular">
                <Money value={row.amount} />
              </span>
              <span className="hidden @3xl:block">
                <Badge tone={meta.tone}>{meta.label()}</Badge>
              </span>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
