import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { FileDrop } from "@cendekia/ui/components/file-drop";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useState } from "react";

import {
  remainingTransactionLimit,
  validateWithdrawalAmount,
  type CashSource,
  type CreateWithdrawalInput,
  type StudentAccount,
} from "../model/withdrawal-repository";

type Props = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  students: StudentAccount[];
  maxPerTransaction: number;
  from: CashSource;
  requester: string;
  onSave: (input: CreateWithdrawalInput) => void;
};

export function WithdrawalFormSheet({
  open,
  onOpenChange,
  students,
  maxPerTransaction,
  from,
  requester,
  onSave,
}: Props) {
  const [nis, setNis] = useState<string>("");
  const [amount, setAmount] = useState(0);
  const [files, setFiles] = useState<File[]>([]);

  const student = students.find((item) => item.nis === nis);
  const amountErrorCode = student
    ? validateWithdrawalAmount(amount, student.balance, maxPerTransaction)
    : null;
  const errorText = formatAmountError(amountErrorCode, student, maxPerTransaction);
  const canSubmit = Boolean(student) && amount > 0 && amountErrorCode === null;
  const sourceLabel = from === "drawer" ? m.withdrawal_source_drawer() : m.withdrawal_source_safe();
  const remainingLimit = remainingTransactionLimit(amount, maxPerTransaction);

  const resetAndClose = () => {
    setNis("");
    setAmount(0);
    setFiles([]);
    onOpenChange(false);
  };

  const handleSubmit = () => {
    if (!student || !canSubmit) return;
    onSave({
      nis: student.nis,
      amount,
      from,
      requester,
      evidenceCount: files.length,
    });
    resetAndClose();
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{m.withdrawal_record()}</SheetTitle>
          <SheetDescription>
            {m.withdrawal_record_desc({ source: sourceLabel.toLowerCase() })}
          </SheetDescription>
        </SheetHeader>
        <SheetBody>
          <div className="flex flex-col gap-4">
            <Field
              label={m.withdrawal_form_student()}
              hint={
                student
                  ? m.withdrawal_form_balance_hint({
                      balance: formatRupiah(student.balance),
                      limit: formatRupiah(maxPerTransaction),
                    })
                  : undefined
              }
            >
              <Select
                value={nis || undefined}
                onValueChange={setNis}
                placeholder={m.withdrawal_form_student_placeholder()}
                options={students.map((item) => ({
                  value: item.nis,
                  label: `${item.name} (${item.classCode})`,
                  hint: item.nis,
                }))}
              />
            </Field>
            <Field
              label={m.withdrawal_form_amount()}
              error={amount > 0 ? errorText : undefined}
              hint={
                student && amount > 0 && !errorText
                  ? `${m.withdrawal_form_remaining_limit({ remaining: formatRupiah(remainingLimit) })} · ${m.withdrawal_form_remaining_balance({ balance: formatRupiah(student.balance - amount) })}`
                  : undefined
              }
            >
              <RupiahInput value={amount} onValueChange={setAmount} />
            </Field>
            <Field label={m.withdrawal_form_evidence()} hint={m.withdrawal_form_evidence_hint()}>
              <FileDrop files={files} onFiles={setFiles} />
            </Field>
          </div>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={resetAndClose}>
            {m.withdrawal_form_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            disabled={!canSubmit}
            onClick={handleSubmit}
          >
            {m.withdrawal_form_submit()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

function formatAmountError(
  code: ReturnType<typeof validateWithdrawalAmount>,
  student: StudentAccount | undefined,
  maxPerTransaction: number,
): string | undefined {
  if (!code || code === "empty" || !student) return undefined;
  if (code === "non_integer") return m.withdrawal_err_non_integer();
  if (code === "exceeds_max") {
    return m.withdrawal_err_exceeds_max({ max: formatRupiah(maxPerTransaction) });
  }
  return m.withdrawal_err_exceeds_balance({
    student: student.name,
    balance: formatRupiah(student.balance),
  });
}
