import { ApiError } from "@cendekia/api-client";
import type { FeeInvoice, FeePayment, FeeStatementLine } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { ReceiptIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { PersonPicker, type Found } from "~/components/directory/person-picker";
import { Facts } from "~/components/display/fact-list";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";

import {
  activeClasses,
  confirmStatement,
  findStudents,
  owedBy,
  pupilsInClass,
} from "../hooks/fees-api";
import { dayText, periodText } from "../model/periods";
import { referencePattern } from "../model/statement";
import type { Saved } from "./payment-done";

function SelectInvoice({ unit, onSelect }: { unit: string; onSelect: (bill: FeeInvoice) => void }) {
  const [group, setGroup] = useState("all");
  const [person, setPerson] = useState<Found>();
  const groups = useQuery({
    queryKey: ["fees", unit, "current-classes"],
    queryFn: () => activeClasses(unit),
  });
  const bills = useQuery({
    queryKey: ["fees", unit, "owed", person?.id],
    queryFn: () => owedBy(unit, person?.id ?? ""),
    enabled: !!person,
    gcTime: 0,
  });
  return (
    <>
      {!person && (
        <ListState query={groups} explain={errorMessage}>
          {(rows) => (
            <Field label={m.fee_statement_class()}>
              <Select
                value={group}
                onValueChange={setGroup}
                options={[
                  { value: "all", label: m.fee_statement_any() },
                  ...rows.map((row) => ({ value: row.id, label: row.name })),
                ]}
              />
            </Field>
          )}
        </ListState>
      )}
      <PersonPicker
        key={group}
        source={["bank-statement", unit, group]}
        find={(q) => (group === "all" ? findStudents(unit, q) : pupilsInClass(unit, group, q))}
        label={m.fee_student()}
        placeholder={m.fee_statement_pupil()}
        {...(person ? { picked: person } : {})}
        onPick={setPerson}
      />
      {person && (
        <ListState query={bills} explain={errorMessage}>
          {({ items: rows, countPending }) => (
            <div className="grid gap-2">
              {countPending && <output className="text-sm">{m.fee_count_pending()}</output>}
              {rows.length === 0 && !countPending && <p className="text-sm">{m.fee_no_bills()}</p>}
              {rows.map((bill) => (
                <button
                  type="button"
                  className="grid gap-1 rounded-lg bg-subtle p-3 text-left text-sm wrap-anywhere hover:bg-muted focus-visible:shadow-focus"
                  key={bill.id}
                  onClick={() => onSelect(bill)}
                >
                  <strong>{bill.title}</strong>
                  <span>{periodText(bill.occurrence)}</span>
                  <span className="tabular-nums">
                    {m.fee_left()} {formatRupiah(bill.balance)}
                  </span>
                </button>
              ))}
            </div>
          )}
        </ListState>
      )}
      <p className="text-sm text-muted-foreground">{m.fee_statement_splits()}</p>
    </>
  );
}

function ReviewFacts({
  line,
  bill,
  onChange,
}: {
  line: FeeStatementLine;
  bill: FeeInvoice | undefined;
  onChange: () => void;
}) {
  return (
    <>
      <div className="rounded-xl bg-subtle px-3">
        <Facts
          items={[
            { label: m.fee_bank(), value: `${line.bankLabel} •••• ${line.accountLast4}` },
            { label: m.fee_received_on(), value: dayText(line.receivedOn) },
            { label: m.fee_amount(), value: formatRupiah(line.amount), strong: true },
          ]}
        />
      </div>
      {bill && (
        <>
          {bill.id === line.suggested?.id && <p className="text-sm">{m.fee_statement_why()}</p>}
          <div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <strong className="text-sm">{m.fee_invoice()}</strong>
              <Button type="button" variant="ghost" onClick={onChange}>
                {m.fee_statement_change()}
              </Button>
            </div>
            <Facts
              items={[
                { label: m.fee_student(), value: bill.studentDisplay },
                { label: periodText(bill.occurrence), value: bill.title },
                { label: m.fee_left(), value: formatRupiah(bill.balance) },
                ...(bill.balance >= line.amount
                  ? [
                      {
                        label: m.fee_statement_amount_left(),
                        value: formatRupiah(bill.balance - line.amount),
                      },
                    ]
                  : []),
              ]}
            />
          </div>
        </>
      )}
    </>
  );
}

function EvidenceFields({
  checked,
  onCheck,
  suffix,
  reference,
  onReference,
  errors,
  wrongReference,
}: {
  checked: boolean;
  onCheck: (on: boolean) => void;
  suffix: string;
  reference: string;
  onReference: (value: string) => void;
  errors: ReturnType<typeof useFormCheck>["errors"];
  wrongReference: boolean;
}) {
  const input = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (wrongReference) {
      input.current?.focus();
      input.current?.scrollIntoView({ block: "center" });
    }
  }, [wrongReference]);
  return (
    <>
      <Field
        label={m.fee_bank_ref()}
        hint={m.fee_statement_ref_hint({ suffix })}
        error={wrongReference ? m.fee_statement_wrong_reference() : errors.reference}
      >
        <Input
          ref={input}
          name="reference"
          required
          pattern={referencePattern}
          maxLength={64}
          title={m.fee_statement_ref_error()}
          value={reference}
          onChange={(event) => {
            onReference(event.target.value);
          }}
        />
      </Field>
      <Field
        label={<span className="font-normal">{m.fee_statement_checked()}</span>}
        error={errors.checked}
        className="grid min-h-11 grid-cols-[auto_1fr] items-start gap-x-3 [&>label]:col-start-2 [&>p]:col-start-2"
      >
        <Checkbox
          className="col-start-1 row-start-1 mt-0.5"
          name="checked"
          required
          checked={checked}
          onCheckedChange={(on) => onCheck(on === true)}
        />
      </Field>
    </>
  );
}

