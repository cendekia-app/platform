import type { FoundationMember, FoundationProfile } from "@cendekia/api-client/consolidation";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { governanceApi } from "../hooks/governance-api";
import { formOf, organs, withMember } from "../model/profile";

type Shared = {
  unit: string;
  profile: FoundationProfile;
  onSaved: () => void;
  onClose: () => void;
};

const dayOf = (form: FormData, name: string) => formText(form, name) || undefined;

/** The papers and the contacts of the foundation. */
export function ProfileDialog({ unit, profile, onSaved, onClose }: Shared) {
  const paper = (name: "deed" | "decree", label: string, day: string, changed: () => void) => (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label={label}>
        <Input name={`${name}Number`} maxLength={100} defaultValue={profile[name].number} />
      </Field>
      <Field label={day}>
        <DatePicker
          name={`${name}On`}
          clearable
          max={profile.today}
          today={profile.today}
          defaultValue={profile[name].on}
          onChange={changed}
        />
      </Field>
    </div>
  );
  return (
    <FormDialog
      wide
      title={m.gov_profile_change()}
      description={m.gov_profile_about()}
      submit={m.gov_save()}
      send={(_, form) =>
        governanceApi.saveProfile(
          unit,
          profile.version,
          formOf(profile, {
            deed: { number: formText(form, "deedNumber"), on: dayOf(form, "deedOn") },
            decree: { number: formText(form, "decreeNumber"), on: dayOf(form, "decreeOn") },
            taxNumber: formText(form, "taxNumber").replace(/[.\-\s]/g, ""),
            address: formText(form, "address"),
            phone: formText(form, "phone"),
            email: formText(form, "email"),
            website: formText(form, "website"),
          }),
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {paper("deed", m.gov_deed_number(), m.gov_deed_on(), changed)}
          {paper("decree", m.gov_decree_number(), m.gov_decree_on(), changed)}
          <Field label={m.gov_tax()} hint={m.gov_tax_hint()} error={errors.taxNumber}>
            <Input
              name="taxNumber"
              inputMode="numeric"
              pattern="([0-9][.\- ]*){15,16}"
              title={m.gov_tax_hint()}
              className="tabular"
              defaultValue={profile.taxNumber}
            />
          </Field>
          <Field label={m.gov_address()} error={errors.address}>
            <Textarea name="address" maxLength={500} defaultValue={profile.address} />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.gov_phone()} error={errors.phone}>
              <Input
                name="phone"
                type="tel"
                maxLength={30}
                pattern="[0-9+\(\) \-]*"
                title={m.gov_phone_wrong()}
                defaultValue={profile.phone}
              />
            </Field>
            <Field label={m.gov_email()} error={errors.email}>
              <Input name="email" type="email" maxLength={200} defaultValue={profile.email} />
            </Field>
          </div>
          <Field label={m.gov_website()} error={errors.website}>
            <Input
              name="website"
              maxLength={200}
              pattern="\S*"
              title={m.gov_website_wrong()}
              defaultValue={profile.website}
              placeholder="www.contoh.sch.id"
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

/** One seat in an organ of the foundation. */
export function MemberDialog({
  unit,
  profile,
  at,
  onRemove,
  onSaved,
  onClose,
}: Shared & { at?: number; onRemove: (at: number) => void }) {
  const member = at === undefined ? undefined : profile.members[at];
  const day = (name: "from" | "until", label: string, changed: () => void) => (
    <Field label={label}>
      <DatePicker
        name={name}
        clearable
        today={profile.today}
        defaultValue={member?.[name]}
        onChange={changed}
      />
    </Field>
  );
  return (
    <FormDialog
      title={member ? m.gov_member_change() : m.gov_member_add()}
      submit={m.gov_save()}
      send={(_, form) => {
        const [from, until] = [dayOf(form, "from"), dayOf(form, "until")];
        if (from && until && until < from) throw new FormError(m.gov_member_term_wrong());
        const next: FoundationMember = {
          organ: formText(form, "organ") as FoundationMember["organ"],
          name: formText(form, "name"),
          position: formText(form, "position"),
          from,
          until,
        };
        return governanceApi.saveProfile(
          unit,
          profile.version,
          formOf(profile, { members: withMember(profile.members, at, next) }),
        );
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.gov_member_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={200}
              pattern=".*\S.*"
              defaultValue={member?.name}
            />
          </Field>
          <Field label={m.gov_member_organ()} error={errors.organ}>
            <Select
              name="organ"
              required
              defaultValue={member?.organ ?? "management"}
              options={organs.map(({ key, label }) => ({ value: key, label: label() }))}
            />
          </Field>
          <Field label={m.gov_member_position()} error={errors.position}>
            <Input
              name="position"
              required
              maxLength={100}
              pattern=".*\S.*"
              defaultValue={member?.position}
              placeholder={m.gov_member_position_example()}
            />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            {day("from", m.gov_member_from(), changed)}
            {day("until", m.gov_member_until(), changed)}
          </div>
          {at !== undefined && (
            <Button variant="ghost" className="self-start" onClick={() => onRemove(at)}>
              {m.gov_member_remove()}
            </Button>
          )}
        </>
      )}
    </FormDialog>
  );
}
