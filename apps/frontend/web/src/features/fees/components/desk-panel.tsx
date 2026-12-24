import type { FeePayment } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { PlusIcon } from "@heroicons/react/20/solid";
import { useQueries, useQuery } from "@tanstack/react-query";
import { parseAsString, useQueryState } from "nuqs";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { findStudents, owedBy, recordPayment, student } from "../hooks/fees-api";
import { fits, split, sum, type Edits } from "../model/payment";
import { useRefresh } from "./fee-list";
import { MoneySource, sourceBody, startSource } from "./money-source";
import { PaymentDone, type Saved } from "./payment-done";
import { PupilBills } from "./pupil-bills";
import { RecordAgain } from "./record-again";
import { TenderedCash } from "./tendered-cash";

type Pupil = { person: Found; edits: Edits };
const mostPupils = 6;

/** The counter: find the child, take the money, hand over the receipt. Brothers and sisters pay in one go. */
export function DeskPanel({ unit, bank }: { unit: string; bank: boolean }) {
  const [replaces, setReplaces] = useQueryState("replaces", parseAsString);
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
      <PaymentDone
        unit={unit}
        saved={saved}
        onNext={() => {
          setSaved(undefined);
          setRound((now) => now + 1);
        }}
      />
    );
  if (replaces !== null)
    return (
      <RecordAgain
        unit={unit}
        receiptId={replaces}
        onLeave={() => void setReplaces(null)}
        onSaved={(result) => {
          void setReplaces(null);
          setSaved(result);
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
          <PupilBills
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
