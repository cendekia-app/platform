import type { FoundationAudit } from "@cendekia/api-client/consolidation";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { governanceApi } from "../hooks/governance-api";
import type { Governed } from "../model/reader";

/** Plans an audit of one school, or changes one that is still open. The school stays. */
export function AuditForm({
  unit,
  today,
  schools,
  audit,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  schools: Governed<FoundationAudit>["schools"];
  audit?: FoundationAudit;
  onSaved: () => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      wide
      title={audit ? m.gov_audit_change() : m.gov_audit_plan()}
      description={m.gov_audit_plan_about()}
      submit={m.gov_save()}
      send={(key, form) => {
        const body = {
          schoolId: audit?.schoolId ?? formText(form, "schoolId"),
          subject: formText(form, "subject"),
          lead: formText(form, "lead"),
          checkedFrom: formText(form, "checkedFrom"),
          checkedTo: formText(form, "checkedTo"),
          startsOn: formText(form, "startsOn"),
          endsOn: formText(form, "endsOn"),
        };
        if (body.checkedTo < body.checkedFrom) throw new FormError(m.gov_audit_period_wrong());
        if (body.endsOn < body.startsOn) throw new FormError(m.gov_audit_days_wrong());
        return audit
          ? governanceApi.changeAudit(unit, audit, body)
          : governanceApi.planAudit(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const day = (name: "checkedFrom" | "checkedTo" | "startsOn" | "endsOn", label: string) => (
          <Field label={label} error={errors[name]}>
            <DatePicker
              name={name}
              required
              today={today}
              defaultValue={audit?.[name]}
              onChange={changed}
            />
          </Field>
        );
        return (
          <>
            {!audit && (
              <Field label={m.gov_school()} error={errors.schoolId}>
                <SearchSelect
                  name="schoolId"
                  required
                  placeholder={m.gov_pick_school()}
                  options={schools.map(({ id, name }) => ({ value: id, label: name }))}
                />
              </Field>
            )}
            <Field label={m.gov_audit_subject()} error={errors.subject}>
              <Input
                name="subject"
                required
                maxLength={200}
                pattern=".*\S.*"
                defaultValue={audit?.subject}
                placeholder={m.gov_audit_subject_example()}
              />
            </Field>
            <Field label={m.gov_audit_lead()} error={errors.lead}>
              <Input
                name="lead"
                required
                maxLength={200}
                pattern=".*\S.*"
                defaultValue={audit?.lead}
              />
            </Field>
            <div className="grid gap-5 sm:grid-cols-2">
              {day("checkedFrom", m.gov_audit_checked_from())}
              {day("checkedTo", m.gov_audit_checked_to())}
              {day("startsOn", m.gov_audit_starts())}
              {day("endsOn", m.gov_audit_ends())}
            </div>
          </>
        );
      }}
    </FormDialog>
  );
}
