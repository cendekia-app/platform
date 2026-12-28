import type { FeeOpeningPreviewRow } from "@cendekia/api-client/finance";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { TrashIcon } from "@heroicons/react/20/solid";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { FormError } from "~/api/errors";
import { readSchoolYears } from "~/api/school-years";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { Failure, FormDialog } from "~/components/forms/form-sheet";

import { findStudents, proposeArrears } from "../hooks/fees-api";
import { arrearKinds, mostArrears, type ArrearKind } from "../model/arrear-sheet";
import { reference } from "../model/payment";
import { dayText } from "../model/periods";
import { arrearProblems, kinds, options } from "../model/words";
import { ArrearsUpload } from "./arrears-upload";
import { EvidenceField } from "./evidence-field";

type Debt = {
  /** Tells two equal lines apart on screen. */
  id: string;
  person: Found;
  kind: ArrearKind;
  label: string;
  dueOn: string;
  amount: number;
  status?: FeeOpeningPreviewRow["rowStatus"];
};
/** The same debt always gets the same reference, so entering it twice is refused. */
const oldReference = ({ kind, dueOn, label }: Debt) =>
  `${kind}-${dueOn}-${label
    .toLowerCase()
    .replaceAll(/[^a-z0-9]+/g, "-")
    .replaceAll(/^-|-$/g, "")}`.slice(0, 64);

