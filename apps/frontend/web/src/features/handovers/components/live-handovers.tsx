import type { Handover } from "@cendekia/api-client/finance";
import { correctHandoverDepositBodyCorrectAmountMax as maxCorrection } from "@cendekia/contracts/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import {
  ArrowRightIcon,
  ArrowsCounterClockwiseIcon,
  CheckCircleIcon,
  EyeSlashIcon,
  HandCoinsIcon,
  PencilSimpleIcon,
  ScalesIcon,
} from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";
import { useMemo, useState } from "react";

import { Notice } from "~/components/feedback/notice";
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

const headerClosingAction = (
  <Button variant="secondary" className="pointer-coarse:min-h-11" asChild>
    <Link to="/savings/closing" search={true}>
      {m.handover_close_day()}
      <ArrowRightIcon aria-hidden />
    </Link>
  </Button>
);

function HandoverList({ unit, ...actions }: Actions & { unit: string }) {
  const query = useLiveHandovers(unit);
  const day = useBusinessDay(unit);
  const [notice, setNotice] = useState("");
  const { rows, hold } = useCashRows<DatedRow>(
    query.data?.pages.flatMap((page) =>
      page.items.map((row) => ({ ...row, today: day.data?.today })),
    ) ?? [],
  );
  const today = day.data?.today;
  const headerMeta = useMemo(
    () => (today ? [formatDate(new Date(today), { weekday: true })] : []),
    [today],
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_handovers()} meta={headerMeta} actions={headerClosingAction} />
      <Block>
        <div className="grid min-w-0 gap-4">
          {notice && (
            <output className="block">
              <Notice tone="success" title={notice} />
            </output>
          )}
          {query.isPending ? (
            <SkeletonGroup label={m.shell_nav_loading()} className="grid gap-3">
              <Skeleton className="h-28 rounded-xl" />
              <Skeleton className="h-28 rounded-xl" />
            </SkeletonGroup>
          ) : null}
          {query.isError && <ErrorState onRetry={() => void query.refetch()} />}
          {query.isSuccess && !rows.length && (
            <Card className="items-start gap-3 p-5">
              <p className="text-sm text-muted-foreground">{m.handover_empty()}</p>
              <Button variant="secondary" className="pointer-coarse:min-h-11" asChild>
                <Link to="/savings/closing" search={true}>
                  {m.handover_close_day()}
                  <ArrowRightIcon aria-hidden />
                </Link>
              </Button>
            </Card>
          )}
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
            <div>
              <Button
                variant="secondary"
                className="pointer-coarse:min-h-11"
                disabled={query.isFetchingNextPage}
                onClick={() => void query.fetchNextPage()}
              >
                {m.kit_page_next()}
              </Button>
            </div>
          )}
        </div>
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

function EnvelopeHeader({
  row,
  disputed,
  recount,
}: {
  row: Handover;
  disputed: boolean;
  recount: boolean;
}) {
  const title = row.holderName ?? m.cash_ref({ id: row.id });
  return (
    <div className="flex flex-wrap items-start justify-between gap-3">
      <div className="flex min-w-0 items-center gap-3">
        <span
          aria-hidden
          className="grid size-9 shrink-0 place-items-center rounded-lg bg-primary-soft text-primary"
        >
          <HandCoinsIcon className="size-4.5" />
        </span>
        <div className="grid min-w-0 gap-0.5">
          <h2 className="text-base font-semibold text-foreground">{title}</h2>
          <div className="flex flex-wrap items-center gap-x-3 gap-y-0.5 text-sm text-muted-foreground">
            <span>{formatDate(new Date(row.businessDate))}</span>
            {row.classNames?.length ? <span>{row.classNames.join(", ")}</span> : null}
          </div>
        </div>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        {(!disputed || recount) && (
          <Badge tone="neutral">
            <EyeSlashIcon aria-hidden className="size-3.5" />
            {m.handover_blind()}
          </Badge>
        )}
        <Badge tone={disputed ? "warning" : "info"}>
          {disputed ? m.handover_difference() : m.handover_pending()}
        </Badge>
      </div>
    </div>
  );
}

