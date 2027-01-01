import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { ReceiptIcon } from "@phosphor-icons/react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";

import { billsQuery } from "../hooks/bill-api";
import { dayText } from "../model/periods";
import { BillDialog } from "./bill-dialog";

const icon = <ReceiptIcon />;

/**
 * The child's bills, once the school has confirmed that it shows them. Until then nothing here names fees: a refusal, a
 * failure and a slow answer look alike, and an address that points here gets the portal's ordinary empty card.
 */
export function ChildBillsCard({ child }: { child: string }) {
  const query = useInfiniteQuery(billsQuery(child));
  const [selected, select] = useState<string>();
  const pages = query.data?.pages;
  if (!pages || pages.includes(null))
    return !query.isPending && window.location.hash === "#child-bills" ? (
      <Card>
        <EmptyState title={m.my_children_none()} />
      </Card>
    ) : null;
  const [first] = pages;
  const items = pages.flatMap((page) => page?.items ?? []);
  const current = items.find((bill) => bill.id === selected);
  return (
    <Card aria-label={m.fee_online_child()} data-bills="">
      <CardHeader icon={icon} title={m.fee_online_child()} />
      <CardBody>
        {query.isError ? (
          <ErrorState onRetry={() => void query.refetch()} />
        ) : (
          <>
            {!items.length && (
              <p className="text-sm text-muted-foreground">{m.fee_online_empty()}</p>
            )}
            <ul className="divide-y">
              {items.map((bill) => (
                <li
                  key={bill.id}
                  className="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
                >
                  <div className="flex min-w-0 flex-1 basis-40 flex-col gap-1 text-sm wrap-anywhere">
                    <strong className="font-semibold">{bill.title}</strong>
                    <span className="text-muted-foreground">
                      {m.fee_due_on({ date: dayText(bill.dueOn) })}
                    </span>
                    <span className="tabular-nums">
                      {bill.balance ? (
                        m.fee_online_remaining({ amount: formatRupiah(bill.balance) })
                      ) : (
                        <Badge tone="success">{m.fee_online_paid()}</Badge>
                      )}
                    </span>
                  </div>
                  {(bill.instructionId || (first?.canPay && bill.balance > 0)) && (
                    <Button className="min-h-11" onClick={() => select(bill.id)}>
                      {bill.instructionId ? m.fee_online_details() : m.fee_online_choose()}
                    </Button>
                  )}
                </li>
              ))}
            </ul>
            {query.hasNextPage && (
              <Button
                className="mt-3 min-h-11"
                loading={query.isFetchingNextPage}
                onClick={() => void query.fetchNextPage()}
              >
                {m.fee_online_more()}
              </Button>
            )}
          </>
        )}
        {current && (
          <BillDialog
            child={child}
            bill={current}
            canPay={!!first?.canPay}
            close={() => {
              select(undefined);
              void query.refetch();
            }}
          />
        )}
      </CardBody>
    </Card>
  );
}
