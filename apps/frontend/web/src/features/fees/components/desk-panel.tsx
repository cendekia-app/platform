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
import { useState, type ReactNode } from "react";

import { FormError } from "~/api/errors";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { Facts } from "~/components/display/fact-list";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { ignoreHeldEnter } from "~/lib/held-enter";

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

/** What each pupil owes and how much of it is paid now. */
function useShares(unit: string, pupils: Pupil[]) {
  const bills = useQueries({
    queries: pupils.map(({ person }) => ({
      queryKey: ["fees", unit, "owed", person.id],
      queryFn: () => owedBy(unit, person.id),
      gcTime: 0,
    })),
  });
  const lines = pupils.map(({ person, edits }, index) => ({
    studentId: person.id,
    bills: bills[index]?.data?.items ?? [],
    edits,
  }));
  const paying = split(lines);
  const total = sum(paying.map(({ amount }) => amount));
  return { bills, lines, paying, total };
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
  const { bills, lines, paying, total } = useShares(unit, pupils);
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
      onKeyDownCapture={ignoreHeldEnter}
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
          <FindPupil
            unit={unit}
            pupils={pupils}
            onPick={(person) => {
              setAdding(false);
              update([...pupils, { person, edits: {} }]);
            }}
          />
        ) : (
          pupils.length < mostPupils && (
            <AddPupil
              hint={pupils.length === 1}
              disabled={command.busy}
              onAdd={() => setAdding(true)}
            />
          )
        )}
      </div>
      {pupils.length > 0 && (
        <Total
          total={total}
          shares={pupils.map(({ person }) => ({
            name: person.name,
            amount: paying.find((row) => row.studentId === person.id)?.amount ?? 0,
          }))}
          ready={total > 0 && fits(lines)}
          busy={command.busy}
          failure={command.failure}
        >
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
        </Total>
      )}
    </form>
  );
}

function FindPupil({
  unit,
  pupils,
  onPick,
}: {
  unit: string;
  pupils: Pupil[];
  onPick: (person: Found) => void;
}) {
  return (
    <Card pad className="gap-4">
      {pupils.length === 0 && <Intro />}
      <PersonPicker
        source={["fees", unit]}
        find={async (term) =>
          (await findStudents(unit, term)).filter(
            ({ id }) => !pupils.some(({ person }) => person.id === id),
          )
        }
        label={m.fee_student()}
        placeholder={m.fee_search_student()}
        onPick={(person) => person && onPick(person)}
      />
    </Card>
  );
}

function Intro() {
  return (
    <div className="flex flex-col gap-1">
      <h2 className="text-base font-semibold">{m.fee_desk_intro()}</h2>
      <p className="text-sm text-muted-foreground">{m.fee_desk_intro_note()}</p>
    </div>
  );
}

function AddPupil({
  hint,
  disabled,
  onAdd,
}: {
  hint: boolean;
  disabled: boolean;
  onAdd: () => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
      <Button disabled={disabled} onClick={onAdd}>
        <PlusIcon aria-hidden />
        {m.fee_add_student()}
      </Button>
      {hint && <span className="text-sm text-muted-foreground">{m.fee_add_student_hint()}</span>}
    </div>
  );
}

/** What the family pays now, where the money comes from, and the one button that records it. */
function Total({
  total,
  shares,
  ready,
  busy,
  failure,
  children,
}: {
  total: number;
  shares: { name: string; amount: number }[];
  ready: boolean;
  busy: boolean;
  failure: string | undefined;
  children: ReactNode;
}) {
  return (
    <Card pad className="gap-5 @4xl:sticky @4xl:top-4">
      <div className="flex flex-col gap-1">
        <span className="text-sm text-muted-foreground">{m.fee_total_due()}</span>
        <output className="text-2xl font-semibold tabular">{formatRupiah(total)}</output>
      </div>
      {shares.length > 1 && (
        <Facts
          className="-my-2"
          items={shares.map(({ name, amount }) => ({ label: name, value: formatRupiah(amount) }))}
        />
      )}
      <fieldset disabled={busy} className="flex min-w-0 flex-col gap-5">
        {children}
      </fieldset>
      <div>
        <Button className="w-full" type="submit" variant="primary" disabled={!ready} loading={busy}>
          {m.fee_save_payment()}
        </Button>
        <Failure text={failure} />
      </div>
    </Card>
  );
}
