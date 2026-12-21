import type { Receipt } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { useMutation, useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Block } from "~/components/page/page";
import { ErrorState } from "~/components/states/error-state";
import { useActiveUnit } from "~/hooks";
import { openPdf } from "~/lib/open-pdf";
import { useRepositories } from "~/providers/repositories";

import { CashLink, DeskLayout } from "./desk-layout";

export function PendingReceipt({ depositId, number }: { depositId: string; number?: string }) {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  const receipt = useQuery({
    queryKey: ["teller-receipt", unit, depositId, number],
    retry: false,
    gcTime: 0,
    queryFn: async () => {
      const r = await tellerDeposits.mine(unit, { depositId });
      const line = r.items.find((item) => item.depositId === depositId && item.number === number);
      if (!line) throw new Error("Receipt pending");
      return tellerDeposits.receipt(line, unit);
    },
  });
  if (receipt.isFetching) return <output>{m.savings_accounts_printing()}</output>;
  if (!receipt.data)
    return (
      <div>
        <output>{m.savings_accounts_wait()}</output>
        <Button variant="secondary" onClick={() => void receipt.refetch()}>
          {m.savings_accounts_reload()}
        </Button>
      </div>
    );
  return <PrintReceipt receipt={receipt.data} unit={unit} />;
}

function PrintReceipt({ receipt, unit }: { receipt: Receipt; unit: string | null }) {
  const { tellerDeposits } = useRepositories();
  const print = useMutation({
    mutationFn: async () => {
      // Request every copy from the server so reprints are audited and marked SALINAN.
      const pdf = await tellerDeposits.print(receipt.depositId, unit);
      openPdf(pdf, "struk.pdf");
    },
  });
  return (
    <div className="space-y-2">
      <p>
        {receipt.studentName} {receipt.className} · {receipt.issuedOn}
      </p>
      <p>
        {m.savings_accounts_col_balance()} {formatRupiah(receipt.balanceAfter)}
      </p>
      {receipt.pendingAmount !== undefined && (
        <p>
          {m.savings_accounts_pending()} {formatRupiah(receipt.pendingAmount)}
        </p>
      )}
      <Button loading={print.isPending} onClick={() => print.mutate()}>
        {m.teller_print()}
      </Button>
      {print.isError && <p role="alert">{m.savings_accounts_print_failed()}</p>}
    </div>
  );
}

export function LiveHistory({ canHand }: { canHand?: boolean }) {
  const [unit] = useActiveUnit();
  return <UnitHistory key={unit} unit={unit} canHand={canHand} />;
}

const handoverLink = <CashLink primary />;

function UnitHistory({ unit, canHand }: { unit: string | null; canHand?: boolean }) {
  const { tellerDeposits } = useRepositories();
  const [pages, setPages] = useState<string[]>([]);
  const cursor = pages.at(-1);
  const [row, select] = useState<Receipt>();
  const list = useQuery({
    queryKey: ["teller-history", unit, cursor],
    gcTime: 0,
    queryFn: () => tellerDeposits.mine(unit, { cursor }),
  });
  const detail = useQuery({
    queryKey: ["teller-receipt", unit, row?.id],
    enabled: !!row,
    gcTime: 0,
    queryFn: () => (row ? tellerDeposits.receipt(row, unit) : null),
  });
  const next = list.data?.nextCursor;
  return (
    <DeskLayout title={m.teller_mine()} actions={canHand && handoverLink}>
      <Block>
        {list.isPending ? (
          <output>{m.cs_loading()}</output>
        ) : list.isError ? (
          <ErrorState onRetry={() => void list.refetch()} />
        ) : (
          <Card className="space-y-3 p-4">
            {!list.data.items.length && <p>{m.savings_accounts_no_receipts()}</p>}
            {list.data.items.map((item) => (
              <div className="border-b pb-2" key={item.id}>
                <button
                  type="button"
                  className="min-h-11 text-left underline"
                  aria-expanded={row?.id === item.id}
                  onClick={() => select(row?.id === item.id ? undefined : item)}
                >
                  {item.issuedOn} · {item.studentName} · {item.number} · {formatRupiah(item.amount)}
                </button>
                {row?.id === item.id &&
                  (detail.isError ? (
                    <ErrorState onRetry={() => void detail.refetch()} />
                  ) : detail.data ? (
                    <PrintReceipt receipt={detail.data} unit={unit} />
                  ) : (
                    <output>{m.cs_loading()}</output>
                  ))}
              </div>
            ))}
            {cursor && (
              <Button
                onClick={() => {
                  select(undefined);
                  setPages(pages.slice(0, -1));
                }}
              >
                {m.savings_accounts_back()}
              </Button>
            )}
            {next && (
              <Button
                onClick={() => {
                  select(undefined);
                  setPages([...pages, next]);
                }}
              >
                {m.savings_accounts_more()}
              </Button>
            )}
          </Card>
        )}
      </Block>
    </DeskLayout>
  );
}
