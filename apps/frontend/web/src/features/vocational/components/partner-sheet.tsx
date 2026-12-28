import type { VocationalPartner } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { vocationalApi } from "../hooks/vocational-api";
import { partnerKinds } from "../model/partner-kinds";

const kinds = Object.entries(partnerKinds).map(([value, label]) => ({ value, label: label() }));

/** Adds a partner or changes one (0066 FR-001). */
export function PartnerSheet({
  unit,
  partner,
  onSaved,
  onClose,
}: {
  unit: string;
  partner?: VocationalPartner;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [archived, archive] = useState(partner?.archived ?? false);
  const [agreement, agree] = useState(partner?.agreement ?? "");
  const [kind, setKind] = useState<string | undefined>(partner?.kind);
  const own = kind === "school";
  const agreed = !own && agreement.trim() !== "";
  return (
    <FormDialog
      title={partner ? m.voc_partner_change() : m.voc_partner_add()}
      submit={m.voc_partner_save()}
      send={(_, form) => {
        const until = formText(form, "agreementUntil");
        return vocationalApi.savePartner(
          unit,
          {
            name: formText(form, "name"),
            kind: formText(form, "kind") as VocationalPartner["kind"],
            address: formText(form, "address"),
            contact: formText(form, "contact"),
            agreement: own ? "" : agreement.trim(),
            ...(agreed && until && { agreementUntil: until }),
            archived,
          },
          partner,
        );
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.voc_partner_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={160}
              pattern=".*\S.*"
              placeholder={m.voc_partner_example()}
              defaultValue={partner?.name}
            />
          </Field>
          <Field label={m.voc_partner_kind()} error={errors.kind}>
            <Select
              name="kind"
              required
              placeholder={m.voc_partner_kind_pick()}
              defaultValue={partner?.kind}
              options={kinds}
              onValueChange={(next) => {
                setKind(next);
                changed();
              }}
            />
          </Field>
          <Field label={m.voc_address()} error={errors.address}>
            <Input name="address" maxLength={300} defaultValue={partner?.address} />
          </Field>
          <Field label={m.voc_contact()} hint={m.voc_contact_hint()} error={errors.contact}>
            <Input name="contact" maxLength={160} defaultValue={partner?.contact} />
          </Field>
          {!own && (
            <Field label={m.voc_agreement()} hint={m.voc_agreement_hint()} error={errors.agreement}>
              <Input
                name="agreement"
                maxLength={100}
                value={agreement}
                onChange={(event) => agree(event.target.value)}
              />
            </Field>
          )}
          {agreed && (
            <Field label={m.voc_agreement_until()} error={errors.agreementUntil}>
              <DatePicker
                name="agreementUntil"
                required
                defaultValue={partner?.agreementUntil}
                onChange={changed}
              />
            </Field>
          )}
          {partner && (
            <Check
              label={m.voc_partner_archive()}
              checked={archived}
              onChange={(on) => {
                archive(on);
                changed();
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
