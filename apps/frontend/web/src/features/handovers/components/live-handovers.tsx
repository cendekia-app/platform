import type { Handover } from "@cendekia/api-client/finance";
import { correctHandoverDepositBodyCorrectAmountMax as maxCorrection } from "@cendekia/contracts/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { SkeletonGroup, Skeleton } from "@cendekia/ui/components/skeleton";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { useBusinessDay } from "~/hooks/use-business-day";
import { useCashRows } from "~/hooks/use-cash-write";
import { useLiveHandovers } from "~/hooks/use-live-handovers";
import { cashDifference } from "~/lib/cash-difference";

import { useHandoverChange, useMyStaffId } from "../hooks/use-live-handovers";

export type Actions = { canAct: boolean; canCorrect?: boolean; canResolve?: boolean };

export function LiveHandovers(props: Actions & { unit: string }) {
  return <HandoverList key={props.unit} {...props} />;
}
type DatedRow = Handover & { today: string | undefined };
function HandoverList({ unit, ...actions }: Actions & { unit: string }) {
  const query = useLiveHandovers(unit);
  const day = useBusinessDay(unit);
  const [notice, setNotice] = useState("");
  const { rows, hold } = useCashRows<DatedRow>(
    query.data?.pages.flatMap((page) =>
      page.items.map((row) => ({ ...row, today: day.data?.today })),
    ) ?? [],
  );
  return (
    <Page>
      <PageHeader title={m.nav_handovers()} />
      <Block>
        {notice && <output>{notice}</output>}
        {query.isPending ? (
          <SkeletonGroup>
            <Skeleton className="h-24" />
          </SkeletonGroup>
        ) : null}
        {query.isError && <ErrorState onRetry={() => void query.refetch()} />}
        <>
          {query.isSuccess && !rows.length && <Card className="p-5">{m.handover_empty()}</Card>}
          {rows.map((row) => (
            <Envelope
              key={row.id + ":" + row.version}
              row={row}
              unit={unit}
              actions={actions}
              today={row.today}
              onHold={(busy) => hold(row, busy)}
              onSaved={(updated) =>
                setNotice(updated.status === "closed" ? m.handover_match() : m.cash_saved())
              }
            />
          ))}
          {query.hasNextPage && (
            <Button disabled={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
              {m.kit_page_next()}
            </Button>
          )}
        </>
      </Block>
    </Page>
  );
}

function canCount(row: Handover, current: boolean) {
  return row.status === "open" || (row.status === "disputed" && current);
}

// The server refuses the holder and the creator for counting and resolving;
// keep both actions hidden until the signed-in staff ID is known.
function useOwnHandover(unit: string, row: Handover) {
  const { staffId, ready } = useMyStaffId(unit);
  return !ready || (!!staffId && (staffId === row.createdBy || staffId === row.holderStaffId));
}

function Envelope({
  unit,
  row,
  actions,
  today,
  onSaved,
  onHold,
}: {
  unit: string;
  row: Handover;
  actions: Actions;
  today: string | undefined;
  onHold: (busy: boolean) => void;
  onSaved: (row: Handover) => void;
}) {
  const write = useHandoverChange(unit, row, onSaved, onHold);
  const [note, setNote] = useState("");
  const [recount, setRecount] = useState(false);
  const disputed = row.status === "disputed";
  const current = row.businessDate === today;
  const showDispute = disputed && !recount;
  const own = useOwnHandover(unit, row);
  return (
    <Card className="min-w-0 gap-3 p-4 wrap-anywhere">
      <h2 className="font-semibold">{row.holderName ?? m.cash_ref({ id: row.id })}</h2>
      <p>{formatDate(new Date(row.businessDate))}</p>
      {showDispute && <Dispute row={row} />}
      <fieldset disabled={write.busy} className="grid min-w-0 gap-4">
        {actions.canAct && canCount(row, current) && !own && (
          <BlindHandover
            disputed={disputed}
            recount={recount}
            setRecount={setRecount}
            submit={write.submit}
          />
        )}
        {showDispute && current && actions.canCorrect && !!row.correctionLines?.length && (
          <Correction lines={row.correctionLines} submit={write.submit} disabled={write.busy} />
        )}
        {showDispute && actions.canResolve && !own && (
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

function Correction({
  lines,
  submit,
  disabled,
}: {
  lines: NonNullable<Handover["correctionLines"]>;
  submit: ReturnType<typeof useHandoverChange>["submit"];
  disabled: boolean;
}) {
  const [correct, setCorrect] = useState<number | null>(null);
  const [line, setLine] = useState("");
  const [reason, setReason] = useState("");
  const valid =
    lines.some((item) => item.depositLineId === line) &&
    correct !== null &&
    correct >= 0 &&
    correct <= maxCorrection &&
    reason.trim().length >= 10;
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        if (valid) submit({ depositLineId: line, correctAmount: correct, reason: reason.trim() });
      }}
    >
      <Field label={m.cash_line()}>
        <Select
          required
          disabled={disabled}
          placeholder={m.cash_choose_receipt()}
          value={line || undefined}
          onValueChange={setLine}
          options={lines.map((item) => ({
            value: item.depositLineId,
            label: item.receiptNumber + " · " + formatRupiah(item.amount),
          }))}
        />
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
      <Button type="submit" disabled={!valid}>
        {m.cash_correct()}
      </Button>
    </form>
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
      {row.counts?.map((c, i) => (
        <p key={c.countedAt}>
          {m.cash_count_number({ number: i + 1 })} · {formatRupiah(c.countedAmount)}
        </p>
      ))}
    </>
  );
}

function BlindHandover({
  disputed,
  recount,
  setRecount,
  submit,
}: {
  disputed: boolean;
  recount: boolean;
  setRecount: (value: boolean) => void;
  submit: ReturnType<typeof useHandoverChange>["submit"];
}) {
  const [amount, setAmount] = useState<number | null>(null);
  if (disputed && !recount)
    return (
      <Button type="button" onClick={() => setRecount(true)}>
        {m.closing_count_recount()}
      </Button>
    );
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        if (amount !== null) submit({ countedAmount: amount });
      }}
    >
      <Field label={m.handover_amount()}>
        <RupiahInput value={amount ?? 0} onValueChange={setAmount} />
      </Field>
      <Button variant="primary" type="submit" disabled={amount === null}>
        {recount ? m.closing_count_recount() : m.handover_compare()}
      </Button>
      {recount && (
        <Button
          type="button"
          onClick={() => {
            setAmount(null);
            setRecount(false);
          }}
        >
          {m.account_cancel()}
        </Button>
      )}
    </form>
  );
}
