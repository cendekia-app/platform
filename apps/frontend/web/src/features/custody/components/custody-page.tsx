import type { CashDifference, CustodyAccount } from "@cendekia/api-client/finance";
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
import { ArrowsLeftRightIcon, CheckIcon, HandCoinsIcon, PlusIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { Notice } from "~/components/feedback/notice";
import { Block, Page, PageHeader } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { NotFoundScreen } from "~/components/states/not-found-screen";
import { useCashRows } from "~/hooks/use-cash-write";

import { useAccounts, useCustodyChange, useShortages, useTransfers } from "../hooks/use-custody";
import { ClassCounts, HolderStatus } from "./holder-status";

type Grants = {
  loading?: boolean;
  read: boolean;
  readClassReceipts?: boolean;
  readHandovers?: boolean;
  bank: boolean;
  transfer: boolean;
  settle: boolean;
  handover: boolean;
  history: boolean;
  staffBalances: boolean;
};

export function CustodyPage({
  unit,
  grants,
  loading = false,
}: {
  unit: string | null;
  grants: Grants;
  loading?: boolean;
}) {
  if (loading || grants.loading) {
    return (
      <Page>
        <PageHeader title={m.cash_title()} />
        <Block>
          <SkeletonGroup label={m.shell_nav_loading()} className="grid gap-4">
            <Skeleton className="h-40 rounded-xl" />
          </SkeletonGroup>
        </Block>
      </Page>
    );
  }
  if (!unit || !grants.read) return <NotFoundScreen />;
  return (
    <Page>
      <PageHeader title={m.cash_title()} />
      <Block>
        <div key={unit} className="grid min-w-0 gap-4 wrap-anywhere">
          <Accounts unit={unit} grants={grants} />
          {grants.readClassReceipts && <ClassCounts unit={unit} />}
          {grants.bank && <Bank unit={unit} />}
          {grants.settle && <Shortages unit={unit} />}
          {grants.history && <History unit={unit} />}
        </div>
      </Block>
    </Page>
  );
}

function Accounts({ unit, grants }: { unit: string; grants: Grants }) {
  const query = useAccounts(unit);
  const write = useCustodyChange(unit);
  if (query.isPending) return <Skeleton className="h-40 rounded-xl" />;
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  const rows = query.data;
  const active = rows.filter((a) => a.status === "active");
  return (
    <>
      <Card className="gap-3 p-4 sm:p-5">
        {!rows.length && <p className="text-sm text-muted-foreground">{m.cash_accounts_empty()}</p>}
        <div className="divide-y">
          {rows.map((a) => (
            <div
              key={a.id}
              className="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-0 last:pb-0"
            >
              <div className="grid min-w-0 gap-1">
                <div className="flex flex-wrap items-center gap-2">
                  <strong className="font-semibold text-foreground">{a.label}</strong>
                  {a.status === "closed" && (
                    <Badge tone="neutral">{m.savings_accounts_status_closed()}</Badge>
                  )}
                </div>
                {a.bankName && (
                  <div className="flex flex-wrap items-center gap-x-2 text-sm text-muted-foreground">
                    <span>{a.bankName}</span>
                    <span className="tabular">•••• {a.accountNumberLast4}</span>
                  </div>
                )}
              </div>
              <div className="flex flex-wrap items-center gap-3">
                {a.kind === "staff" && grants.staffBalances && a.balance === undefined ? (
                  <Badge tone="warning">{m.savings_movement_pending()}</Badge>
                ) : (
                  a.balance !== undefined &&
                  (a.kind !== "staff" || grants.staffBalances) && (
                    <span className="font-semibold text-foreground tabular">
                      {formatRupiah(a.balance)}
                    </span>
                  )
                )}
                {grants.handover && a.kind === "staff" && a.status === "active" && (
                  <Button
                    variant="primary"
                    className="pointer-coarse:min-h-11"
                    disabled={write.busy}
                    onClick={() => write.submit({ custodyAccountId: a.id })}
                  >
                    <HandCoinsIcon aria-hidden />
                    {m.cash_hand_over()}
                  </Button>
                )}
              </div>
            </div>
          ))}
        </div>
        {write.data && grants.readHandovers ? (
          <HolderStatus unit={unit} id={write.data} />
        ) : (
          <Result write={write} />
        )}
      </Card>
      {grants.transfer &&
        active.some((a) => a.kind === "safe") &&
        active.some((a) => a.kind === "bank") && <Transfer rows={active} unit={unit} />}
    </>
  );
}

function Result({ write }: { write: ReturnType<typeof useCustodyChange> }) {
  return write.data ? (
    <output className="block">
      <Notice tone="success" title={m.cash_saved()} />
    </output>
  ) : (
    <CashWriteState write={write} />
  );
}

function Bank({ unit }: { unit: string }) {
  const [label, setLabel] = useState("");
  const [bankName, setBank] = useState("");
  const [last, setLast] = useState("");
  const write = useCustodyChange(unit, () => {
    setLabel("");
    setBank("");
    setLast("");
  });
  return (
    <Card className="gap-3 p-4 sm:p-5">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          write.submit({ bank: { label, bankName, accountNumberLast4: last } });
        }}
      >
        <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
          <legend className="pb-2 text-base font-semibold text-foreground">
            {m.cash_bank_add()}
          </legend>
          <Field label={m.cash_label()}>
            <Input
              required
              maxLength={60}
              value={label}
              onChange={(e) => setLabel(e.target.value)}
            />
          </Field>
          <Field label={m.cash_bank()}>
            <Input
              required
              maxLength={60}
              minLength={2}
              value={bankName}
              onChange={(e) => setBank(e.target.value)}
            />
          </Field>
          <Field label={m.cash_last()}>
            <Input
              required
              maxLength={4}
              inputMode="numeric"
              pattern="[0-9]{4}"
              value={last}
              onChange={(e) => setLast(e.target.value)}
            />
          </Field>
          <div className="pt-1">
            <Button variant="primary" type="submit" className="pointer-coarse:min-h-11">
              <PlusIcon aria-hidden />
              {m.cash_bank_add()}
            </Button>
          </div>
        </fieldset>
      </form>
      <Result write={write} />
    </Card>
  );
}

