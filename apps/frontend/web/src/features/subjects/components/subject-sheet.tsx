import type { Subject, SubjectCategory, SubjectReporting } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Switch } from "@cendekia/ui/components/switch";
import { useId, useState } from "react";

import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { isScale } from "~/lib/grade-scales";

import { subjectsApi } from "../hooks/subjects-api";
import { categories, reportings } from "../model/subject";
import { limitsOf, ScaleFields } from "./scale-fields";

/** One subject: its name, group, how a report shows it and where. */
export function SubjectSheet({
  unit,
  subject,
  position,
  onSaved,
  onClose,
}: {
  unit: string;
  /** The subject to change; without one a new one is added. */
  subject?: Subject;
  position: number;
  onSaved: (saved: Subject) => void;
  onClose: () => void;
}) {
  const [reporting, report] = useState<SubjectReporting>(subject?.reporting ?? "score");
  const [scale, setScale] = useState<string>(subject?.scale ?? "");
  const [active, activate] = useState(!subject?.archived);
  return (
    <FormDialog
      title={subject ? m.sub_edit() : m.sub_add()}
      submit={subject ? m.sub_save() : m.sub_add()}
      send={(_, form) => {
        const body = {
          name: formText(form, "name"),
          nameArabic: formText(form, "nameArabic"),
          nameEnglish: formText(form, "nameEnglish"),
          ...(reporting === "score" &&
            isScale(scale) && { scale, gradeLimits: limitsOf(form, scale) }),
          category: formText(form, "category") as SubjectCategory,
          reporting,
          position: Number(formText(form, "position")),
        };
        return subject
          ? subjectsApi.change(unit, subject, { ...body, archived: !active })
          : subjectsApi.add(unit, { ...body, code: formText(form, "code") });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <NameFields {...{ subject, errors }} />
          <div className="grid gap-5 sm:grid-cols-2">
            {!subject && (
              <Field label={m.sub_code()} error={errors.code}>
                <Input
                  name="code"
                  required
                  minLength={2}
                  maxLength={12}
                  pattern="[A-Za-z0-9\-]{2,12}"
                  title={m.sub_code_invalid()}
                  placeholder={m.sub_code_example()}
                  className="uppercase placeholder:normal-case"
                />
              </Field>
            )}
            <Field label={m.sub_group()} error={errors.category}>
              <Select
                name="category"
                defaultValue={subject?.category ?? "general"}
                onValueChange={changed}
                options={Object.entries(categories).map(([value, label]) => ({
                  value,
                  label: label(),
                }))}
              />
            </Field>
            <Field label={m.sub_position()} error={errors.position}>
              <Input
                name="position"
                required
                inputMode="numeric"
                maxLength={3}
                pattern="[1-9][0-9]?|1[0-9]{2}|200"
                title={m.sub_position_invalid()}
                defaultValue={subject?.position ?? position}
              />
            </Field>
          </div>
          <ReportingField
            value={reporting}
            onChange={(value) => {
              changed();
              report(value);
            }}
          />
          {reporting === "score" && (
            <ScaleFields
              {...{ subject, scale, errors }}
              onScale={(next) => {
                changed();
                setScale(next);
              }}
            />
          )}
          {subject && (
            <InUse
              active={active}
              onChange={(on) => {
                changed();
                activate(on);
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

function ReportingField({
  value,
  onChange,
}: {
  value: SubjectReporting;
  onChange: (value: SubjectReporting) => void;
}) {
  return (
    <Field label={m.sub_reporting()}>
      <ChoiceGroup value={value} onValueChange={(next) => onChange(next as SubjectReporting)}>
        {(Object.keys(reportings) as SubjectReporting[]).map((key) => (
          <ChoiceItem key={key} value={key}>
            <span className="block font-medium">{reportings[key].label()}</span>
            <span className="block text-muted-foreground">{reportings[key].hint()}</span>
          </ChoiceItem>
        ))}
      </ChoiceGroup>
    </Field>
  );
}

function InUse({ active, onChange }: { active: boolean; onChange: (on: boolean) => void }) {
  const inUse = useId();
  return (
    <div className="flex items-start justify-between gap-4 border-t pt-5 text-sm">
      <label htmlFor={inUse} className="min-w-0">
        <span className="block font-medium">{m.sub_archive()}</span>
        <span className="block text-muted-foreground">{m.sub_archive_hint()}</span>
      </label>
      <Switch id={inUse} checked={active} onCheckedChange={onChange} />
    </div>
  );
}

function NameFields({ subject, errors }: { subject: Subject | undefined; errors: FormErrors }) {
  return (
    <>
      <Field label={m.sub_name()} error={errors.name}>
        <Input
          name="name"
          required
          minLength={2}
          maxLength={100}
          placeholder={m.sub_name_example()}
          defaultValue={subject?.name}
        />
      </Field>
      <Field
        label={m.sub_name_arabic()}
        hint={m.sub_name_arabic_hint()}
        error={errors.nameArabic}
        optional
      >
        <Input
          name="nameArabic"
          lang="ar"
          dir="rtl"
          maxLength={100}
          defaultValue={subject?.nameArabic}
        />
      </Field>
      <Field
        label={m.sub_name_english()}
        hint={m.sub_name_english_hint()}
        error={errors.nameEnglish}
        optional
      >
        <Input name="nameEnglish" lang="en" maxLength={100} defaultValue={subject?.nameEnglish} />
      </Field>
    </>
  );
}
