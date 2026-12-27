import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { PaperPlaneTiltIcon } from "@phosphor-icons/react";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { useRef, useState, type ReactNode } from "react";
import { toast } from "sonner";

import { DiscardDialog } from "~/components/desk/discard-dialog";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { useRepositories } from "~/providers/repositories";

import {
  paymentProblem,
  waitingFor,
  type PayablePurpose,
  type PaymentDraft,
  type PaymentField,
  type PaymentSource,
  type PurposePayment,
} from "../model/purpose-payment-repository";

type Props = {
  unit: string;
  payments: PurposePayment[];
  onClose: () => void;
  onRecorded: () => void;
};

/** Record a payment: pick the purpose that holds the money, then say who gets it and on what proof. */
export function PaymentFormSheet({ unit, payments, onClose, onRecorded }: Props) {
  const { purposePayments } = useRepositories();
  const purposes = useQuery({
    queryKey: ["cash", unit, "payable-purposes"],
    queryFn: () => purposePayments.payable(unit),
  });
  const sources = useQuery({
    queryKey: ["cash", unit, "payment-sources"],
    queryFn: () => purposePayments.sources(unit),
  });
  const [draft, setDraft] = useState({
    purposeId: "",
    amount: 0,
    sourceId: "",
    recipient: "",
    reference: "",
  });
  const [tried, setTried] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  const form = useRef<HTMLFieldSetElement>(null);
  const write = useCashWrite<void>(unit, () => {
    toast.success(m.purpose_payment_recorded_title(), {
      description: m.purpose_payment_recorded_desc(),
    });
    onRecorded();
    onClose();
  });

  const full: PaymentDraft = {
    ...draft,
    purpose: purposes.data?.find((item) => item.id === draft.purposeId),
    sourceId: draft.sourceId || onlySource(sources.data),
  };
  const problem = paymentProblem(full);
  const dirty = !!draft.purposeId || draft.amount > 0 || !!draft.recipient || !!draft.reference;
  const submit = () => {
    setTried(true);
    if (problem) {
      form.current
        ?.querySelector<HTMLElement>(
          `[data-field="${problem.field}"] :is(input,button,[role=combobox])`,
        )
        ?.focus();
      return;
    }
    write.send((headers) =>
      purposePayments.create(
        {
          purposeId: draft.purposeId,
          amount: draft.amount,
          paidFromAccountId: full.sourceId,
          recipient: draft.recipient.trim(),
          reference: draft.reference.trim(),
        },
        headers,
      ),
    );
  };
  const close = () => {
    if (write.busy) return;
    if (dirty) setDiscarding(true);
    else onClose();
  };
  const empty = purposes.data?.length === 0;

  return (
    <Dialog open onOpenChange={(open) => !open && close()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{m.purpose_payment_record()}</DialogTitle>
          <DialogDescription>{m.purpose_payment_dialog_desc()}</DialogDescription>
        </DialogHeader>
        <DialogBody>
          <Loaded purposes={purposes} sources={sources}>
            {(purposeRows, sourceRows) => (
              <fieldset ref={form} disabled={write.busy} className="flex min-w-0 flex-col gap-4">
                <Fields
                  draft={full}
                  purposes={purposeRows}
                  sources={sourceRows}
                  waiting={full.purpose ? waitingFor(payments, full.purpose.id) : 0}
                  problem={problem && (tried || problem.code === "exceeds") ? problem : null}
                  onChange={(patch) => setDraft((value) => ({ ...value, ...patch }))}
                />
              </fieldset>
            )}
          </Loaded>
          <CashWriteState write={write} />
        </DialogBody>
        <DialogFooter>
          <Button variant="ghost" disabled={write.busy} onClick={close}>
            {empty ? m.withdrawal_pin_close() : m.purpose_payment_cancel()}
          </Button>
          {!empty && (
            <Button
              variant="primary"
              className="sm:ml-auto"
              loading={write.busy && !write.retry}
              onClick={submit}
            >
              <PaperPlaneTiltIcon aria-hidden />
              {m.purpose_payment_submit()}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
      <DiscardDialog
        body={m.purpose_payment_discard()}
        open={discarding}
        onOpenChange={setDiscarding}
        onDiscard={onClose}
      />
    </Dialog>
  );
}

/** With one place the money can come from, there is nothing to choose. */
const onlySource = (sources: PaymentSource[] | undefined) =>
  sources?.length === 1 ? (sources[0]?.id ?? "") : "";

/** Waits for the purposes and the places money is paid from, and says so when no purpose holds money. */
function Loaded({
  purposes,
  sources,
  children,
}: {
  purposes: UseQueryResult<PayablePurpose[]>;
  sources: UseQueryResult<PaymentSource[]>;
  children: (purposes: PayablePurpose[], sources: PaymentSource[]) => ReactNode;
}) {
  if (purposes.isPending || sources.isPending)
    return (
      <SkeletonGroup>
        <Skeleton className="h-10" />
        <Skeleton className="h-10" />
        <Skeleton className="h-10" />
      </SkeletonGroup>
    );
  if (purposes.isError || sources.isError)
    return (
      <ErrorState
        onRetry={() => {
          void purposes.refetch();
          void sources.refetch();
        }}
      />
    );
  if (!purposes.data.length)
    return (
      <EmptyState
        title={m.purpose_payment_none_held()}
        description={m.purpose_payment_none_held_next()}
      />
    );
  return children(purposes.data, sources.data);
}

const missing: Record<PaymentField, () => string> = {
  purpose: m.purpose_payment_need_purpose,
  amount: m.purpose_payment_need_amount,
  source: m.purpose_payment_need_source,
  recipient: m.purpose_payment_need_recipient,
  reference: m.purpose_payment_need_reference,
};

function Fields({
  draft,
  purposes,
  sources,
  waiting,
  problem,
  onChange,
}: {
  draft: PaymentDraft;
  purposes: PayablePurpose[];
  sources: PaymentSource[];
  waiting: number;
  problem: ReturnType<typeof paymentProblem>;
  onChange: (
    patch: Partial<{
      purposeId: string;
      amount: number;
      sourceId: string;
      recipient: string;
      reference: string;
    }>,
  ) => void;
}) {
  const { purpose } = draft;
  const errorOf = (field: PaymentField) => {
    if (problem?.field !== field) return undefined;
    if (problem.code === "exceeds" && purpose)
      return m.purpose_payment_err_exceeds({
        purpose: purpose.name,
        balance: formatRupiah(purpose.held),
      });
    return missing[field]();
  };
  return (
    <>
      <div data-field="purpose">
        <Field label={m.purpose_payment_field_purpose()} error={errorOf("purpose")}>
          <Select
            value={purpose?.id}
            onValueChange={(purposeId) => onChange({ purposeId })}
            placeholder={m.purpose_payment_pick_purpose()}
            options={purposes.map((item) => ({
              value: item.id,
              label: item.name,
              hint: formatRupiah(item.held),
            }))}
          />
        </Field>
      </div>
      {purpose && (
        <dl className="grid grid-cols-2 gap-2 rounded-lg bg-subtle p-4 text-sm">
          <div>
            <dt className="text-xs text-muted-foreground">{m.purpose_col_collected()}</dt>
            <dd className="font-semibold tabular">{formatRupiah(purpose.held)}</dd>
          </div>
          {waiting > 0 && (
            <div>
              <dt className="text-xs text-muted-foreground">{m.purpose_payment_waiting()}</dt>
              <dd className="font-semibold tabular">{formatRupiah(waiting)}</dd>
            </div>
          )}
        </dl>
      )}
      <div data-field="amount">
        <Field label={m.purpose_payment_field_amount()} error={errorOf("amount")}>
          <RupiahInput value={draft.amount} onValueChange={(amount) => onChange({ amount })} />
        </Field>
      </div>
      <div data-field="source">
        <Field label={m.purpose_payment_field_from()} error={errorOf("source")}>
          <Select
            value={draft.sourceId || undefined}
            onValueChange={(sourceId) => onChange({ sourceId })}
            placeholder={m.purpose_payment_pick_source()}
            options={sources.map((item) => ({ value: item.id, label: item.label }))}
          />
        </Field>
      </div>
      <div data-field="recipient">
        <Field label={m.purpose_payment_field_recipient()} error={errorOf("recipient")}>
          <Input
            value={draft.recipient}
            maxLength={100}
            onChange={(event) => onChange({ recipient: event.target.value })}
            placeholder={m.purpose_payment_field_recipient_placeholder()}
          />
        </Field>
      </div>
      <div data-field="reference">
        <Field label={m.purpose_payment_field_reference()} error={errorOf("reference")}>
          <Input
            value={draft.reference}
            maxLength={40}
            onChange={(event) => onChange({ reference: event.target.value })}
            placeholder={m.purpose_payment_field_reference_placeholder()}
          />
        </Field>
      </div>
    </>
  );
}