function Transfer({ unit, rows }: { unit: string; rows: CustodyAccount[] }) {
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [amount, setAmount] = useState(0);
  const [reference, setReference] = useState("");
  const write = useCustodyChange(unit, () => {
    setAmount(0);
    setReference("");
    setFrom("");
    setTo("");
  });
  const options = rows
    .filter((a) => a.kind !== "staff")
    .map((a) => ({ value: a.id, label: a.label, kind: a.kind }));
  const source = options.find((a) => a.value === from);
  const targets = options.filter((a) => source && source.kind !== a.kind);
  return (
    <Card className="gap-3 p-4 sm:p-5">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (targets.some((a) => a.value === to))
            write.submit({ transfer: { amount, reference, fromAccountId: from, toAccountId: to } });
        }}
      >
        <fieldset className="grid min-w-0 gap-3" disabled={write.busy}>
          <legend className="pb-2 text-base font-semibold text-foreground">
            {m.cash_transfer()}
          </legend>
          <Field label={m.cash_from()}>
            <Select
              disabled={write.busy}
              value={from || undefined}
              options={options}
              onValueChange={(id) => {
                setFrom(id);
                setTo("");
              }}
            />
          </Field>
          <Field label={m.cash_to()}>
            <Select
              disabled={write.busy || !source}
              value={to || undefined}
              options={targets}
              onValueChange={setTo}
            />
          </Field>
          <Field label={m.cash_amount()}>
            <RupiahInput value={amount} onValueChange={setAmount} />
          </Field>
          <Field label={m.cash_reference()}>
            <Input
              required
              maxLength={40}
              value={reference}
              onChange={(e) => setReference(e.target.value)}
            />
          </Field>
          <div className="pt-1">
            <Button
              variant="primary"
              type="submit"
              className="pointer-coarse:min-h-11"
              disabled={!to || !amount}
            >
              <ArrowsLeftRightIcon aria-hidden />
              {m.cash_transfer()}
            </Button>
          </div>
        </fieldset>
      </form>
      <Result write={write} />
    </Card>
  );
}

function Shortages({ unit }: { unit: string }) {
  const query = useShortages(unit);
  const { rows, hold } = useCashRows(query.data ?? []);
  return (
    <>
      {query.isPending && <Skeleton className="h-24 rounded-xl" />}
      {query.isError && <ErrorState onRetry={() => void query.refetch()} />}
      {rows.map((row) => (
        <Settlement
          key={row.id + ":" + row.version}
          unit={unit}
          row={row}
          onHold={(busy) => hold(row, busy)}
        />
      ))}
    </>
  );
}

function Settlement({
  unit,
  row,
  onHold,
}: {
  unit: string;
  row: CashDifference;
  onHold: (busy: boolean) => void;
}) {
  const [amount, setAmount] = useState(0);
  const write = useCustodyChange(unit, undefined, onHold);
  return (
    <Card className="gap-3 p-4 sm:p-5">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <h2 className="text-base font-semibold text-foreground">{m.cash_outstanding()}</h2>
        <strong className="text-base font-semibold text-warning tabular">
          {formatRupiah(row.outstandingAmount)}
        </strong>
      </div>
      <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
        <span>{formatDate(new Date(row.businessDate))}</span>
        {row.holderStaffId && <span>{row.holderStaffId}</span>}
      </div>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          write.submit({ shortage: row, amount });
        }}
      >
        <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
          <Field label={m.cash_amount()}>
            <RupiahInput value={amount} onValueChange={setAmount} />
          </Field>
          <div>
            <Button
              type="submit"
              variant="secondary"
              className="pointer-coarse:min-h-11"
              disabled={!amount || amount > row.outstandingAmount}
            >
              <CheckIcon aria-hidden />
              {m.cash_settle()}
            </Button>
          </div>
        </fieldset>
      </form>
      <Result write={write} />
    </Card>
  );
}

function History({ unit }: { unit: string }) {
  const query = useTransfers(unit);
  if (query.isPending) return <Skeleton className="h-20 rounded-xl" />;
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  return (
    <Card className="gap-3 p-4 sm:p-5">
      <h2 className="text-base font-semibold text-foreground">{m.cash_transfers()}</h2>
      {!query.data.length && <p className="text-sm text-muted-foreground">{m.cash_none()}</p>}
      {query.data.length > 0 && (
        <ul className="divide-y text-sm">
          {query.data.map((t) => (
            <li
              key={t.id}
              className="flex flex-wrap items-center justify-between gap-2 py-2.5 first:pt-0 last:pb-0"
            >
              <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                <span className="text-muted-foreground">
                  {formatDate(new Date(t.businessDate))}
                </span>
                <Badge tone="neutral">
                  {t.kind === "safe_to_bank" ? m.cash_safe_to_bank() : m.cash_bank_to_safe()}
                </Badge>
                <span className="text-muted-foreground">{t.reference}</span>
              </div>
              <span className="font-semibold text-foreground tabular">
                {formatRupiah(t.amount)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
