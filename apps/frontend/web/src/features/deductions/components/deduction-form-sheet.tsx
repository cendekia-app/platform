import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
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
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { CheckIcon, PlusIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { useRef, useState } from "react";

import { DiscardDialog } from "~/components/desk/discard-dialog";
import { FlowTrail } from "~/components/flow/flow-trail";
import { CashWriteState } from "~/components/states/cash-write-state";
import { useCashWrite } from "~/hooks/use-cash-write";
import { useRepositories } from "~/providers/repositories";

import {
  amountCap,
  deductionProblem,
  maxAmount,
  maxStudents,
  previewDeductions,
  type DeductionAccount,
  type DeductionBatch,
  type DeductionProblem,
  type DeductionPurpose,
} from "../model/deduction-repository";
import { BatchPreview, SkippedList } from "./batch-preview";
import { TargetPicker, type Target } from "./target-picker";

type Props = { unit: string; onClose: () => void };

function useDeductionForm(unit: string) {
  const { deductions } = useRepositories();
  const purposes = useQuery({
    queryKey: ["cash", unit, "active-purposes"],
    queryFn: () => deductions.purposes(unit),
  });
  const accounts = useQuery({
    queryKey: ["cash", unit, "deduction-accounts"],
    queryFn: () => deductions.accounts(unit),
  });
  const terms = useQuery({
    queryKey: ["cash", unit, "deduction-terms"],
    queryFn: () => deductions.terms(unit),
  });
  const [purposeId, setPurposeId] = useState("");
  const [target, setTarget] = useState<Target>({ kind: "class", classId: "" });
  const [amount, setAmount] = useState(0);
  const [tried, setTried] = useState(false);
  const [saved, setSaved] = useState<DeductionBatch | null>(null);
  const fields = useRef<HTMLFieldSetElement>(null);
  const write = useCashWrite<DeductionBatch>(unit, setSaved);

  const classId = target.kind === "class" ? target.classId : "";
  const members = useQuery({
    queryKey: ["cash", unit, "deduction-members", classId],
    queryFn: () => deductions.members(unit, classId),
    enabled: classId !== "",
  });

  const purpose = purposes.data?.find((item) => item.id === purposeId);
  const all = accounts.data ?? [];
  const chosen = targetAccounts(all, target);
  const preview = previewDeductions(chosen, amount, classId ? members.data : []);
  const cap = amountCap(purpose, terms.data);
  const problem = deductionProblem({
    purpose,
    chosen: target.kind === "class" ? target.classId !== "" : target.accountIds.length > 0,
    charged: preview.charged.length,
    asked: preview.charged.length + preview.skipped.length,
    amount,
    cap,
  });

  const submit = () => {
    setTried(true);
    if (problem) {
      fields.current
        ?.querySelector<HTMLElement>(
          `[data-field="${problem.field}"] :is(input,button,[role=combobox])`,
        )
        ?.focus();
      return;
    }
    const who =
      target.kind === "class"
        ? { classGroupId: target.classId }
        : { accountIds: [...target.accountIds] };
    write.send((headers) => deductions.create({ purposeId, amount, ...who }, headers));
  };
  return {
    purposes,
    accounts,
    purpose,
    setPurposeId,
    target,
    setTarget,
    amount,
    setAmount,
    preview,
    /** The class list, while a class is chosen: without it nobody can say who is left out. */
    members: classId ? members : null,
    cap,
    // A cap or an empty class shows at once; a missing answer only after the person tried to save.
    problem: problem && (tried || problem.code !== "missing") ? problem : null,
    dirty: !saved && (!!purposeId || amount > 0 || !!chosen.length),
    saved,
    fields,
    write,
    submit,
    again: () => {
      setSaved(null);
      setTarget({ kind: "class", classId: "" });
      setAmount(0);
      setTried(false);
    },
  };
}

type FormState = ReturnType<typeof useDeductionForm>;

function targetAccounts(all: DeductionAccount[], target: Target) {
  if (target.kind === "class") return all.filter((item) => item.classId === target.classId);
  return target.accountIds.flatMap((id) => all.filter((item) => item.accountId === id));
}

/** Ask for a deduction: what for, who, and how much, with everyone it touches shown before it is sent (UX-004). */
export function DeductionFormSheet({ unit, onClose }: Props) {
  const form = useDeductionForm(unit);
  const [discarding, setDiscarding] = useState(false);
  const { saved, write } = form;
  const close = () => {
    if (write.busy) return;
    if (form.dirty) setDiscarding(true);
    else onClose();
  };
  return (
    <Dialog open onOpenChange={(open) => !open && close()}>
      <DialogContent size="lg">
        <DialogHeader>
          <DialogTitle>
            {saved
              ? m.deduction_toast_created({ count: saved.count })
              : m.deduction_request_action()}
          </DialogTitle>
          {!saved && <DialogDescription>{m.deduction_form_desc()}</DialogDescription>}
        </DialogHeader>
        <DialogBody>
          {saved ? <Created batch={saved} /> : <Fields form={form} />}
          <CashWriteState write={write} />
        </DialogBody>
        <Footer form={form} onClose={onClose} onCancel={close} />
      </DialogContent>
      <DiscardDialog
        body={m.deduction_discard()}
        open={discarding}
        onOpenChange={setDiscarding}
        onDiscard={onClose}
      />
    </Dialog>
  );
}

function Created({ batch }: { batch: DeductionBatch }) {
  return (
    <div className="flex flex-col gap-4">
      <FlowTrail
        done={m.deduction_created_total({ amount: formatRupiah(batch.total) })}
        next={m.deduction_created_next()}
      />
      <SkippedList items={batch.skipped} />
    </div>
  );
}

function Fields({ form }: { form: FormState }) {
  const { purposes, accounts, problem, purpose } = form;
  if (purposes.isPending || accounts.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-28" />
        <Skeleton className="h-10" />
        <Skeleton className="h-10" />
      </SkeletonGroup>
    );
  }
  if (purposes.isError || accounts.isError) {
    return (
      <ErrorState
        onRetry={() => {
          void purposes.refetch();
          void accounts.refetch();
        }}
      />
    );
  }
  if (!purposes.data.length) {
    return (
      <EmptyState title={m.deduction_no_purpose()} description={m.deduction_no_purpose_next()} />
    );
  }
  const errorOf = (field: DeductionProblem["field"]) =>
    problem?.field === field ? problemText(problem, form.cap) : undefined;
  return (
    <fieldset ref={form.fields} disabled={form.write.busy} className="flex min-w-0 flex-col gap-5">
      <div data-field="purpose">
        <Field label={m.deduction_form_purpose()} error={errorOf("purpose")}>
          <div className="max-h-72 overflow-y-auto p-0.5">
            <ChoiceGroup value={purpose?.id ?? ""} onValueChange={form.setPurposeId}>
              {purposes.data.map((item) => (
                <PurposeChoice key={item.id} purpose={item} />
              ))}
            </ChoiceGroup>
          </div>
        </Field>
      </div>
      <div data-field="target">
        <TargetPicker
          accounts={accounts.data}
          target={form.target}
          error={errorOf("target")}
          onChange={form.setTarget}
        />
      </div>
      <div data-field="amount">
        <Field
          label={m.deduction_form_amount()}
          hint={
            form.cap < maxAmount ? m.deduction_cap_hint({ max: formatRupiah(form.cap) }) : undefined
          }
          error={errorOf("amount")}
        >
          <RupiahInput value={form.amount} onValueChange={form.setAmount} />
        </Field>
      </div>
      <Preview form={form} />
    </fieldset>
  );
}

