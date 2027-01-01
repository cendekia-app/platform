import type { FeePayment, FeeReceipt } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { ignoreHeldEnter } from "~/lib/held-enter";

import { findStudents, owedBy, receipt, recordAgain } from "../hooks/fees-api";
import { fits, pickedOnly, split, type Edits } from "../model/payment";
import { useRefresh } from "./fee-list";
import type { Saved } from "./payment-done";
import { PupilBills } from "./pupil-bills";

type Leaving = { onLeave: () => void; onSaved: (saved: Saved) => void };

/** Puts the money of a corrected payment on the right bills. The amount is fixed: no money changes hands here. */
export function RecordAgain({
  unit,
  receiptId,
  ...leaving
}: { unit: string; receiptId: string } & Leaving) {
  const query = useQuery({
    queryKey: ["fees", unit, "receipt", receiptId],
    queryFn: () => receipt(unit, receiptId),
    gcTime: 0,
  });
  const startOver = <Button onClick={leaving.onLeave}>{m.fee_new_payment()}</Button>;
  const done = query.data && !query.data.awaitsReplacement && (
    <Card>
      <EmptyState title={m.fee_again_done()} action={startOver} />
    </Card>
  );
  return (
    <ListState query={query} explain={errorMessage} empty={done}>
      {(held) => <Again unit={unit} held={held} {...leaving} />}
    </ListState>
  );
}

function Again({ unit, held, onLeave, onSaved }: { unit: string; held: FeeReceipt } & Leaving) {
  const refresh = useRefresh(unit);
  const [person, setPerson] = useState<Found | undefined>(
    held.studentId ? { id: held.studentId, name: held.studentDisplay ?? "" } : undefined,
  );
  const [edits, setEdits] = useState<Edits>({});
  const bills = useQuery({
    queryKey: ["fees", unit, "owed", person?.id],
    queryFn: () => owedBy(unit, person?.id ?? ""),
    enabled: !!person,
    gcTime: 0,
  });
  const rows = bills.data?.items ?? [];
  const lines = person
    ? [{ studentId: person.id, bills: rows, edits: pickedOnly(rows, edits) }]
    : [];
  const [pupil] = split(lines);
  const left = held.amount - (pupil?.amount ?? 0);
  const command = useCommand<undefined, FeePayment>({
    send: (key) => {
      if (!pupil) throw new Error("recordAgain");
      return recordAgain(unit, key, held, pupil);
    },
    done: (payment) => {
      refresh();
      onSaved({ payments: [payment], names: new Map([[payment.studentId, person?.name ?? ""]]) });
    },
  });
  const choose = (next: Found | undefined) => {
    command.changed();
    setEdits({});
    setPerson(next);
  };
  return (
    <div className="grid items-start gap-3 @4xl:grid-cols-[minmax(0,1fr)_22rem]">
      {person ? (
        <PupilBills
          person={person}
          query={bills}
          edits={pickedOnly(rows, edits)}
          only
          disabled={command.busy}
          onEdit={(id, amount) => {
            command.changed();
            const fresh = amount !== null && typeof edits[id] !== "number";
            setEdits({ ...edits, [id]: fresh ? Math.min(amount, Math.max(left, 0)) : amount });
          }}
          onRemove={() => choose(undefined)}
        />
      ) : (
        <Card pad>
          <PersonPicker
            source={["fees", unit]}
            find={(term) => findStudents(unit, term)}
            label={m.fee_student()}
            placeholder={m.fee_search_student()}
            onPick={(found) => found && choose(found)}
          />
        </Card>
      )}
      <Card pad className="gap-5 @4xl:sticky @4xl:top-4">
        <div className="flex flex-col gap-1">
          <h2 className="text-sm text-muted-foreground">{m.fee_again_title()}</h2>
          <strong className="text-2xl font-semibold tabular">{formatRupiah(held.amount)}</strong>
          <p className="text-sm text-muted-foreground">
            {m.fee_again_note({ number: held.number })}
          </p>
        </div>
        <output className="text-sm font-medium tabular">
          {left > 0
            ? m.fee_again_left({ amount: formatRupiah(left) })
            : left < 0
              ? m.fee_again_over({ amount: formatRupiah(-left) })
              : m.fee_again_fits()}
        </output>
        <div>
          <div className="flex gap-2">
            <Button variant="ghost" disabled={command.busy} onClick={onLeave}>
              {m.fee_back()}
            </Button>
            <Button
              className="flex-1"
              variant="primary"
              disabled={left !== 0 || !fits(lines)}
              loading={command.busy}
              onKeyDown={ignoreHeldEnter}
              onClick={() => command.run(undefined)}
            >
              {m.fee_again()}
            </Button>
          </div>
          <Failure text={command.failure} />
        </div>
      </Card>
    </div>
  );
}
