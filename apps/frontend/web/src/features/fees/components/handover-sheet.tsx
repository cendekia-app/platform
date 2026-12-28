import type { FeeHandover, FeeHandoverResolve } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";
import { toast } from "sonner";

import { Facts, type Fact } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { countCash, resolveCash } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { dayText } from "../model/periods";
import { handoverStates, streams } from "../model/words";

type Step = "count" | "resolve";

/** One handover. The counter types what is in their hands before they see what the desk recorded. */
export function HandoverSheet({
  unit,
  row,
  can,
  own,
  onChanged,
  onClose,
}: {
  unit: string;
  row: FeeHandover;
  can: Access;
  /** The holder never counts or decides their own cash. */
  own: boolean;
  onChanged: (row: FeeHandover | undefined) => void;
  onClose: () => void;
}) {
  const counts = can.count && !own && !row.countExcluded;
  const [step, setStep] = useState<Step | undefined>(
    counts && row.status === "open" ? "count" : undefined,
  );
  const title = m.fee_handover_from({ name: row.holderName });
  if (step === "count")
    return (
      <CountForm
        unit={unit}
        row={row}
        title={title}
        onClose={onClose}
        onSaved={(after) => {
          toast[after.status === "disputed" ? "warning" : "success"](
            after.status === "disputed" ? m.fee_handover_gap_saved() : m.fee_handover_match(),
          );
          setStep(undefined);
          onChanged(after);
        }}
      />
    );
  if (step === "resolve")
    return (
      <ResolveForm
        unit={unit}
        row={row}
        onClose={() => setStep(undefined)}
        onSaved={() => {
          toast.success(m.fee_handover_decided());
          onChanged(undefined);
        }}
      />
    );
  const disputed = row.status === "disputed";
  const state = handoverStates[row.status];
  return (
    <Sheet open onOpenChange={(visible) => !visible && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          <Badge tone={state.tone} className="self-start">
            {state.label()}
          </Badge>
          <Facts items={factsOf(row)} />
          {row.note && (
            <section className="flex flex-col gap-1 text-sm">
              <h3 className="font-semibold">{m.fee_handover_note()}</h3>
              <p className="wrap-anywhere text-muted-foreground">{row.note}</p>
            </section>
          )}
          <CountHint row={row} own={own} />
        </SheetBody>
        {disputed && !own && (
          <NextStep
            can={{ count: counts, resolve: can.resolve && row.expectedAmount !== undefined }}
            onStep={setStep}
          />
        )}
      </SheetContent>
    </Sheet>
  );
}

function CountHint({ row, own }: { row: FeeHandover; own: boolean }) {
  if (row.status !== "open" && row.status !== "disputed") return null;
  if (!own && !row.countExcluded) return null;
  return (
    <p className="text-sm text-muted-foreground">
      {own ? m.fee_handover_own() : m.fee_count_other()}
    </p>
  );
}

function NextStep({
  can,
  onStep,
}: {
  can: Pick<Access, "count" | "resolve">;
  onStep: (step: Step) => void;
}) {
  if (!can.count && !can.resolve) return null;
  return (
    <SheetFooter>
      {can.count && <Button onClick={() => onStep("count")}>{m.fee_handover_recount()}</Button>}
      {can.resolve && (
        <Button className="sm:ml-auto" variant="primary" onClick={() => onStep("resolve")}>
          {m.fee_handover_decide()}
        </Button>
      )}
    </SheetFooter>
  );
}

function factsOf(row: FeeHandover): Fact[] {
  const { expectedAmount: expected, countedAmount: counted } = row;
  const gap = expected === undefined || counted === undefined ? 0 : counted - expected;
  return [
    ...(expected === undefined
      ? []
      : [{ label: m.fee_handover_recorded(), value: formatRupiah(expected) }]),
    ...(counted === undefined
      ? []
      : [{ label: m.fee_handover_counted(), value: formatRupiah(counted), strong: true }]),
    ...(gap === 0
      ? []
      : [
          {
            label: m.fee_handover_gap(),
            value:
              gap < 0
                ? m.fee_handover_short({ amount: formatRupiah(-gap) })
                : m.fee_handover_over({ amount: formatRupiah(gap) }),
          },
        ]),
    { label: m.fee_stream(), value: streams[row.stream]() },
    { label: m.fee_date(), value: dayText(row.businessDate) },
  ];
}

function CountForm({
  unit,
  row,
  title,
  onSaved,
  onClose,
}: {
  unit: string;
  row: FeeHandover;
  title: string;
  onSaved: (row: FeeHandover) => void;
  onClose: () => void;
}) {
  const [amount, setAmount] = useState(0);
  return (
    <FormDialog
      title={title}
      description={`${streams[row.stream]()}, ${dayText(row.businessDate)}`}
      submit={m.fee_handover_count_save()}
      onClose={onClose}
      onSaved={onSaved}
      send={(key) => countCash(unit, key, row, amount)}
    >
      {(errors) => (
        <Field
          label={m.fee_handover_count()}
          hint={m.fee_handover_count_hint()}
          error={errors.counted}
        >
          <RupiahInput name="counted" required value={amount} onValueChange={setAmount} />
        </Field>
      )}
    </FormDialog>
  );
}

function ResolveForm({
  unit,
  row,
  onSaved,
  onClose,
}: {
  unit: string;
  row: FeeHandover;
  onSaved: () => void;
  onClose: () => void;
}) {
  const { expectedAmount: expected = 0, countedAmount: counted = 0 } = row;
  // Extra money never enters the safe unexplained: the desk records it first and hands over again.
  const short = counted > 0 && counted < expected;
  const [outcome, setOutcome] = useState<FeeHandoverResolve["outcome"]>(
    short ? "accept_counted" : "return_to_holder",
  );
  return (
    <FormDialog
      title={m.fee_handover_decide()}
      submit={m.fee_handover_decide()}
      onClose={onClose}
      onSaved={onSaved}
      send={(key, form) =>
        resolveCash(unit, key, row, { outcome, note: (form.get("note") as string).trim() })
      }
    >
      {(errors, changed) => (
        <>
          <Facts items={factsOf(row)} className="-my-2.5" />
          <Field label={m.fee_decision()}>
            <ChoiceGroup
              value={outcome}
              onValueChange={(value) => {
                changed();
                setOutcome(value as FeeHandoverResolve["outcome"]);
              }}
            >
              {short && (
                <ChoiceItem value="accept_counted">
                  <span className="block font-medium">{m.fee_handover_accept()}</span>
                  <span className="block text-muted-foreground">
                    {m.fee_handover_accept_note({ amount: formatRupiah(counted) })}
                  </span>
                </ChoiceItem>
              )}
              <ChoiceItem value="return_to_holder">
                <span className="block font-medium">{m.fee_handover_return()}</span>
                <span className="block text-muted-foreground">{m.fee_handover_return_note()}</span>
              </ChoiceItem>
            </ChoiceGroup>
          </Field>
          <Field
            label={m.fee_handover_note()}
            hint={m.fee_handover_note_hint()}
            error={errors.note}
          >
            <Textarea
              name="note"
              rows={3}
              required
              minLength={10}
              maxLength={500}
              title={m.fee_handover_note_hint()}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