export function StatementReview({
  unit,
  line,
  onClose,
  onSaved,
}: {
  unit: string;
  line: FeeStatementLine;
  onClose: () => void;
  onSaved: (result: Saved) => void;
}) {
  const [bill, setBill] = useState(line.suggested);
  const [reference, setReference] = useState("");
  const [checked, setChecked] = useState(false);
  const [submitted, setSubmitted] = useState(false);
  const [touched, touch] = useState(false);
  const { errors, check, clear } = useFormCheck();
  const write = useCashWrite<FeePayment | "wrong-reference">(unit, (payment) => {
    if (payment === "wrong-reference") return;
    onSaved({
      payments: [payment],
      names: new Map([[payment.studentId, bill?.studentDisplay ?? ""]]),
    });
  });
  const fits = bill && bill.balance >= line.amount;
  const stale = write.error instanceof ApiError && write.error.status === 412;
  function change(next?: FeeInvoice) {
    touch(true);
    setBill(next);
    setChecked(false);
    setSubmitted(false);
    clear();
  }
  return (
    <FormFrame
      surface="dialog"
      title={m.fee_statement_review()}
      busy={write.busy}
      touched={touched}
      onClose={onClose}
    >
      <form
        className="contents"
        noValidate
        autoComplete="off"
        onChange={() => {
          touch(true);
          clear();
        }}
        onSubmit={(event) => {
          event.preventDefault();
          if (!bill || !fits || !check(event.currentTarget) || !checked || stale) return;
          setSubmitted(true);
          write.send(
            (headers) =>
              confirmStatement(line.id, { feeInvoiceId: bill.id, reference, checked }, headers),
            bill.version,
          );
        }}
      >
        <DialogBody>
          <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
            <ReviewFacts line={line} bill={bill} onChange={() => change()} />
            {!bill ? (
              <SelectInvoice unit={unit} onSelect={change} />
            ) : fits ? (
              <EvidenceFields
                suffix={line.referenceSuffix}
                reference={reference}
                onReference={(value) => {
                  setSubmitted(false);
                  setReference(value);
                }}
                errors={errors}
                wrongReference={submitted && write.data === "wrong-reference"}
                checked={checked}
                onCheck={(on) => {
                  setChecked(on);
                  touch(true);
                  clear();
                }}
              />
            ) : (
              <p role="alert" className="text-sm text-destructive-ink">
                {m.fee_statement_too_much()}
              </p>
            )}
          </fieldset>
          {stale ? (
            <p role="alert" className="text-sm text-destructive-ink">
              {m.fee_statement_retry()}
            </p>
          ) : (
            submitted && <CashWriteState write={write} />
          )}
        </DialogBody>
        <DialogFooter>
          <Button type="button" variant="ghost" disabled={write.busy} onClick={onClose}>
            {m.period_cancel()}
          </Button>
          {fits && !write.retry && !stale && (
            <Button type="submit" variant="primary" loading={write.busy}>
              <ReceiptIcon aria-hidden />
              {m.fee_statement_record()}
            </Button>
          )}
        </DialogFooter>
      </form>
    </FormFrame>
  );
}