function Preview({ form: { members, preview } }: { form: FormState }) {
  if (members?.isPending) return <Skeleton className="h-24" />;
  if (members?.isError) return <ErrorState onRetry={() => void members.refetch()} />;
  return preview.charged.length + preview.skipped.length > 0 && <BatchPreview preview={preview} />;
}

function PurposeChoice({ purpose }: { purpose: DeductionPurpose }) {
  return (
    <ChoiceItem value={purpose.id}>
      <span className="flex items-center justify-between gap-2">
        <span className="font-medium">{purpose.name}</span>
        {purpose.maxAmount !== null && (
          <span className="shrink-0 text-muted-foreground tabular">
            {m.deduction_form_max_hint({ amount: formatRupiah(purpose.maxAmount) })}
          </span>
        )}
      </span>
    </ChoiceItem>
  );
}

function problemText(problem: DeductionProblem, cap: number): string {
  if (problem.code === "exceeds") return m.deduction_err_exceeds_max({ max: formatRupiah(cap) });
  if (problem.code === "nobody") return m.deduction_err_nobody();
  if (problem.code === "too_many") return m.deduction_err_too_many({ max: maxStudents });
  if (problem.field === "purpose") return m.deduction_need_purpose();
  return problem.field === "target" ? m.deduction_need_target() : m.withdrawal_need_amount();
}

function Footer({
  form,
  onClose,
  onCancel,
}: {
  form: FormState;
  onClose: () => void;
  onCancel: () => void;
}) {
  if (form.saved) {
    return (
      <DialogFooter>
        <Button variant="ghost" onClick={form.again}>
          <PlusIcon aria-hidden />
          {m.deduction_again()}
        </Button>
        <Button variant="primary" className="sm:ml-auto" onClick={onClose}>
          {m.withdrawal_done_close()}
        </Button>
      </DialogFooter>
    );
  }
  const count = form.preview.charged.length;
  return (
    <DialogFooter>
      <Button variant="ghost" disabled={form.write.busy} onClick={onCancel}>
        {m.deduction_form_cancel()}
      </Button>
      <Button
        variant="primary"
        className="sm:ml-auto"
        loading={form.write.busy && !form.write.retry}
        disabled={form.members ? !form.members.isSuccess : false}
        onClick={form.submit}
      >
        <CheckIcon aria-hidden />
        {count ? m.deduction_form_submit({ count }) : m.deduction_request_action()}
      </Button>
    </DialogFooter>
  );
}