function ResolveForm({ submit }: { submit: ReturnType<typeof useHandoverChange>["submit"] }) {
  const [note, setNote] = useState("");
  return (
    <form
      className="grid gap-3 border-t pt-4"
      onSubmit={(e) => {
        e.preventDefault();
        submit({ note });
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
      <div>
        <Button
          type="submit"
          variant="secondary"
          className="pointer-coarse:min-h-11"
          disabled={note.trim().length < 10}
        >
          <CheckCircleIcon aria-hidden />
          {m.cash_resolve()}
        </Button>
      </div>
    </form>
  );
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
  const [recount, setRecount] = useState(false);
  const disputed = row.status === "disputed";
  const current = row.businessDate === today;
  const showDispute = disputed && !recount;
  const own = useOwnHandover(unit, row);
  const showCorrection =
    showDispute && current && !!actions.canCorrect && !!row.correctionLines?.length;
  return (
    <Card className="min-w-0 gap-4 p-4 wrap-anywhere sm:p-5">
      <EnvelopeHeader row={row} disputed={disputed} recount={recount} />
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
        {showCorrection && row.correctionLines && (
          <div className="border-t pt-4">
            <Correction lines={row.correctionLines} submit={write.submit} disabled={write.busy} />
          </div>
        )}
        {showDispute && actions.canResolve && !own && <ResolveForm submit={write.submit} />}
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
            label: `${item.receiptNumber} (${formatRupiah(item.amount)})`,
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
      <div>
        <Button
          type="submit"
          variant="secondary"
          className="pointer-coarse:min-h-11"
          disabled={!valid}
        >
          <PencilSimpleIcon aria-hidden />
          {m.cash_correct()}
        </Button>
      </div>
    </form>
  );
}

function Dispute({ row }: { row: Handover }) {
  return (
    <div className="grid gap-3 rounded-lg bg-subtle p-3.5 text-sm">
      {row.differenceAmount !== undefined && (
        <strong className="font-semibold text-warning">
          {cashDifference(row.differenceAmount)}
        </strong>
      )}
      <dl className="grid gap-1.5">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <dt className="text-muted-foreground">{m.cash_expected()}</dt>
          <dd className="font-medium text-foreground tabular">
            {row.expectedAmount !== undefined
              ? formatRupiah(row.expectedAmount)
              : m.savings_movement_pending()}
          </dd>
        </div>
        {row.counts?.map((c, i) => (
          <div key={c.countedAt} className="flex flex-wrap items-baseline justify-between gap-2">
            <dt className="text-muted-foreground">{m.cash_count_number({ number: i + 1 })}</dt>
            <dd className="font-medium text-foreground tabular">{formatRupiah(c.countedAmount)}</dd>
          </div>
        ))}
      </dl>
    </div>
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
      <div>
        <Button
          type="button"
          variant="secondary"
          className="pointer-coarse:min-h-11"
          onClick={() => setRecount(true)}
        >
          <ArrowsCounterClockwiseIcon aria-hidden />
          {m.closing_count_recount()}
        </Button>
      </div>
    );
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault();
        if (amount !== null) submit({ countedAmount: amount });
      }}
    >
      <Field label={m.handover_amount()} hint={m.handover_help()}>
        <RupiahInput value={amount ?? 0} onValueChange={setAmount} />
      </Field>
      <div className="flex flex-wrap items-center gap-2">
        <Button
          variant="primary"
          type="submit"
          className="pointer-coarse:min-h-11"
          disabled={amount === null}
        >
          {recount ? <ArrowsCounterClockwiseIcon aria-hidden /> : <ScalesIcon aria-hidden />}
          {recount ? m.closing_count_recount() : m.handover_compare()}
        </Button>
        {recount && (
          <Button
            type="button"
            variant="secondary"
            className="pointer-coarse:min-h-11"
            onClick={() => {
              setAmount(null);
              setRecount(false);
            }}
          >
            {m.account_cancel()}
          </Button>
        )}
      </div>
    </form>
  );
}
