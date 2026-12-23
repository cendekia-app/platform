import { ApiError } from "@cendekia/api-client";
import {
  formatDate,
  formatDateTime,
  formatIsoDate,
  formatNumber,
  formatRupiah,
} from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ReadState, termNames } from "@cendekia/ui/components/credit-wallet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Bento, type BentoItem } from "~/components/page/bento";
import { Page, PageHeader } from "~/components/page/page";
import { PageMessage } from "~/components/states/page-message";
import { useRepositories } from "~/providers/repositories";

import type { Subscription } from "../model/billing-repository";

const stateNames = {
  active: m.prepaid_active,
  read_only: m.prepaid_readonly,
  not_active: m.prepaid_inactive,
};
function period(start?: string, end?: string) {
  return [start, end]
    .flatMap((day) => (day ? [formatDate(new Date(day), { month: "short" })] : []))
    .join(" – ");
}
function AgreementCards({ data }: { data: Subscription }) {
  const { agreement, quota, plan, modules } = data;
  const count = quota.activeCount ?? agreement.activeCount;
  const counted = quota.countedAt ?? agreement.countedAt;
  const [today] = useState(() => formatIsoDate(new Date()));
  const days = Math.max(0, (Date.parse(agreement.endsOn) - Date.parse(today)) / 86400000);
  const items: BentoItem[] = [
    {
      key: "plan",
      size: "wide",
      render: (className) => (
        <Card className={className}>
          <CardHeader title={m.prepaid_plan()} />
          <CardBody>
            <strong className="text-xl text-primary">{plan.name}</strong>
            <p>{termNames[plan.term]()}</p>
            <p>{m.prepaid_rate({ rate: formatRupiah(plan.ratePerStudentMonth) })}</p>
          </CardBody>
        </Card>
      ),
    },
    {
      key: "period",
      size: "narrow",
      render: (className) => (
        <Card className={className}>
          <CardHeader title={m.prepaid_period()} />
          <CardBody>
            <strong>{period(agreement.startsOn, agreement.endsOn)}</strong>
            <p>{m.prepaid_days({ days: formatNumber(days) })}</p>
          </CardBody>
        </Card>
      ),
    },
    {
      key: "quota",
      size: "narrow",
      render: (className) => (
        <Card className={className}>
          <CardHeader title={m.prepaid_quota()} />
          <CardBody>
            <strong className="text-xl tabular-nums">
              {formatNumber(count)} / {formatNumber(quota.limit)}
            </strong>
            <meter
              className="block w-full"
              aria-label={m.prepaid_quota()}
              value={count}
              max={quota.limit}
            />
            {counted && <p>{formatDateTime(new Date(counted))}</p>}
          </CardBody>
        </Card>
      ),
    },
    {
      key: "modules",
      size: "wide",
      render: (className) => (
        <Card className={className}>
          <CardHeader title={m.prepaid_modules()} />
          <CardBody>
            <ul className="divide-y">
              {modules.map((row) => (
                <li className="flex flex-wrap justify-between gap-2 py-2" key={row.module}>
                  <div>
                    {row.title}
                    <p className="text-sm text-muted-foreground">
                      {period(row.startsOn, row.endsOn)}
                    </p>
                  </div>
                  <strong>{stateNames[row.state]()}</strong>
                </li>
              ))}
            </ul>
          </CardBody>
        </Card>
      ),
    },
  ];
  return <Bento items={items} />;
}
export function SubscriptionPage({ unit }: { unit: string | null }) {
  const { billing } = useRepositories();
  const query = useQuery({
    queryKey: ["subscription", unit],
    queryFn: () => billing.subscription(unit ?? ""),
    enabled: !!unit,
    retry: false,
  });
  return (
    <Page>
      <PageHeader title={m.prepaid_subscription()} />
      {!unit ? (
        <PageMessage>{m.prepaid_unit()}</PageMessage>
      ) : query.isSuccess ? (
        query.data ? (
          <AgreementCards data={query.data} />
        ) : (
          <p>{m.prepaid_none()}</p>
        )
      ) : (
        <ReadState failed={query.isError} retry={() => void query.refetch()}>
          {query.error instanceof ApiError && query.error.status === 501
            ? m.prepaid_unavailable()
            : undefined}
        </ReadState>
      )}
    </Page>
  );
}
