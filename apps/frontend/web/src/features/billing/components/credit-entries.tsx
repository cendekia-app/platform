import type { ListCreditEntriesParams } from "@cendekia/api-client/billing";
import { ListCreditEntriesQueryParams } from "@cendekia/contracts/billing";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import {
  CreditHistory,
  entryNames,
  ReadState,
  serviceNames,
} from "@cendekia/ui/components/credit-wallet";
import { Input } from "@cendekia/ui/components/input";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";

import { useRepositories } from "~/providers/repositories";

export function CreditEntries({ unit }: { unit: string }) {
  const { billing } = useRepositories();
  const [filters, setFilters] = useState<ListCreditEntriesParams>({});
  const [invalid, setInvalid] = useState(false);
  const query = useInfiniteQuery({
    queryKey: ["credits", unit, "entries", filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) => billing.entries(unit, { ...filters, cursor: pageParam }),
    getNextPageParam: (last) => last.nextCursor,
  });
  return (
    <Card>
      <CardHeader title={m.prepaid_history()} />
      <CardBody>
        <form
          className="flex flex-wrap items-end gap-3"
          onSubmit={(event) => {
            event.preventDefault();
            const values = Object.fromEntries(
              [...new FormData(event.currentTarget)].filter(([, v]) => v),
            );
            const parsed = ListCreditEntriesQueryParams.safeParse(values);
            if (
              !parsed.success ||
              (parsed.data.from && parsed.data.to && parsed.data.from > parsed.data.to)
            ) {
              setInvalid(true);
              return;
            }
            setInvalid(false);
            setFilters(parsed.data);
          }}
        >
          <label>
            {m.prepaid_service()}
            <select className="block h-9 rounded-lg bg-card px-3 shadow-control" name="feature">
              <option value="">{m.prepaid_all()}</option>
              {Object.entries(serviceNames).map(([id, label]) => (
                <option key={id} value={id}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label>
            {m.prepaid_kind()}
            <select className="block h-9 rounded-lg bg-card px-3 shadow-control" name="kind">
              <option value="">{m.prepaid_all()}</option>
              {Object.entries(entryNames).map(([id, label]) => (
                <option key={id} value={id}>
                  {label()}
                </option>
              ))}
            </select>
          </label>
          <label>
            {m.prepaid_from()}
            <Input type="date" name="from" />
          </label>
          <label>
            {m.prepaid_to()}
            <Input type="date" name="to" />
          </label>
          <Button type="submit" variant="secondary">
            {m.prepaid_show()}
          </Button>
        </form>
        {invalid && <p role="alert">{m.prepaid_limitdate()}</p>}
        {query.isSuccess ? (
          <CreditHistory items={query.data.pages.flatMap((page) => page.items)} />
        ) : (
          <ReadState failed={query.isError} retry={() => void query.refetch()} />
        )}
        {query.hasNextPage && (
          <Button loading={query.isFetching} onClick={() => void query.fetchNextPage()}>
            {m.prepaid_more()}
          </Button>
        )}
      </CardBody>
    </Card>
  );
}
