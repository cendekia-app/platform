import type { SignupContact } from "@cendekia/api-client/billing";
import type { UnitSummary } from "@cendekia/api-client/org";
import type { CreateStaffRequestGender } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormDialog, text } from "~/components/form-dialog";
import { ChoiceField } from "~/components/record-fields";

import { inviteFirstOperator } from "../model/first-operator";

const genders: Record<CreateStaffRequestGender, () => string> = {
  female: m.staff_female,
  male: m.staff_male,
};

/** Invites the person who will run a school's data. It starts with the sender of the request, who often is that person. */
export function OperatorForm({
  unit,
  contact,
  onClose,
}: {
  unit: UnitSummary;
  contact: SignupContact | undefined;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.console_signup_operator_title()}
      description={m.console_signup_operator_about({ school: unit.name })}
      submit={m.console_signup_operator_send()}
      saved={m.console_signup_operator_done()}
      onClose={onClose}
      send={(form, key) =>
        inviteFirstOperator(
          unit.id,
          {
            fullName: text(form, "fullName") ?? "",
            gender: text(form, "gender") as CreateStaffRequestGender,
            email: text(form, "email") ?? "",
          },
          key,
        )
      }
    >
      {(errors) => (
        <>
          <Field label={m.console_signup_operator_name()} error={errors.fullName}>
            <Input name="fullName" required maxLength={150} defaultValue={contact?.name} />
          </Field>
          <ChoiceField
            label={m.staff_gender()}
            name="gender"
            words={genders}
            error={errors.gender}
          />
          <Field
            label={m.console_signup_operator_email()}
            hint={m.console_signup_operator_email_hint()}
            error={errors.email}
          >
            <Input
              name="email"
              type="email"
              required
              maxLength={254}
              defaultValue={contact?.email}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
