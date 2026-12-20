import type { Handover } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { SkeletonGroup, Skeleton } from "@cendekia/ui/components/skeleton";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { useBusinessDay } from "~/hooks/use-business-day";
import { cashDifference } from "~/lib/cash-difference";

import { useLiveHandovers, useHandoverChange, useHolder } from "../hooks/use-live-handovers";

export type Actions = { canAct: boolean; canCorrect?: boolean; canResolve?: boolean };

export function LiveHandovers({ unit, ...actions }: Actions & { unit: string }) {
  const query = useLiveHandovers(unit);
  const day = useBusinessDay(unit);
  const [notice, setNotice] = useState("");
  const rows = query.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <Page>
      <PageHeader title={m.nav_handovers()} />
      <Block>
        {notice && <output>{notice}</output>}
        {query.isPending ? (
          <SkeletonGroup>
            <Skeleton className="h-24" />
          </SkeletonGroup>
        ) : query.isError ? (
          <ErrorState onRetry={() => void query.refetch()} />
        ) : (
          <>
            {!rows.length && <Card className="p-5">{m.handover_empty()}</Card>}
            {rows.map((row) => (
              <Envelope
                key={row.id + ":" + row.version}
                row={row}
                unit={unit}
                actions={actions}
                today={day.data?.today}
                onSaved={(updated) =>
                  setNotice(updated.status === "closed" ? m.handover_match() : m.cash_saved())
                }
              />
            ))}
            {query.hasNextPage && (
              <Button
                disabled={query.isFetchingNextPage}
                onClick={() => void query.fetchNextPage()}
              >
                {m.kit_page_next()}
              </Button>
            )}
          </>
        )}
      </Block>
    </Page>
  );
}

function canCount(row: Handover, current: boolean) {
  return row.status === "open" || (row.status === "disputed" && current);
}

function Envelope({
  unit,
  row,
  actions,
  today,
  onSaved,
}: {
  unit: string;
  row: Handover;
  actions: Actions;
  today: string | undefined;
  onSaved: (row: Handover) => void;
}) {
  const holder = useHolder(unit, row.holderStaffId);
  const write = useHandoverChange(unit, row, onSaved);
  const [amount, setAmount] = useState<number | null>(null);
  const [correct, setCorrect] = useState<number | null>(null);
  const [line, setLine] = useState("");
  const [reason, setReason] = useState("");
  const [note, setNote] = useState("");
  const disputed = row.status === "disputed";
  const current = row.businessDate === today;
  return (
    <Card className="min-w-0 gap-3 p-4 wrap-anywhere">
      <h2 className="font-semibold">{holder.data ?? m.cash_ref({ id: row.id })}</h2>
      <p>{formatDate(new Date(row.businessDate))}</p>
      {disputed && <Dispute row={row} />}
      <fieldset disabled={write.busy} className="grid min-w-0 gap-4">
        {actions.canAct && canCount(row, current) && (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              if (amount !== null) write.submit({ countedAmount: amount });
            }}
          >
            <Field label={m.handover_amount()}>
              <RupiahInput value={amount ?? 0} onValueChange={setAmount} />
            </Field>
            <Button variant="primary" type="submit" disabled={amount === null}>
              {disputed ? m.closing_count_recount() : m.handover_compare()}
            </Button>
          </form>
        )}
        {disputed && current && actions.canCorrect && (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              if (correct !== null)
                write.submit({ depositLineId: line, correctAmount: correct, reason });
            }}
          >
            <Field label={m.cash_line()}>
              <Input required value={line} onChange={(e) => setLine(e.target.value)} />
            </Field>
            <Field label={m.cash_actual()}>
              <RupiahInput value={correct ?? 0} onValueChange={setCorrect} />
            </Field>
            <Field label={m.cash_reason()}>
              <Input
                required
                minLength={10}
                maxLength={200}
                value={reason}
                onChange={(e) => setReason(e.target.value)}
              />
            </Field>
            <Button
              type="submit"
              disabled={correct === null || correct > 100000000 || reason.trim().length < 10}
            >
              {m.cash_correct()}
            </Button>
          </form>
        )}
        {disputed && actions.canResolve && (
          <form
            className="grid gap-3"
            onSubmit={(e) => {
              e.preventDefault();
              write.submit({ note });
            }}
          >
            <Field label={m.closing_review_note()}>
              <Input
                required
                minLength={10}
                maxLength={200}
                value={note}
                onChange={(e) => setNote(e.target.value)}
              />
            </Field>
            <Button type="submit" disabled={note.trim().length < 10}>
              {m.cash_resolve()}
            </Button>
          </form>
        )}
      </fieldset>
      <CashWriteState write={write} />
    </Card>
  );
}

function Dispute({ row }: { row: Handover }) {
  return (
    <>
      {row.differenceAmount !== undefined && (
        <strong>{cashDifference(row.differenceAmount)}</strong>
      )}
      {row.expectedAmount !== undefined && (
        <p>
          {m.cash_expected()} · {formatRupiah(row.expectedAmount)}
        </p>
      )}
      {row.counts.map((c, i) => (
        <p key={c.countedAt}>
          {m.cash_count_number({ number: i + 1 })} · {formatRupiah(c.countedAmount)}
        </p>
      ))}
    </>
  );
}
