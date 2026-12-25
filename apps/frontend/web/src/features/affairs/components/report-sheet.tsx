import type { ConductReport, ConductRule } from "@cendekia/api-client/affairs";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { affairsApi } from "../hooks/affairs-api";
import { PupilField } from "./pupil-fields";

/** The rules to choose from. A corrected report may keep a rule the school has dropped since. */
function choices(rules: readonly ConductRule[], kept: ConductRule | undefined) {
  const all = kept && !rules.some(({ id }) => id === kept.id) ? [kept, ...rules] : rules;
  return all.map(({ id, title, points }) => ({
    value: id,
    label: title,
    hint: m.aff_points({ count: formatNumber(points) }),
  }));
}

/** Reports a breach, or corrects a report that nobody has concluded. */
export function ReportSheet({
  unit,
  rules,
  report,
  onSaved,
  onClose,
}: {
  unit: string;
  rules: readonly ConductRule[];
  report?: ConductReport;
  onSaved: (saved: ConductReport) => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <FormDialog
      title={report ? m.aff_conduct_edit() : m.aff_conduct_add()}
      submit={m.aff_conduct_save()}
      send={(key, form) => {
        const body = {
          studentId: formText(form, "studentId"),
          ruleId: formText(form, "ruleId"),
          happenedOn: formText(form, "happenedOn"),
          note: formText(form, "note"),
        };
        return report
          ? affairsApi.saveReport(unit, report, body)
          : affairsApi.report(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <PupilField
            unit={unit}
            start={report && { classId: report.classId, studentId: report.pupil.id }}
            error={errors.studentId}
            onChange={changed}
          />
          <Field label={m.aff_rule()} error={errors.ruleId}>
            <SearchSelect
              name="ruleId"
              required
              defaultValue={report?.rule.id}
              onValueChange={changed}
              options={choices(rules, report?.rule)}
            />
          </Field>
          <Field label={m.aff_date()} error={errors.happenedOn}>
            <DatePicker
              name="happenedOn"
              required
              max={today}
              defaultValue={report?.happenedOn ?? today}
              onChange={changed}
            />
          </Field>
          <Field label={m.aff_conduct_what()} hint={m.aff_conduct_what_hint()} error={errors.note}>
            <Textarea name="note" required maxLength={2000} defaultValue={report?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
