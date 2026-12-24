import type { FeeInvoice, FeePayment } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { CheckCircleIcon, PlusIcon } from "@heroicons/react/20/solid";
import { useQueries, useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useEffect, useRef, useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { findStudents, owedBy, recordPayment, student } from "../hooks/fees-api";
import { amounts, fits, split, sum, type Edits } from "../model/payment";
import { shortDay } from "../model/periods";
import { useRefresh } from "./fee-list";
import { MoneySource, sourceBody, startSource } from "./money-source";
import { PrintButton } from "./print-button";
import { TenderedCash } from "./tendered-cash";

type Pupil = { person: Found; edits: Edits };
type Saved = { payments: FeePayment[]; names: Map<string, string> };
const mostPupils = 6;

/** The counter: find the child, take the money, hand over the receipt. Brothers and sisters pay in one go. */
export function DeskPanel({ unit, bank }: { unit: string; bank: boolean }) {
  const [saved, setSaved] = useState<Saved>();
  // A new payment starts from an empty form, so nothing of the last family is left on the screen.
  const [round, setRound] = useState(0);
  const [asked, setAsked] = useQueryState("student", parseAsString);
  const start = useQuery({
    queryKey: ["fees", unit, "student", asked],
    queryFn: () => student(unit, asked ?? ""),
    enabled: asked !== null,
    gcTime: 0,
  });
  if (saved)
    return (
      <Done
        unit={unit}
        saved={saved}
        onNext={() => {
          setSaved(undefined);
          setRound((now) => now + 1);
        }}
      />
    );
  if (asked !== null && start.isPending) return <Skeleton className="h-64 rounded-xl" />;
  return (
    <Counter
      key={`${round}-${start.data?.id ?? ""}`}
      unit={unit}
      bank={bank}
      first={start.data}
      onSaved={(result) => {
        void setAsked(null);
        setSaved(result);
      }}
    />
  );
}

function Counter({
  unit,
  bank,
  first,
  onSaved,
}: {
  unit: string;
  bank: boolean;
  first: Found | undefined;
  onSaved: (saved: Saved) => void;
}) {
  const refresh = useRefresh(unit);
  const [pupils, setPupils] = useState<Pupil[]>(first ? [{ person: first, edits: {} }] : []);
  const [adding, setAdding] = useState(false);
  const [source, setSource] = useState(startSource);
  const { errors, check, clear } = useFormCheck();
  const bills = useQueries({
    queries: pupils.map(({ person }) => ({
      queryKey: ["fees", unit, "owed", person.id],
      queryFn: () => owedBy(unit, person.id),
      gcTime: 0,
    })),
  });
  const lines = pupils.map(({ person, edits }, index) => ({
    studentId: person.id,
    bills: bills[index]?.data ?? [],
    edits,
  }));
  const paying = split(lines);
  const total = sum(paying.map(({ amount }) => amount));
  const command = useCommand<undefined, FeePayment[]>({
    send: (key) => {
      if (!paying.length) throw new FormError(m.fee_nothing_picked());
      if (!fits(lines)) throw new FormError(m.fee_pay_limit());
      return recordPayment(unit, key, {
        ...sourceBody(source),
        totalAmount: total,
        pupils: paying,
      });
    },
    done: (payments) => {
      refresh();
      onSaved({ payments, names: new Map(pupils.map(({ person }) => [person.id, person.name])) });
    },
  });
  const changed = () => {
    clear();
    command.changed();
  };
  const update = (next: Pupil[]) => {
    changed();
    setPupils(next);
  };
  const searching = pupils.length === 0 || adding;
  return (
    <form
      className="grid items-start gap-3 @4xl:grid-cols-[minmax(0,1fr)_22rem]"
      autoComplete="off"
      noValidate
      onSubmit={(event) => {
        event.preventDefault();
        if (check(event.currentTarget)) command.run(undefined);
      }}
    >
      <div className="grid min-w-0 gap-3">
        {pupils.map(({ person, edits }, index) => (
          <Bills
            key={person.id}
            person={person}
            query={bills[index]}
            edits={edits}
            only={pupils.length === 1}
            disabled={command.busy}
            onEdit={(id, amount) =>
              update(
                pupils.map((row) =>
                  row.person.id === person.id
                    ? { ...row, edits: { ...row.edits, [id]: amount } }
                    : row,
                ),
              )
            }
            onRemove={() => update(pupils.filter((row) => row.person.id !== person.id))}
          />
        ))}
        {searching ? (
          <Card className="gap-4 p-4 sm:p-5">
            {pupils.length === 0 && (
              <div className="flex flex-col gap-1">
                <h2 className="text-base font-semibold">{m.fee_desk_intro()}</h2>
                <p className="text-sm text-muted-foreground">{m.fee_desk_intro_note()}</p>
              </div>
            )}
            <PersonPicker
              source={["fees", unit]}
              find={async (term) =>
                (await findStudents(unit, term)).filter(
                  ({ id }) => !pupils.some(({ person }) => person.id === id),
                )
              }
              label={m.fee_student()}
              placeholder={m.fee_search_student()}
              onPick={(person) => {
                if (!person) return;
                setAdding(false);
                update([...pupils, { person, edits: {} }]);
              }}
            />
          </Card>
        ) : (
          pupils.length < mostPupils && (
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <Button disabled={command.busy} onClick={() => setAdding(true)}>
                <PlusIcon aria-hidden />
                {m.fee_add_student()}
              </Button>
              {pupils.length === 1 && (
                <span className="text-sm text-muted-foreground">{m.fee_add_student_hint()}</span>
              )}
            </div>
          )
        )}
      </div>
      {pupils.length > 0 && (
        <Card className="gap-5 p-4 sm:p-5 @4xl:sticky @4xl:top-4">
          <div className="flex flex-col gap-1">
            <span className="text-sm text-muted-foreground">{m.fee_total_due()}</span>
            <output className="text-2xl font-semibold tabular">{formatRupiah(total)}</output>
          </div>
          {pupils.length > 1 && (
            <Facts
              className="-my-2"
              items={pupils.map(({ person }) => ({
                label: person.name,
                value: formatRupiah(paying.find((row) => row.studentId === person.id)?.amount ?? 0),
              }))}
            />
          )}
          <fieldset disabled={command.busy} className="flex min-w-0 flex-col gap-5">
            <MoneySource
              unit={unit}
              source={source}
              bank={bank}
              errors={errors}
              onChange={(patch) => {
                changed();
                setSource((now) => ({ ...now, ...patch }));
              }}
            />
            {source.channel === "cash" && <TenderedCash due={total} />}
          </fieldset>
          <div>
            <Button
              className="w-full"
              type="submit"
              variant="primary"
              disabled={!total || !fits(lines)}
              loading={command.busy}
            >
              {m.fee_save_payment()}
            </Button>
            <Failure text={command.failure} />
          </div>
        </Card>
      )}
    </form>
  );
}

function Bills({
  person,
  query,
  edits,
  only,
  disabled,
  onEdit,
  onRemove,
}: {
  person: Found;
  query: { data?: FeeInvoice[]; isPending: boolean; error: Error | null } | undefined;
  edits: Edits;
  /** The one pupil on the desk is swapped for another; one of several is taken off. */
  only: boolean;
  disabled: boolean;
  onEdit: (id: string, amount: number | null) => void;
  onRemove: () => void;
}) {
  const rows = query?.data ?? [];
  const paid = amounts(rows, edits);
  return (
    <Card>
      <header className="flex items-center gap-3 border-b px-4 py-3">
        <Avatar name={person.name} size="sm" aria-hidden="true" />
        <h2 className="min-w-0 flex-1 truncate text-base font-semibold">{person.name}</h2>
        <Button
          variant="ghost"
          disabled={disabled}
          aria-label={only ? undefined : m.fee_remove_student({ name: person.name })}
          onClick={onRemove}
        >
          {only ? m.fee_change_student() : m.fee_remove()}
        </Button>
      </header>
      {query?.error ? (
        <p role="alert" className="p-4 text-sm text-destructive-ink">
          {errorMessage(query.error)}
        </p>
      ) : query?.isPending ? (
        <div className="p-4">
          <Skeleton className="h-16" />
        </div>
      ) : rows.length === 0 ? (
        <output className="p-4 text-sm text-muted-foreground">{m.fee_no_bills()}</output>
      ) : (
        <ul className="divide-y">
          {rows.map((bill) => (
            <BillRow
              key={bill.id}
              bill={bill}
              amount={paid[bill.id]}
              disabled={disabled}
              onEdit={(amount) => onEdit(bill.id, amount)}
            />
          ))}
        </ul>
      )}
    </Card>
  );
}

function BillRow({
  bill,
  amount,
  disabled,
  onEdit,
}: {
  bill: FeeInvoice;
  /** Undefined when this bill is not being paid now. */
  amount: number | undefined;
  disabled: boolean;
  onEdit: (amount: number | null) => void;
}) {
  const over = amount !== undefined && amount > bill.balance;
  return (
    <li className="flex flex-col gap-3 px-4 py-3 @xl:flex-row @xl:items-center">
      <label className="flex min-h-11 min-w-0 flex-1 cursor-pointer items-center gap-3">
        <Checkbox
          disabled={disabled}
          checked={amount !== undefined}
          aria-label={m.fee_pay_pick({ title: bill.title })}
          onCheckedChange={(on) => onEdit(on === true ? bill.balance : null)}
        />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium">{bill.title}</span>
          <span
            className={
              bill.overdueDays > 0 ? "text-xs text-warning-ink" : "text-xs text-muted-foreground"
            }
          >
            {bill.overdueDays > 0
              ? m.fee_days_late({ days: bill.overdueDays })
              : m.fee_due_on({ date: shortDay(bill.dueOn) })}
          </span>
        </span>
        <span className="flex shrink-0 flex-col items-end text-sm tabular">
          <span className="font-medium">{formatRupiah(bill.balance)}</span>
          {bill.paidAmount > 0 && (
            <span className="text-xs text-muted-foreground">{m.fee_status_partial()}</span>
          )}
        </span>
      </label>
      {amount !== undefined && (
        <div className="flex flex-col gap-1 pl-7 @xl:w-40 @xl:pl-0">
          <RupiahInput
            aria-label={m.fee_pay_amount_for({ title: bill.title })}
            aria-invalid={over || undefined}
            disabled={disabled}
            value={amount}
            onValueChange={onEdit}
          />
          {over && (
            <span role="alert" className="text-xs text-destructive-ink">
              {m.fee_pay_too_much()}
            </span>
          )}
        </div>
      )}
    </li>
  );
}

function Done({ unit, saved, onNext }: { unit: string; saved: Saved; onNext: () => void }) {
  const title = useRef<HTMLHeadingElement>(null);
  useEffect(() => title.current?.focus(), []);
  const { payments, names } = saved;
  return (
    <Card className="mx-auto w-full max-w-xl gap-6 p-5 sm:p-6">
      <div className="flex flex-col items-center gap-2 text-center">
        <CheckCircleIcon aria-hidden className="size-10 text-success" />
        <h2 ref={title} tabIndex={-1} className="text-lg font-semibold outline-none">
          {m.fee_payment_saved()}
        </h2>
        <strong className="text-2xl font-semibold tabular">
          {formatRupiah(sum(payments.map(({ amount }) => amount)))}
        </strong>
      </div>
      <ul className="divide-y rounded-lg border">
        {payments.map((payment) => (
          <li key={payment.id} className="flex flex-wrap items-center gap-3 px-3 py-3 text-sm">
            <span className="flex min-w-0 flex-1 basis-40 flex-col">
              <span className="truncate font-medium">{names.get(payment.studentId)}</span>
              <span className="text-muted-foreground tabular">{formatRupiah(payment.amount)}</span>
            </span>
            <PrintButton unit={unit} id={payment.receiptId} />
          </li>
        ))}
      </ul>
      <Button variant="primary" onClick={onNext}>
        {m.fee_new_payment()}
      </Button>
    </Card>
  );
}
