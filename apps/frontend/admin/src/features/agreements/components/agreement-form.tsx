import { createAgreement, updateAgreement, type Agreement } from "@cendekia/api-client/entitlement";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { type FormErrors, FormDialog, text } from "~/components/form-dialog";
import { FoundationField } from "~/components/record-fields";
import { matchOptions, writeOptions } from "~/lib/console-api";
import { usePlans } from "~/lib/use-plans";

type AgreementDraft = Pick<Agreement, "planCode" | "studentQuota">;

/** Records a foundation's licence as signed, or corrects one: its plan, student quota and dates. */
export function AgreementForm({
  agreement,
  foundation,
  draft,
  onClose,
}: {
  agreement?: Agreement;
  foundation?: string;
  /** What the foundation asked for, to start a new licence with. */
  draft?: AgreementDraft;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={agreement ? m.console_agreement_edit() : m.console_agreement_new()}
      description={agreement ? undefined : m.console_agreement_new_hint()}
      onClose={onClose}
      send={(form, key) => {
        const body = {
          reference: text(form, "reference") ?? "",
          planCode: text(form, "planCode") ?? "",
          studentQuota: Number(text(form, "studentQuota")),
          startsOn: text(form, "startsOn") ?? "",
          endsOn: text(form, "endsOn") ?? "",
          note: text(form, "note"),
        };
        return agreement
          ? updateAgreement(agreement.id, body, matchOptions(agreement.version))
          : createAgreement(
              { ...body, foundationId: foundation ?? text(form, "foundationId") ?? "" },
              writeOptions(key),
            );
      }}
    >
      {(errors) => (
        <>
          {!agreement && !foundation && <FoundationField error={errors.foundationId} />}
          <Field label={m.console_reference()} error={errors.reference}>
            <Input
              name="reference"
              required
              maxLength={80}
              defaultValue={agreement?.reference}
              placeholder={m.console_reference_example()}
            />
          </Field>
          <Terms agreement={agreement} draft={draft} errors={errors} />
          <Field label={m.console_note()} optional hint={m.console_note_hint()}>
            <Textarea name="note" maxLength={500} defaultValue={agreement?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function Terms({
  agreement,
  draft = agreement,
  errors,
}: {
  agreement?: Agreement;
  draft?: AgreementDraft;
  errors: FormErrors;
}) {
  const [start, setStart] = useState(agreement?.startsOn ?? "");
  const { plans } = usePlans();
  const choices = plans
    .filter((plan) => plan.active || plan.code === draft?.planCode)
    .map((plan) => ({ value: plan.code, label: plan.name }));
  return (
    <>
      <div className="grid items-start gap-4 sm:grid-cols-2">
        <Field label={m.prepaid_plan()} error={errors.planCode}>
          <Select
            key={choices.length}
            name="planCode"
            required
            defaultValue={draft?.planCode}
            placeholder={m.group_prompt()}
            options={choices}
          />
        </Field>
        <Field label={m.console_quota()} error={errors.studentQuota}>
          <Input
            name="studentQuota"
            required
            inputMode="numeric"
            pattern="[1-9][0-9]{0,5}"
            title={m.console_quota_format()}
            defaultValue={draft?.studentQuota}
          />
        </Field>
      </div>
      <div className="grid items-start gap-4 sm:grid-cols-2">
        <Field label={m.console_starts()} error={errors.startsOn}>
          <DatePicker name="startsOn" required value={start} onChange={setStart} />
        </Field>
        <Field label={m.console_ends()} error={errors.endsOn}>
          <DatePicker
            name="endsOn"
            required
            min={start || undefined}
            defaultValue={agreement?.endsOn}
          />
        </Field>
      </div>
    </>
  );
}
