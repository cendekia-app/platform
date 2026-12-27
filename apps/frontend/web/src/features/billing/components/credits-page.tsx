import { formatIsoDate, formatMonthYear, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { serviceNames, unitNames } from "@cendekia/ui/components/credit-wallet";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import {
  ChartBarIcon,
  ChatTextIcon,
  HourglassMediumIcon,
  PlusIcon,
  SparkleIcon,
  WalletIcon,
  WhatsappLogoIcon,
} from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";

import { StatCard } from "~/components/dashboard/stat-card";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import type { Wallet } from "../model/billing-repository";
import { CreditEntries } from "./credit-entries";
import { TopUpFormSheet, TopUpSheet } from "./top-up-sheets";

/** Pending requests a foundation may have at once (spec 0032 FR-012). */
const maxPending = 3;

/** The foundation's service credit: what is left, what it went to and how to add more (spec 0032 UX-002, UX-003). */
export function CreditsPage({ canWrite, unit }: { canWrite: boolean; unit: string | null }) {
  if (unit) return <Credits key={unit} unit={unit} canWrite={canWrite} />;
  return (
    <Page>
      <PageHeader title={m.prepaid_credits()} />
      <Block>
        <PageMessage>{m.prepaid_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

function Credits({ unit, canWrite }: { unit: string; canWrite: boolean }) {
  const { billing } = useRepositories();
  const [month] = useState(() => formatIsoDate(new Date()).slice(0, 7));
  const [asking, setAsking] = useState(false);
  const [open, setOpen] = useState<Wallet["requests"][number] | null>(null);
  const query = useQuery({
    queryKey: ["cash", unit, "credits", month],
    queryFn: () => billing.wallet(unit, month),
    retry: false,
  });
  const full = (query.data?.requests.length ?? 0) >= maxPending;
  const ask = useMemo(
    () =>
      canWrite && query.isSuccess ? (
        <Button variant="primary" disabled={full} onClick={() => setAsking(true)}>
          <PlusIcon aria-hidden />
          {m.prepaid_request()}
        </Button>
      ) : undefined,
    [canWrite, full, query.isSuccess],
  );
  const headerAction = useMemo(() => ask && <span className="max-sm:hidden">{ask}</span>, [ask]);
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.prepaid_credits()} actions={headerAction} />
      {query.isPending && <Loading />}
      {query.isError && !query.data && (
        <Block>
          <ErrorState onRetry={() => void query.refetch()} />
        </Block>
      )}
      {query.data && (
        <>
          {query.data.balance.low && (
            <Notice tone="warning" title={m.prepaid_low_title()}>
              {m.prepaid_low_next()}
            </Notice>
          )}
          <Figures data={query.data} />
          <Block className="grid gap-3 @3xl:grid-cols-2">
            <Services data={query.data} />
            <Requests requests={query.data.requests} full={canWrite && full} onOpen={setOpen} />
          </Block>
          <CreditEntries unit={unit} />
        </>
      )}
      {ask && <ActionDock>{ask}</ActionDock>}
      {asking && <TopUpFormSheet unit={unit} onClose={() => setAsking(false)} />}
      {open && (
        <TopUpSheet unit={unit} request={open} canCancel={canWrite} onClose={() => setOpen(null)} />
      )}
    </Page>
  );
}

function Loading() {
  return (
    <SkeletonGroup label={m.prepaid_loading()} className="flex flex-1 flex-col gap-3">
      <div className="grid gap-3 @2xl:grid-cols-3">
        <Skeleton className="h-48" />
        <Skeleton className="h-48" />
        <Skeleton className="h-48" />
      </div>
      <Skeleton className="min-h-60 flex-1" />
    </SkeletonGroup>
  );
}

function Figures({ data: { balance, usage } }: { data: Wallet }) {
  const spent = usage.services.reduce((sum, row) => sum + row.amount, 0);
  return (
    <Block className="grid grid-cols-2 gap-3 *:first:col-span-2 @2xl:grid-cols-3 @2xl:*:first:col-span-1">
      <StatCard
        icon={WalletIcon}
        title={m.prepaid_available()}
        value={formatRupiah(balance.available)}
        facts={[{ label: m.prepaid_threshold(), value: formatRupiah(balance.lowBalanceAlert) }]}
      />
      <StatCard
        icon={HourglassMediumIcon}
        title={m.prepaid_reserved()}
        value={formatRupiah(balance.reserved)}
        note={m.prepaid_reserved_note()}
      />
      <StatCard
        icon={ChartBarIcon}
        title={m.prepaid_usage()}
        value={formatRupiah(spent)}
        note={formatMonthYear(new Date(`${usage.month}-15T05:00:00Z`))}
      />
    </Block>
  );
}

const services = [
  { id: "whatsapp", icon: WhatsappLogoIcon },
  { id: "sms", icon: ChatTextIcon },
  { id: "ai", icon: SparkleIcon },
] as const;

function Services({ data }: { data: Wallet }) {
  return (
    <Card>
      <CardHeader title={m.prepaid_by_service()} />
      <CardBody>
        <ul className="divide-y">
          {services.map(({ id, icon: Glyph }) => {
            const row = data.usage.services.find((item) => item.feature === id);
            const tariff = data.tariffs.find((item) => item.feature === id)?.current;
            return (
              <li key={id} className="flex min-h-14 items-center gap-3 py-2.5 text-sm">
                <Glyph aria-hidden className="size-5 shrink-0 text-muted-foreground" />
                <span className="min-w-0 flex-1">
                  <span className="block font-medium">{serviceNames[id]}</span>
                  <span className="block text-xs text-muted-foreground">
                    {tariff
                      ? `${formatRupiah(tariff.unitPrice)} / ${unitNames[tariff.unitLabel]()}`
                      : m.prepaid_missing()}
                  </span>
                </span>
                <span className="shrink-0 text-right tabular">
                  <span className="block font-semibold">{formatRupiah(row?.amount ?? 0)}</span>
                  {tariff && (
                    <span className="block text-xs text-muted-foreground">
                      {formatNumber(row?.quantity ?? 0)} {unitNames[tariff.unitLabel]()}
                    </span>
                  )}
                </span>
              </li>
            );
          })}
        </ul>
      </CardBody>
    </Card>
  );
}

function Requests({
  requests,
  full,
  onOpen,
}: Pick<Wallet, "requests"> & {
  full: boolean;
  onOpen: (request: Wallet["requests"][number]) => void;
}) {
  return (
    <Card>
      <CardHeader title={m.prepaid_requests()} />
      {requests.length ? (
        <ul className="mt-2 divide-y">
          {requests.map((row) => (
            <li key={row.id}>
              <button
                type="button"
                onClick={() => onOpen(row)}
                className="flex min-h-14 w-full items-center gap-3 px-5 py-2.5 text-left text-sm transition-colors outline-none hover:bg-subtle focus-visible:shadow-focus"
              >
                <span className="min-w-0 flex-1">
                  <span className="block font-semibold tabular">{formatRupiah(row.amount)}</span>
                  <Tag className="mt-1">{row.reference}</Tag>
                </span>
                <Badge tone="warning">{m.prepaid_pending()}</Badge>
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <EmptyState
          className="py-6"
          title={m.prepaid_requests_none()}
          description={m.prepaid_requests_none_next()}
        />
      )}
      {full && <p className="px-5 pb-4 text-sm text-muted-foreground">{m.prepaid_limit()}</p>}
    </Card>
  );
}
