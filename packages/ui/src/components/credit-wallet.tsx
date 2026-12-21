import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ReactNode } from "react";

import { Button } from "./button";
import { Card, CardBody, CardHeader } from "./card";
import { Skeleton, SkeletonGroup } from "./skeleton";

export const serviceNames = { ai: "AI", sms: "SMS", whatsapp: "WhatsApp" };
export const entryNames = {
  topup: m.prepaid_topup,
  adjustment: m.prepaid_adjustment,
  reserve: m.prepaid_reserve,
  consume: m.prepaid_consume,
  release: m.prepaid_release,
};
export const termNames = {
  pilot: m.prepaid_trial,
  semester: m.prepaid_semester,
  one_year: m.prepaid_year,
  two_years: m.prepaid_two,
};
export const unitNames = {
  message: m.prepaid_message,
  segment: m.prepaid_segment,
  "1k_tokens": m.prepaid_tokens,
};

type Balance = { available: number; reserved: number; lowBalanceAlert: number; low: boolean };
type Entry = {
  id: string;
  amount: number;
  createdAt: string;
  kind: keyof typeof entryNames;
  feature?: keyof typeof serviceNames;
};

export function WalletBalance({ balance }: { balance: Balance }) {
  return (
    <Card>
      <CardHeader title={m.prepaid_balance()} />
      <CardBody>
        <dl className="flex flex-wrap items-end gap-x-10 gap-y-4 tabular-nums">
          <div>
            <dt>{m.prepaid_available()}</dt>
            <dd className="text-2xl font-semibold text-primary">
              {formatRupiah(balance.available)}
            </dd>
          </div>
          <div>
            <dt>{m.prepaid_reserved()}</dt>
            <dd>{formatRupiah(balance.reserved)}</dd>
          </div>
          <div>
            <dt>{m.prepaid_threshold()}</dt>
            <dd>{formatRupiah(balance.lowBalanceAlert)}</dd>
          </div>
        </dl>
        {balance.low && <output className="mt-3 text-destructive-ink">{m.prepaid_low()}</output>}
      </CardBody>
    </Card>
  );
}
export function CreditHistory({ items }: { items: Entry[] }) {
  if (!items.length) return <p>{m.prepaid_empty()}</p>;
  return (
    <ul className="divide-y">
      {items.map((item) => (
        <li key={item.id} className="flex flex-wrap justify-between gap-2 py-3">
          <div>
            {entryNames[item.kind]()} {item.feature && serviceNames[item.feature]}
            <p className="text-sm text-muted-foreground">
              {formatDateTime(new Date(item.createdAt))}
            </p>
          </div>
          <strong className="tabular-nums">{formatRupiah(item.amount)}</strong>
        </li>
      ))}
    </ul>
  );
}
export function ReadState({
  failed,
  retry,
  children,
}: {
  failed: boolean;
  retry: () => void;
  children?: ReactNode;
}) {
  if (failed)
    return (
      <div role="alert">
        {children ?? m.prepaid_failed()}{" "}
        <Button variant="secondary" onClick={retry}>
          {m.prepaid_retry()}
        </Button>
      </div>
    );
  return (
    <SkeletonGroup label={m.prepaid_loading()}>
      <Skeleton className="h-32 w-full" />
    </SkeletonGroup>
  );
}
