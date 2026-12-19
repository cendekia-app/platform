import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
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
import { CheckIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

import {
  previewDeductionBatch,
  validateDeductionAmount,
  type ClassStudent,
  type CreateDeductionBatchInput,
  type DeductionPurposeOption,
} from "../model/deduction-repository";

type Props = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  purposes: DeductionPurposeOption[];
  students: ClassStudent[];
  requester: string;
  onSave: (input: CreateDeductionBatchInput) => void;
};

export function DeductionFormSheet({
  open,
  onOpenChange,
  purposes,
  students,
  requester,
  onSave,
}: Props) {
  const [target, setTarget] = useState<"class" | "student">("class");
  const [purposeId, setPurposeId] = useState(() => purposes[0]?.id ?? "");
  const [nis, setNis] = useState<string>("");
  const [amount, setAmount] = useState(() => purposes[0]?.max ?? 0);

  const purpose = purposes.find((item) => item.id === purposeId) ?? purposes[0];
  const preview = useMemo(
    () => previewDeductionBatch(students, target, nis || undefined, amount),
    [students, target, nis, amount],
  );

  const amountErrorCode = validateDeductionAmount(amount, purpose?.max);
  const errorText =
    preview.total === null
      ? m.deduction_total_invalid()
      : formatDeductionError(amountErrorCode, purpose?.max);
  const canSubmit =
    Boolean(purpose) &&
    preview.total !== null &&
    amountErrorCode === null &&
    preview.charged.length > 0;

  const handlePurposeChange = (nextId: string) => {
    setPurposeId(nextId);
    const chosen = purposes.find((item) => item.id === nextId);
    setAmount(chosen?.max ?? 0);
  };

  const handleSubmit = () => {
    if (!purpose || !canSubmit) return;
    onSave({
      purposeId: purpose.id,
      target,
      nis: target === "student" ? nis : undefined,
      amount,
      requester,
    });
    onOpenChange(false);
  };

  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent width="lg">
        <SheetHeader>
          <SheetTitle>{m.deduction_request_action()}</SheetTitle>
          <SheetDescription>{m.deduction_form_desc()}</SheetDescription>
        </SheetHeader>
        <SheetBody>
          <div className="flex flex-col gap-5">
            <Field label={m.deduction_form_purpose()} hint={m.deduction_form_purpose_hint()}>
              <ChoiceGroup value={purpose?.id ?? ""} onValueChange={handlePurposeChange}>
                {purposes.map((item) => (
                  <ChoiceItem key={item.id} value={item.id}>
                    <span className="flex items-center justify-between gap-2">
                      <span className="font-medium">{item.name}</span>
                      <span className="text-muted-foreground tabular">
                        {item.max
                          ? m.deduction_form_max_hint({ amount: formatRupiah(item.max) })
                          : m.deduction_form_no_limit()}
                      </span>
                    </span>
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </Field>

            <TargetSelector
              target={target}
              onTargetChange={setTarget}
              nis={nis}
              onNisChange={setNis}
              students={students}
            />

            <Field label={m.deduction_form_amount()} error={amount > 0 ? errorText : undefined}>
              <RupiahInput value={amount} onValueChange={setAmount} />
            </Field>

            <BatchPreview
              chargedCount={preview.charged.length}
              total={preview.total}
              skipped={preview.skipped}
            />
          </div>
        </SheetBody>
        <SheetFooter>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>
            {m.deduction_form_cancel()}
          </Button>
          <Button
            variant="primary"
            className="sm:ml-auto"
            disabled={!canSubmit}
            onClick={handleSubmit}
          >
            <CheckIcon />
            {m.deduction_form_submit({ count: preview.charged.length })}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

function TargetSelector({
  target,
  onTargetChange,
  nis,
  onNisChange,
  students,
}: {
  target: "class" | "student";
  onTargetChange: (value: "class" | "student") => void;
  nis: string;
  onNisChange: (value: string) => void;
  students: ClassStudent[];
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label={m.deduction_form_target()}>
        <Segmented
          label={m.deduction_form_target()}
          value={target}
          onChange={onTargetChange}
          options={[
            { value: "class", label: m.deduction_form_target_class() },
            { value: "student", label: m.deduction_form_target_student() },
          ]}
        />
      </Field>
      {target === "class" ? (
        <Field label={m.deduction_form_class()}>
          <Select
            value="4B"
            options={[
              {
                value: "4B",
                label: m.deduction_class_tag({ classCode: "4B" }),
                hint: String(students.length),
              },
            ]}
          />
        </Field>
      ) : (
        <Field label={m.deduction_form_student()}>
          <Select
            value={nis || undefined}
            onValueChange={onNisChange}
            placeholder={m.deduction_form_student_placeholder()}
            options={students.map((student) => ({
              value: student.nis,
              label: student.name,
              hint: student.nis,
            }))}
          />
        </Field>
      )}
    </div>
  );
}

function BatchPreview({
  chargedCount,
  total,
  skipped,
}: {
  chargedCount: number;
  total: number | null;
  skipped: (ClassStudent & { skipReason: string })[];
}) {
  return (
    <div className="rounded-xl bg-subtle p-4">
      <div className="flex flex-wrap items-baseline gap-x-6 gap-y-2">
        <div>
          <div className="text-sm text-muted-foreground">{m.deduction_form_charged_count()}</div>
          <div className="text-xl font-semibold tabular">{chargedCount}</div>
        </div>
        <div>
          <div className="text-sm text-muted-foreground">{m.deduction_form_total()}</div>
          <div className="text-xl font-semibold tabular">
            {total === null ? "—" : formatRupiah(total)}
          </div>
        </div>
      </div>
      {skipped.length > 0 && (
        <div className="mt-3 border-t pt-3">
          <div className="text-sm font-medium">
            {m.deduction_form_skipped_heading({ count: skipped.length })}
          </div>
          <ul className="mt-1.5 flex flex-col gap-1 text-sm text-muted-foreground">
            {skipped.map((student) => (
              <li key={student.nis} className="flex justify-between gap-4">
                <span>{student.name}</span>
                <span>
                  {student.skipReason === "frozen"
                    ? m.deduction_skip_frozen()
                    : m.deduction_skip_transferred()}
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

function formatDeductionError(
  code: ReturnType<typeof validateDeductionAmount>,
  purposeMax: number | undefined,
): string | undefined {
  if (!code || code === "empty") return undefined;
  if (code === "non_integer") return m.deduction_err_non_integer();
  if (purposeMax !== undefined) {
    return m.deduction_err_exceeds_max({ max: formatRupiah(purposeMax) });
  }
  return undefined;
}
