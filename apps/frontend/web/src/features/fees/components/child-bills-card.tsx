import type { ChildBill } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { ReceiptIcon } from "@phosphor-icons/react";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";

import { billsQuery } from "../hooks/bill-api";
import { dayText } from "../model/periods";
import { BillDialog } from "./bill-dialog";

const icon = <ReceiptIcon />;
export function ChildBillsCard({ child }: { child: string }) {
  const query = useInfiniteQuery(billsQuery(child));
  const [selected, select] = useState<ChildBill>();
  const first = query.data?.pages[0];
  if (query.isPending || first === null) return null;
  const items = query.data?.pages.flatMap((page) => page?.items ?? []) ?? [];
  return (
    <Card aria-label={m.fee_online_child()}>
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
                    <Button className="min-h-11" onClick={() => select(bill)}>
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
        {selected && (
          <BillDialog
            child={child}
            bill={items.find((bill) => bill.id === selected.id) ?? selected}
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
