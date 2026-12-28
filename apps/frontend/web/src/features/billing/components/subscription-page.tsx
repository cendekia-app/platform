import { ApiError } from "@cendekia/api-client";
import { formatDate, formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { termNames } from "@cendekia/ui/components/credit-wallet";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { CalendarDotsIcon, CardsIcon, StudentIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { StatCard } from "~/components/dashboard/stat-card";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import type { Subscription } from "../model/billing-repository";
import { byState, periodOf, quotaOf } from "../model/subscription-figures";

const states: Record<
  Subscription["modules"][number]["state"],
  { label: () => string; tone: BadgeTone }
> = {
  active: { label: m.prepaid_active, tone: "success" },
  read_only: { label: m.prepaid_readonly, tone: "warning" },
  not_active: { label: m.prepaid_inactive, tone: "neutral" },
};
const dayText = (day: string) => formatDate(new Date(day), { month: "short" });

/** The foundation's plan, period, student quota and modules (spec 0032 UX-001). Only the console changes them. */
export function SubscriptionPage({ unit }: { unit: string | null }) {
  const { billing } = useRepositories();
  const query = useQuery({
    queryKey: ["subscription", unit],
    queryFn: () => billing.subscription(unit ?? ""),
    enabled: !!unit,
    retry: false,
  });
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.prepaid_subscription()} />
      {!unit && (
        <Block>
          <PageMessage>{m.prepaid_unit()}</PageMessage>
        </Block>
      )}
      {unit && query.isPending && <Loading />}
      {query.isError && (
        <Block>
          <ErrorState
            title={
              query.error instanceof ApiError && query.error.status === 501
                ? m.prepaid_unavailable()
                : undefined
            }
            onRetry={() => void query.refetch()}
          />
        </Block>
      )}
      {query.data === null && (
        <Block>
          <PageMessage description={m.prepaid_none_next()}>{m.prepaid_none()}</PageMessage>
        </Block>
      )}
      {query.data && <Agreement data={query.data} />}
    </Page>
  );
}

function Loading() {
  return (
    <SkeletonGroup label={m.prepaid_loading()} className="flex flex-1 flex-col gap-3">
      <div className="grid gap-3 @2xl:grid-cols-3">
        <Skeleton className="h-52" />
        <Skeleton className="h-52" />
        <Skeleton className="h-52" />
      </div>
      <Skeleton className="min-h-60 flex-1" />
    </SkeletonGroup>
  );
}

function Agreement({ data }: { data: Subscription }) {
  const { agreement, plan } = data;
  const [today] = useState(() => formatIsoDate(new Date()));
  const period = periodOf(agreement, today);
  const modules = byState(data.modules);
  return (
    <>
      {/* A phone gives the plan its own row and sets period and quota side by side. */}
      <Block className="grid grid-cols-2 gap-3 *:first:col-span-2 @2xl:grid-cols-3 @2xl:*:first:col-span-1">
        {plan ? (
          <StatCard
            icon={CardsIcon}
            title={m.prepaid_plan()}
            value={plan.name}
            facts={[
              { label: m.prepaid_rate_label(), value: formatRupiah(plan.ratePerStudentMonth) },
              { label: m.prepaid_term_label(), value: termNames[plan.term]() },
            ]}
          />
        ) : (
          <StatCard
            icon={CardsIcon}
            title={m.prepaid_plan()}
            value={m.prepaid_plan_missing()}
            note={m.prepaid_plan_missing_next()}
          />
        )}
        <StatCard
          icon={CalendarDotsIcon}
          title={m.prepaid_period()}
          value={formatNumber(period.left)}
          of={m.prepaid_days_left()}
          meter={period.passed}
          facts={[
            { label: m.prepaid_starts(), value: dayText(agreement.startsOn) },
            { label: m.prepaid_ends(), value: dayText(agreement.endsOn) },
          ]}
        />
        <Quota data={data} />
      </Block>
      <Block>
        <Card>
          <CardHeader
            title={m.prepaid_modules()}
            description={m.prepaid_modules_active({
              count: modules.filter((row) => row.state === "active").length,
            })}
          />
          <CardBody>
            <ul className="grid gap-x-8 @2xl:grid-cols-2 @5xl:grid-cols-3">
              {modules.map((row) => (
                <li
                  key={row.module}
                  className="flex min-h-14 items-center justify-between gap-3 border-b py-2.5 text-sm"
                >
                  <span className="min-w-0">
                    <span className="block font-medium">{row.title}</span>
                    {row.startsOn && row.endsOn && (
                      <span className="block text-xs text-muted-foreground">
                        {m.prepaid_until({
                          start: dayText(row.startsOn),
                          end: dayText(row.endsOn),
                        })}
                      </span>
                    )}
                  </span>
                  <Badge tone={states[row.state].tone}>{states[row.state].label()}</Badge>
                </li>
              ))}
            </ul>
          </CardBody>
        </Card>
      </Block>
    </>
  );
}

function Quota({ data }: { data: Subscription }) {
  const quota = quotaOf(data);
  const limit = formatNumber(data.quota.limit);
  if (!quota)
    return (
      <StatCard
        icon={StudentIcon}
        title={m.prepaid_quota()}
        value={limit}
        of={m.prepaid_students()}
        facts={[{ label: m.prepaid_students_active(), value: m.prepaid_uncounted() }]}
      />
    );
  return (
    <StatCard
      icon={StudentIcon}
      title={m.prepaid_quota()}
      value={formatNumber(quota.count)}
      of={m.prepaid_quota_of({ limit })}
      meter={quota.used}
      facts={[
        quota.over
          ? { label: m.prepaid_quota_over(), value: formatNumber(quota.over) }
          : { label: m.prepaid_quota_left(), value: formatNumber(quota.left) },
        { label: m.prepaid_counted(), value: dayText(quota.countedAt) },
      ]}
    />
  );
}
