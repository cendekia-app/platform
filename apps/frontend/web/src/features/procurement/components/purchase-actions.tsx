import type { SchoolPurchase } from "@cendekia/api-client/procurement";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ConfirmedForm } from "@cendekia/ui/components/confirmed-form";
import { DialogBody } from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError, errorMessage, isClientError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { StepDialog } from "~/components/forms/step-dialog";
import { formText } from "~/lib/form-text";

import { dateValue, rupiah } from "../model/fields";
import { receiptLines } from "../model/register";
import { type ActionProps, DateField, Price, Quantity, TextField } from "./controls";

type Props = ActionProps & { row: SchoolPurchase };
export type PurchaseAction =
  | "decide"
  | "foundation"
  | "order"
  | "receive"
  | "invoice"
  | "pay"
  | "correct"
  | "review";

export function actionNames() {
  return {
    decide: m.prc_review(),
    foundation: m.prc_foundation_action(),
    order: m.prc_order(),
    receive: m.prc_delivery(),
    invoice: m.prc_invoice(),
    pay: m.prc_payment(),
    correct: m.prc_correction(),
    review: m.prc_check_correction(),
  };
}

function Decision({
  row,
  api,
  done,
  close,
  action,
}: Props & { action: "decide" | "foundation" | "review" }) {
  const [choice, set] = useState("");
  const title = actionNames()[action];
  const foundation = action === "foundation";
  return (
    <FormDialog
      title={title}
      description={
        foundation
          ? m.prc_foundation_hint()
          : action === "review"
            ? row.corrections.at(-1)?.reason
            : row.request.reason
      }
      submit={choice === "no" ? m.prc_reject() : title}
      onClose={close}
      onSaved={() => done(foundation ? m.prc_decision_saved() : m.prc_reviewed())}
      send={(key, form) => {
        if (!choice) throw new FormError(m.prc_choose_decision());
        const approve = choice === "yes";
        if (foundation)
          return api.recordFoundationDecision(key, row, {
            approve,
            reference: formText(form, "reference"),
          });
        const decide = action === "review" ? api.reviewPurchaseCorrection : api.decidePurchase;
        return decide(key, row, {
          approve,
          reason: approve ? undefined : formText(form, "reason"),
        });
      }}
    >
      {(errors, changed) => (
        <>
          <Field label={m.prc_decision()} error={errors.decision}>
            <Select
              name="decision"
              required
              value={choice}
              onValueChange={(v) => {
                set(v);
                changed();
              }}
              placeholder={m.prc_choose()}
              options={[
                { value: "yes", label: m.prc_accept() },
                { value: "no", label: m.prc_reject() },
              ]}
            />
          </Field>
          {foundation ? (
            <TextField name="reference" label={m.prc_foundation_ref()} errors={errors} />
          ) : (
            choice === "no" && (
              <TextField name="reason" max={300} label={m.prc_why_no()} errors={errors} />
            )
          )}
        </>
      )}
    </FormDialog>
  );
}

function Order({ row, api, done, close }: Props) {
  const [quotes, set] = useState(() =>
    Array.from({ length: row.needsComparison ? 2 : 1 }, () => crypto.randomUUID()),
  );
  const offers = (f: FormData) =>
    quotes.map((id) => ({
      supplier: formText(f, "supplier" + id),
      amount: rupiah(f, "amount" + id),
    }));
  return (
    <StepDialog
      title={m.prc_order()}
      description={m.prc_estimate() + " " + formatRupiah(row.total)}
      submit={m.prc_order()}
      onClose={close}
      onSaved={() => done(m.prc_award())}
      steps={[
        {
          key: "quotes",
          label: m.prc_supplier(),
          fields: (errors, changed) => (
            <>
              {row.needsComparison && (
                <p className="text-sm text-muted-foreground">{m.prc_comparisons()}</p>
              )}
              {quotes.map((id, index) => {
                const n = formatNumber(index + 1);
                return (
                  <div className="grid gap-3" key={id}>
                    <TextField
                      name={"supplier" + id}
                      max={120}
                      label={index === 0 ? m.prc_chosen() : m.prc_offer({ n })}
                      errors={errors}
                    />
                    <Price name={"amount" + id} label={m.prc_supplier_sum()} errors={errors} />
                    {index >= (row.needsComparison ? 2 : 1) && (
                      <Button
                        type="button"
                        onClick={() => {
                          set(quotes.filter((q) => q !== id));
                          changed();
                        }}
                      >
                        <TrashIcon />
                        {m.prc_remove_quote({ n })}
                      </Button>
                    )}
                  </div>
                );
              })}
              {quotes.length < 6 && (
                <Button
                  type="button"
                  onClick={() => {
                    set([...quotes, crypto.randomUUID()]);
                    changed();
                  }}
                >
                  <PlusIcon />
                  {m.prc_more()}
                </Button>
              )}
            </>
          ),
        },
        {
          key: "documents",
          label: m.prc_document(),
          fields: (errors) => (
            <>
              <TextField name="reason" max={300} label={m.prc_why_supplier()} errors={errors} />
              <TextField name="reference" label={m.prc_order_ref()} errors={errors} />
              <TextField name="siplah" optional label={m.prc_siplah()} errors={errors} />
              <TextField name="arkas" optional label={m.prc_arkas()} errors={errors} />
            </>
          ),
        },
      ]}
      review={(f) => [
        ...offers(f).map((q, i) => ({
          label: i === 0 ? m.prc_chosen() : m.prc_offer({ n: formatNumber(i + 1) }),
          value: q.supplier + " " + formatRupiah(q.amount),
        })),
        { label: m.prc_why_supplier(), value: formText(f, "reason") },
        { label: m.prc_order_ref(), value: formText(f, "reference") },
        ...["siplah", "arkas"]
          .filter((k) => formText(f, k))
          .map((k) => ({
            label: k === "siplah" ? m.prc_siplah() : m.prc_arkas(),
            value: formText(f, k),
          })),
      ]}
      send={(key, f) =>
        api.orderPurchase(key, row, {
          quotes: offers(f),
          reason: formText(f, "reason"),
          reference: formText(f, "reference"),
          siplah: formText(f, "siplah") || undefined,
          arkas: formText(f, "arkas") || undefined,
        })
      }
    />
  );
}

