import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { useInfiniteQuery, useMutation, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { Page, PageHeader } from "~/components/page/page";
import { shareReceipts } from "~/lib/deposit-pdf";

import type { DepositHistoryRepository } from "../model/class-savings-repository";

type Props = { unit: string; group: string | null; repository: DepositHistoryRepository };
const date = (day: string) => formatDate(new Date(day + "T05:00:00Z"));

export function LiveHistory({ unit, group, repository }: Props) {
  const [selected, select] = useState("");
  const history = useInfiniteQuery({
    queryKey: ["deposit-history", unit, group],
    enabled: !!group,
    initialPageParam: "",
    queryFn: ({ pageParam }) => (group ? repository.list(unit, group, pageParam) : null),
    getNextPageParam: (page) => page?.nextCursor || undefined,
  });
  const rows = history.data?.pages.flatMap((p) => p?.items ?? []) ?? [];
  return (
    <Page>
      <PageHeader title={m.cs_history()} />
      <Link to="/class-savings/balances" search={true}>
        {m.cs_balances()}
      </Link>
      {!group ? (
        <output>{m.deposit_class_required()}</output>
      ) : history.isError ? (
        <p role="alert">{m.cs_unavailable()}</p>
      ) : history.isPending ? (
        <output>{m.cs_loading()}</output>
      ) : !rows.length ? (
        <output>{m.deposit_empty()}</output>
      ) : (
        rows.map((row) => (
          <Entry
            open={selected === row.id}
            toggle={() => select(selected === row.id ? "" : row.id)}
            key={row.id}
            unit={unit}
            group={group}
            repository={repository}
            row={row}
          />
        ))
      )}
      {history.hasNextPage && (
        <Button disabled={history.isFetching} onClick={() => void history.fetchNextPage()}>
          {m.deposit_more()}
        </Button>
      )}
    </Page>
  );
}

function Entry({
  unit,
  group,
  repository,
  row,
  open,
  toggle,
}: Props & { row: CollectiveDeposit; open: boolean; toggle: () => void }) {
  const [id, setId] = useState("");
  const print = useMutation({ mutationFn: () => shareReceipts(row) });
  const detail = useQuery({
    queryKey: ["deposit", unit, group, row.id],
    enabled: open,
    queryFn: () => repository.detail(unit, row),
  });
  const slip = useQuery({
    queryKey: ["receipt", unit, group, id],
    enabled: open && !!id,
    queryFn: () => repository.receipt(unit, id),
  });
  const status = {
    pending: m.teller_pending,
    credited: m.handover_credited,
    voided: m.withdrawal_status_cancelled,
    corrected: m.cash_correct,
  };
  return (
    <Card className="gap-3 p-4">
      <Button
        variant="secondary"
        className="h-auto flex-wrap whitespace-normal"
        aria-expanded={open}
        onClick={toggle}
      >
        {row.postedOn && date(row.postedOn)} · {m.cs_savers({ count: row.count })} ·{" "}
        {formatRupiah(row.total)} · {m.deposit_detail()}
      </Button>
      {open &&
        (detail.isError ? (
          <p role="alert">{m.cs_unavailable()}</p>
        ) : detail.isPending ? (
          <output>{m.cs_loading()}</output>
        ) : (
          detail.data.lines?.map((line) => (
            <Button
              key={line.receiptId}
              variant="ghost"
              className="h-auto flex-wrap whitespace-normal"
              onClick={() => setId(line.receiptId)}
            >
              {line.receiptNumber} · {formatRupiah(line.amount)} · {status[line.status]()}
            </Button>
          ))
        ))}
      {open &&
        id &&
        (slip.isError ? (
          <p role="alert">{m.deposit_receipt_unavailable()}</p>
        ) : slip.isPending ? (
          <output>{m.cs_loading()}</output>
        ) : (
          <section className="flex flex-col gap-2 print:hidden">
            <strong>{m.deposit_receipt_number({ number: slip.data.number })}</strong>
            <p>
              {date(slip.data.issuedOn)} · {slip.data.className} · {slip.data.studentName}
            </p>
            <p>
              {formatRupiah(slip.data.amount)} · {slip.data.recordedByName}
            </p>
            {slip.data.currentStatus && <p>{status[slip.data.currentStatus]()}</p>}
            <p>
              {m.withdrawal_fact_balance_after()} · {formatRupiah(slip.data.balanceAfter)}
            </p>
            {slip.data.pendingAmount != null && (
              <p>
                {m.savings_movement_pending()} · {formatRupiah(slip.data.pendingAmount)}
              </p>
            )}
            <Button
              disabled={print.isPending}
              onClick={() => print.mutate()}
              className="h-auto whitespace-normal"
            >
              {m.deposit_receipt_print()} · {m.cs_savers({ count: row.count })}
            </Button>
            {print.isError && <p role="alert">{m.deposit_receipt_unavailable()}</p>}
          </section>
        ))}
    </Card>
  );
}