/** Collects unpaid bills from the old books, one by one or from a spreadsheet, and proposes them together. */
export function ArrearsForm({
  unit,
  onSent,
  onClose,
}: {
  unit: string;
  onSent: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [cutoff, setCutoff] = useState(today);
  const [debts, setDebts] = useState<Debt[]>([]);
  const [person, setPerson] = useState<Found>();
  const years = useQuery({
    queryKey: ["fees", unit, "years"],
    queryFn: () => readSchoolYears(unit),
  });
  const year = years.data?.find(({ status }) => status === "active");
  return (
    <FormDialog
      title={m.fee_arrear_new()}
      description={m.fee_arrear_note()}
      submit={m.fee_send()}
      onClose={onClose}
      onSaved={() => {
        toast.success(m.fee_sent());
        onSent();
      }}
      send={async (key, form) => {
        if (!year) throw new FormError(m.fee_arrear_year());
        if (person) throw new FormError(m.fee_arrear_pending({ name: person.name }));
        if (!debts.length) throw new FormError(m.fee_arrear_empty());
        const states = await proposeArrears(unit, key, {
          cutoffOn: cutoff,
          evidence: reference(form.get("evidence") as string),
          rows: debts.map((debt) => ({
            studentId: debt.person.id,
            schoolYearId: year.id,
            underlyingKind: debt.kind,
            label: debt.label,
            legacyReference: oldReference(debt),
            originalDueOn: debt.dueOn,
            amount: debt.amount,
          })),
        });
        if (states) {
          setDebts(debts.map((debt, index) => ({ ...debt, status: states[index] })));
          throw new FormError(m.fee_arrear_fix());
        }
      }}
    >
      {(errors, changed) => (
        <>
          <Field label={m.fee_arrear_cutoff()}>
            <DatePicker
              value={cutoff}
              max={today}
              onChange={(day) => {
                changed();
                setCutoff(day);
              }}
            />
          </Field>
          <EvidenceField error={errors.evidence} />
          <ArrearsUpload
            unit={unit}
            cutoff={cutoff}
            room={mostArrears - debts.length}
            onAdd={(rows) => {
              changed();
              setDebts([
                ...debts,
                ...rows.map(({ person: owner, kind, label, dueOn, amount }) => ({
                  id: crypto.randomUUID(),
                  person: owner,
                  kind,
                  label,
                  dueOn,
                  amount,
                })),
              ]);
            }}
          />
          <DebtEntry
            key={debts.length}
            unit={unit}
            last={debts.at(-1)}
            person={person}
            onPick={(found) => {
              changed();
              setPerson(found);
            }}
            cutoff={cutoff}
            full={debts.length >= mostArrears}
            onAdd={(debt) => {
              changed();
              setDebts([...debts, debt]);
              setPerson(undefined);
            }}
          />
          {debts.length > 0 && (
            <Debts
              debts={debts}
              onRemove={(id) => {
                changed();
                setDebts(debts.filter((debt) => debt.id !== id));
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

/** What will be proposed so far, with why the server refused a line. */
function Debts({ debts, onRemove }: { debts: readonly Debt[]; onRemove: (id: string) => void }) {
  return (
    <section className="flex flex-col gap-1">
      <h3 className="flex justify-between gap-3 text-sm font-semibold">
        {m.fee_arrear_list()}
        <span className="tabular">
          {formatRupiah(debts.reduce((all, { amount }) => all + amount, 0))}
        </span>
      </h3>
      <ul className="divide-y text-sm">
        {debts.map((debt) => (
          <li key={debt.id} className="flex items-center gap-3 py-2">
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="truncate font-medium">{debt.person.name}</span>
              <span className="text-xs text-muted-foreground">
                {debt.label}, {dayText(debt.dueOn)}
              </span>
              {debt.status && debt.status !== "valid" && (
                <span className="text-xs font-medium text-destructive-ink">
                  {arrearProblems[debt.status]()}
                </span>
              )}
            </span>
            <span className="shrink-0 font-medium tabular">{formatRupiah(debt.amount)}</span>
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.fee_arrear_remove({
                name: debt.person.name,
                label: debt.label,
              })}
              onClick={() => onRemove(debt.id)}
            >
              <TrashIcon aria-hidden />
            </Button>
          </li>
        ))}
      </ul>
    </section>
  );
}

function DebtEntry({
  unit,
  cutoff,
  full,
  last,
  person,
  onPick,
  onAdd,
}: {
  unit: string;
  cutoff: string;
  full: boolean;
  /** The next pupil often owes the same bill, so its name and date stay filled in. */
  last: Debt | undefined;
  person: Found | undefined;
  onPick: (person: Found | undefined) => void;
  onAdd: (debt: Debt) => void;
}) {
  const [kind, setKind] = useState<ArrearKind>(last?.kind ?? "spp");
  const [label, setLabel] = useState(last?.label ?? "");
  const [due, setDue] = useState(last?.dueOn ?? cutoff);
  const [amount, setAmount] = useState(0);
  const [failure, setFailure] = useState<string>();
  const dueOn = due > cutoff ? cutoff : due;
  function add() {
    if (full) {
      setFailure(m.fee_arrear_full());
      return;
    }
    if (!person || !label.trim() || amount <= 0) {
      setFailure(m.fee_arrear_incomplete());
      return;
    }
    onAdd({ id: crypto.randomUUID(), person, kind, label: label.trim(), dueOn, amount });
  }
  return (
    <div className="flex flex-col gap-4 rounded-lg border p-4">
      <PersonPicker
        source={["fees", unit]}
        find={(term) => findStudents(unit, term)}
        label={m.fee_student()}
        placeholder={m.fee_search_student()}
        picked={person}
        onPick={onPick}
        required={false}
      />
      <Field label={m.fee_type()}>
        <Select
          value={kind}
          onValueChange={(value) => setKind(value as ArrearKind)}
          options={options(kinds, arrearKinds)}
        />
      </Field>
      <Field label={m.fee_arrear_label()}>
        <Input
          value={label}
          maxLength={200}
          placeholder="SPP November 2026"
          onChange={(event) => setLabel(event.target.value)}
        />
      </Field>
      <Field label={m.fee_arrear_due()}>
        <DatePicker value={dueOn} max={cutoff} onChange={setDue} />
      </Field>
      <Field label={m.fee_arrear_amount()}>
        <RupiahInput value={amount} onValueChange={setAmount} />
      </Field>
      <Failure text={failure} />
      <Button variant="secondary" onClick={add}>
        {m.fee_arrear_add()}
      </Button>
    </div>
  );
}
