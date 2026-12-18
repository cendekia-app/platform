import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { Cell, Table } from "@cendekia/ui/components/table";
import { Tags } from "@cendekia/ui/components/tag";
import { PaperAirplaneIcon, PlusIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";
import { toast } from "sonner";

import { Block, Page, PageHeader } from "~/components/page/page";

import { demoPurposePayments } from "../hooks/demo-purpose-payments";
import {
  validatePaymentAmount,
  type PayablePurpose,
  type PaymentSource,
  type PaymentStatus,
  type PurposePayment,
  type PurposePaymentRepository,
} from "../model/purpose-payment-repository";

const STATUS_TONE: Record<PaymentStatus, BadgeTone> = {
  pending: "info",
  paid: "success",
  rejected: "danger",
};

function statusLabel(status: PaymentStatus): string {
  if (status === "paid") return m.purpose_payment_status_paid();
  if (status === "rejected") return m.purpose_payment_status_rejected();
  return m.purpose_payment_status_pending();
}

function sourceLabel(source: PaymentSource): string {
  return source === "bank" ? m.purpose_payment_source_bank() : m.purpose_payment_source_safe();
}

type PurposePaymentsPageProps = {
  unitName?: string | null;
  viewerName?: string | null;
  canCreate: boolean;
};

/**
 * Purpose payments (spec 0013 FR-021..023): money collected for a purpose goes to its recipient (a
 * uniform supplier, a tour operator). The treasurer records it; the principal approves it before
 * anything is posted.
 */
export function PurposePaymentsPage({ unitName, viewerName, canCreate }: PurposePaymentsPageProps) {
  const [repository] = useState<PurposePaymentRepository | null>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoPurposePayments(unitName) : null,
  );

  if (!repository) {
    return (
      <Page>
        <PageHeader title={m.nav_payments()} />
        <Block>
          <Card className="p-5 text-sm text-muted-foreground">{m.purpose_payment_live()}</Card>
        </Block>
      </Page>
    );
  }

  return (
    <PurposePaymentsDesk repository={repository} viewerName={viewerName} canCreate={canCreate} />
  );
}

