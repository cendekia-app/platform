import type { ListCreditEntriesParams } from "@cendekia/api-client/billing";
import { formatDateTime, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { entryNames, serviceNames } from "@cendekia/ui/components/credit-wallet";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block } from "@cendekia/ui/components/page";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { Tag } from "@cendekia/ui/components/tag";
import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";
import { useRepositories } from "~/providers/repositories";

/** Radix Select keeps "" for no choice, so "every" has a value of its own. */
const every = "every";
const keysOf = <T extends object>(value: T) => Object.keys(value) as (keyof T)[];
const pick = <T extends object>(names: T, value: string) =>
  keysOf(names).find((key) => key === value);
const serviceOptions = () => [
  { value: every, label: m.prepaid_all_services() },
  ...keysOf(serviceNames).map((value) => ({ value, label: serviceNames[value] })),
];
const kindOptions = () => [
  { value: every, label: m.prepaid_all_kinds() },
  ...keysOf(entryNames).map((value) => ({ value, label: entryNames[value]() })),
];
/** Money in and money out read at a glance; a reservation only sets money aside. */
const sign = { topup: "+", consume: "−", adjustment: "", reserve: "", release: "" } as const;

/** Every movement of the wallet, newest first, by service, kind and day. */
export function CreditEntries({ unit }: { unit: string }) {
  const { billing } = useRepositories();
  const [filters, setFilters] = useState<ListCreditEntriesParams>({});
  const [today] = useState(() => formatIsoDate(new Date()));
  const zone = useQuery(unitZoneQuery(unit));
  const query = useInfiniteQuery({
    queryKey: ["cash", unit, "credit-entries", filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => billing.entries(unit, { ...filters, cursor: pageParam }),
    getNextPageParam: (last) => last.nextCursor,
  });
  const change = (patch: ListCreditEntriesParams) =>
    setFilters((current) => ({ ...current, ...patch }));
  const items = query.data?.pages.flatMap((page) => page.items) ?? [];
  const filtered = Object.values(filters).some(Boolean);
  return (
    <Block>
      <Card>
        <CardHeader title={m.prepaid_history()} />
        <Filters filters={filters} today={today} change={change} />
        {query.isPending && (
          <SkeletonGroup className="flex flex-col gap-3 p-5">
            <Skeleton className="h-11" />
            <Skeleton className="h-11" />
            <Skeleton className="h-11" />
          </SkeletonGroup>
        )}
        {query.isError && !query.data && <ErrorState onRetry={() => void query.refetch()} />}
        {query.data && !items.length && (
          <EmptyState
            title={filtered ? m.prepaid_history_nomatch() : m.prepaid_history_none()}
            description={
              filtered ? m.prepaid_history_nomatch_next() : m.prepaid_history_none_next()
            }
          />
        )}
        {items.length > 0 && (
          <ul className="divide-y text-sm">
            {items.map((item) => (
              <li key={item.id} className="flex min-h-14 items-center gap-3 px-5 py-2.5">
                <span className="min-w-0 flex-1">
                  <span className="flex flex-wrap items-center gap-x-2 gap-y-1 font-medium">
                    {entryNames[item.kind]()}
                    {item.feature && <Tag>{serviceNames[item.feature]}</Tag>}
                  </span>
                  <span className="block text-xs text-muted-foreground">
                    {formatDateTime(new Date(item.createdAt), { timeZone: asTimeZone(zone.data) })}
                  </span>
                  {item.reason && <span className="mt-1 block">{item.reason}</span>}
                </span>
                <span className="shrink-0 font-semibold tabular">
                  {sign[item.kind]}
                  {formatRupiah(item.amount)}
                </span>
              </li>
            ))}
          </ul>
        )}
        {query.hasNextPage && (
          <div className="mt-auto border-t p-4">
            <Button
              loading={query.isFetchingNextPage}
              onClick={() => void query.fetchNextPage()}
              className="pointer-coarse:min-h-11"
            >
              {m.prepaid_more()}
            </Button>
          </div>
        )}
      </Card>
    </Block>
  );
}

function Filters({
  filters,
  today,
  change,
}: {
  filters: ListCreditEntriesParams;
  today: string;
  change: (patch: ListCreditEntriesParams) => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-2 border-b px-5 py-3 @3xl:grid-cols-4">
      <Select
        aria-label={m.prepaid_service()}
        options={serviceOptions()}
        value={filters.feature ?? every}
        onValueChange={(value) => change({ feature: pick(serviceNames, value) })}
      />
      <Select
        aria-label={m.prepaid_kind()}
        options={kindOptions()}
        value={filters.kind ?? every}
        onValueChange={(value) => change({ kind: pick(entryNames, value) })}
      />
      <DatePicker
        label={m.prepaid_from()}
        placeholder={m.prepaid_from()}
        clearable
        today={today}
        max={filters.to ?? today}
        value={filters.from ?? ""}
        onChange={(from) => change({ from: from || undefined })}
      />
      <DatePicker
        label={m.prepaid_to()}
        placeholder={m.prepaid_to()}
        clearable
        today={today}
        min={filters.from}
        max={today}
        value={filters.to ?? ""}
        onChange={(to) => change({ to: to || undefined })}
      />
    </div>
  );
}