function Delivery({ row, api, done, close }: Props) {
  const remaining = receiptLines(row).filter((l) => l.open > 0);
  const [line, set] = useState(String(remaining[0]?.line));
  const max = remaining.find((l) => String(l.line) === line)?.open;
  return (
    <FormDialog
      title={m.prc_delivery()}
      description={m.prc_receipt_hint()}
      submit={m.prc_delivery()}
      onClose={close}
      onSaved={() => done(m.prc_delivery_done())}
      send={(key, f) =>
        api.receivePurchase(key, row, {
          line: Number(line),
          accepted: Number(f.get("accepted")),
          damaged: Number(f.get("damaged")),
          missing: Number(f.get("missing")),
          reference: formText(f, "reference"),
        })
      }
    >
      {(errors, changed) => (
        <>
          <Field label={m.prc_select_line()}>
            <Select
              value={line}
              onValueChange={(v) => {
                set(v);
                changed();
              }}
              options={remaining.map((r) => ({
                value: String(r.line),
                label: r.item + " (" + m.prc_remaining({ count: formatNumber(r.open) }) + ")",
              }))}
            />
          </Field>
          <div key={line} className="grid gap-3 sm:grid-cols-3">
            <Quantity
              name="accepted"
              label={m.prc_accepted()}
              errors={errors}
              max={max}
              initial={max}
            />
            <Quantity
              name="damaged"
              label={m.prc_damaged()}
              errors={errors}
              max={max}
              initial={0}
            />
            <Quantity
              name="missing"
              label={m.prc_missing()}
              errors={errors}
              max={max}
              initial={0}
            />
          </div>
          <TextField name="reference" label={m.prc_receipt_ref()} errors={errors} />
        </>
      )}
    </FormDialog>
  );
}

function Payment({ row, api, done, close, today }: Props) {
  const [dirty, touch] = useState(false);
  const [busy, hold] = useState(false);
  const amount = formatRupiah(row.invoice?.amount ?? 0);
  return (
    <FormFrame
      surface="dialog"
      title={m.prc_payment()}
      description={m.prc_payment_hint()}
      onClose={close}
      touched={dirty}
      busy={busy}
    >
      <DialogBody>
        <ConfirmedForm
          label={m.prc_payment()}
          refresh={async () => {}}
          refusal={(e) => (isClientError(e) ? errorMessage(e) : undefined)}
          prepare={(form) => {
            const reference = formText(form, "reference");
            const paidOn = dateValue(form, "paidOn");
            if (!reference || !paidOn) return null;
            return {
              summary: (
                <div className="grid gap-1">
                  <span>{row.order?.quotes[0]?.supplier}</span>
                  <span>{row.invoice?.reference}</span>
                  <strong className="tabular-nums">{amount}</strong>
                  <span>{reference}</span>
                </div>
              ),
              submit: async (key) => {
                hold(true);
                try {
                  await api.recordPurchasePayment(key, row, { reference, paidOn });
                  done(m.prc_payment_done());
                } finally {
                  hold(false);
                }
              },
            };
          }}
        >
          <div className="grid gap-4" onChange={() => touch(true)}>
            <p className="font-medium tabular-nums">
              {row.invoice?.reference} {amount}
            </p>
            <TextField errors={{}} label={m.prc_pay_ref()} name="reference" />
            <DateField errors={{}} label={m.prc_paid_on()} name="paidOn" initial={today} />
          </div>
        </ConfirmedForm>
      </DialogBody>
    </FormFrame>
  );
}

export function PurchaseForm(props: Props & { action: PurchaseAction }) {
  const { row, api, done, close, action } = props;
  switch (action) {
    case "order":
      return <Order {...props} />;
    case "receive":
      return <Delivery {...props} />;
    case "pay":
      return <Payment {...props} />;
    case "invoice":
      return (
        <FormDialog
          title={m.prc_invoice()}
          submit={m.prc_invoice()}
          onClose={close}
          onSaved={() => done(m.prc_invoice_done())}
          send={(key, f) =>
            api.invoicePurchase(key, row, {
              reference: formText(f, "reference"),
              amount: rupiah(f, "amount"),
            })
          }
        >
          {(errors) => (
            <>
              <TextField name="reference" label={m.prc_invoice_ref()} errors={errors} />
              <Price
                label={m.prc_invoice_amount()}
                name="amount"
                initial={row.order?.quotes[0]?.amount}
                errors={errors}
              />
            </>
          )}
        </FormDialog>
      );
    case "correct":
      return (
        <FormDialog
          title={m.prc_correction()}
          description={m.prc_correction_hint()}
          submit={m.prc_correction()}
          onClose={close}
          onSaved={() => done(m.prc_correction_done())}
          send={(key, f) => api.correctPurchasePayment(key, row, { reason: formText(f, "reason") })}
        >
          {(errors) => (
            <TextField name="reason" max={300} label={m.prc_correction_reason()} errors={errors} />
          )}
        </FormDialog>
      );
    default:
      return <Decision {...props} action={action} />;
  }
}