export function PurposePaymentsDesk({
  repository,
  viewerName,
  canCreate,
}: {
  repository: PurposePaymentRepository;
  viewerName?: string | null;
  canCreate: boolean;
}) {
  const [rows, setRows] = useState<PurposePayment[]>(() => repository.listPayments());
  const [purposes] = useState<PayablePurpose[]>(() => repository.listPayablePurposes());
  const [open, setOpen] = useState(false);

  const headerActions = useMemo(
    () =>
      canCreate && purposes.length > 0 ? (
        <Button variant="primary" onClick={() => setOpen(true)}>
          <PlusIcon aria-hidden />
          {m.purpose_payment_record()}
        </Button>
      ) : undefined,
    [canCreate, purposes.length],
  );

  return (
    <Page>
      <PageHeader title={m.nav_payments()} actions={headerActions} />
      <Block>
        <Card>
          <CardHeader title={m.purpose_payment_month_title()} />
          <Table
            caption={m.purpose_payment_table_caption()}
            columns={[
              { label: m.purpose_payment_col_number() },
              { label: m.purpose_payment_col_purpose_recipient() },
              { label: m.purpose_payment_col_from() },
              { label: m.purpose_payment_col_status() },
              { label: m.purpose_payment_col_amount(), align: "right" },
            ]}
          >
            {rows.length > 0 ? (
              rows.map((payment) => (
                <tr key={payment.id}>
                  <Cell muted>{payment.id}</Cell>
                  <Cell>
                    <div className="font-medium">{payment.purpose}</div>
                    <div className="text-muted-foreground">
                      {payment.recipient}
                      <Tags items={[payment.reference]} />
                    </div>
                    {payment.reason && (
                      <div className="mt-1 text-destructive-ink">{payment.reason}</div>
                    )}
                  </Cell>
                  <Cell muted>{sourceLabel(payment.from)}</Cell>
                  <Cell>
                    <Badge tone={STATUS_TONE[payment.status]}>{statusLabel(payment.status)}</Badge>
                  </Cell>
                  <Cell align="right" strong>
                    {formatRupiah(payment.amount)}
                  </Cell>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={5} className="px-3 py-8 text-center text-sm text-muted-foreground">
                  {m.purpose_payment_empty()}
                </td>
              </tr>
            )}
          </Table>
        </Card>
      </Block>
      {purposes.length > 0 && (
        <PaymentDialog
          open={open}
          purposes={purposes}
          onOpenChange={setOpen}
          onSave={(input) => {
            repository.recordPayment({
              ...input,
              recorder: viewerName ?? "Sri Rahayu",
            });
            setRows(repository.listPayments());
            toast.success(m.purpose_payment_recorded_title(), {
              description: m.purpose_payment_recorded_desc(),
            });
          }}
        />
      )}
    </Page>
  );
}

function PaymentDialog({
  open,
  purposes,
  onOpenChange,
  onSave,
}: {
  open: boolean;
  purposes: PayablePurpose[];
  onOpenChange: (open: boolean) => void;
  onSave: (input: {
    purposeId: string;
    amount: number;
    from: PaymentSource;
    recipient: string;
    reference: string;
  }) => void;
}) {
  const firstPurpose = purposes[0];
  const [purposeId, setPurposeId] = useState(firstPurpose?.id ?? "");
  const [from, setFrom] = useState<PaymentSource>("bank");
  const [amount, setAmount] = useState(0);
  const [recipient, setRecipient] = useState("");
  const [reference, setReference] = useState("");

  const selected = purposes.find((item) => item.id === purposeId) ?? firstPurpose;
  if (!selected) return null;

  const amountError = amount > 0 ? validatePaymentAmount(amount, selected.payable) : null;
  const errorText =
    amountError === "exceeds_payable"
      ? m.purpose_payment_err_exceeds({
          purpose: selected.name.toLowerCase(),
          balance: formatRupiah(selected.payable),
        })
      : undefined;

  const canSubmit =
    amount > 0 && !amountError && recipient.trim().length > 0 && reference.trim().length > 0;

  const reset = () => {
    setPurposeId(firstPurpose?.id ?? "");
    setFrom("bank");
    setAmount(0);
    setRecipient("");
    setReference("");
  };

  const handleClose = (nextOpen: boolean) => {
    if (!nextOpen) reset();
    onOpenChange(nextOpen);
  };

  const handleSubmit = () => {
    if (!canSubmit) return;
    onSave({
      purposeId: selected.id,
      amount,
      from,
      recipient: recipient.trim(),
      reference: reference.trim(),
    });
    handleClose(false);
  };

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.purpose_payment_dialog_title()}</DialogTitle>
          <DialogDescription>{m.purpose_payment_dialog_desc()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <PaymentDialogFields
            purposes={purposes}
            selected={selected}
            amount={amount}
            from={from}
            recipient={recipient}
            reference={reference}
            errorText={errorText}
            onPurposeChange={setPurposeId}
            onAmountChange={setAmount}
            onFromChange={setFrom}
            onRecipientChange={setRecipient}
            onReferenceChange={setReference}
          />
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" onClick={() => handleClose(false)}>
            {m.purpose_payment_cancel()}
          </Button>
          <Button
            variant="primary"
            className="ml-auto"
            disabled={!canSubmit}
            onClick={handleSubmit}
          >
            <PaperAirplaneIcon aria-hidden />
            {m.purpose_payment_submit()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function PaymentDialogFields({
  purposes,
  selected,
  amount,
  from,
  recipient,
  reference,
  errorText,
  onPurposeChange,
  onAmountChange,
  onFromChange,
  onRecipientChange,
  onReferenceChange,
}: {
  purposes: PayablePurpose[];
  selected: PayablePurpose;
  amount: number;
  from: PaymentSource;
  recipient: string;
  reference: string;
  errorText?: string;
  onPurposeChange: (id: string) => void;
  onAmountChange: (amount: number) => void;
  onFromChange: (source: PaymentSource) => void;
  onRecipientChange: (value: string) => void;
  onReferenceChange: (value: string) => void;
}) {
  return (
    <div className="flex flex-col gap-4">
      <Field
        label={m.purpose_payment_field_purpose()}
        hint={m.purpose_payment_field_collected({
          amount: formatRupiah(selected.payable),
        })}
      >
        <Select
          aria-label={m.purpose_payment_field_purpose()}
          value={selected.id}
          onValueChange={onPurposeChange}
          options={purposes.map((item) => ({ value: item.id, label: item.name }))}
        />
      </Field>
      <Field label={m.purpose_payment_field_amount()} error={errorText}>
        <RupiahInput
          aria-label={m.purpose_payment_field_amount()}
          value={amount}
          onValueChange={onAmountChange}
        />
      </Field>
      <Field label={m.purpose_payment_field_from()}>
        <Segmented
          value={from}
          onChange={onFromChange}
          options={[
            { value: "bank", label: m.purpose_payment_source_bank() },
            { value: "safe", label: m.purpose_payment_source_safe() },
          ]}
        />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label={m.purpose_payment_field_recipient()}>
          <Input
            value={recipient}
            onChange={(event) => onRecipientChange(event.target.value)}
            placeholder={m.purpose_payment_field_recipient_placeholder()}
          />
        </Field>
        <Field label={m.purpose_payment_field_reference()}>
          <Input
            value={reference}
            onChange={(event) => onReferenceChange(event.target.value)}
            placeholder={m.purpose_payment_field_reference_placeholder()}
          />
        </Field>
      </div>
    </div>
  );
}
