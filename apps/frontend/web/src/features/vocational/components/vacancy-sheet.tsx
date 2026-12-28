import type { VocationalPartner, VocationalVacancy } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { vocationalApi } from "../hooks/vocational-api";

/** Publishes a vacancy of a partner to pupils and guardians, or changes one (0066 FR-002). */
export function VacancySheet({
  unit,
  partners,
  vacancy,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  partners: readonly VocationalPartner[];
  vacancy?: VocationalVacancy;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [closed, close] = useState(vacancy?.closed ?? false);
  return (
    <FormDialog
      title={vacancy ? m.voc_vacancy_change() : m.voc_vacancy_add()}
      description={m.voc_vacancy_hint()}
      submit={vacancy ? m.voc_vacancy_save() : m.voc_vacancy_add()}
      send={(_, form) =>
        vocationalApi.saveVacancy(
          unit,
          vacancy?.partnerId ?? formText(form, "partnerId"),
          {
            title: formText(form, "title"),
            description: formText(form, "description"),
            how: formText(form, "how"),
            until: formText(form, "until"),
            closed,
          },
          vacancy,
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!vacancy && (
            <Field label={m.voc_partner()} error={errors.partnerId}>
              <SearchSelect
                name="partnerId"
                required
                placeholder={m.voc_partner_pick()}
                onValueChange={changed}
                options={partners
                  .filter(({ archived }) => !archived)
                  .map(({ id, name }) => ({ value: id, label: name }))}
              />
            </Field>
          )}
          <Field label={m.voc_vacancy_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={160}
              pattern=".*\S.*"
              placeholder={m.voc_vacancy_example()}
              defaultValue={vacancy?.title}
            />
          </Field>
          <Field label={m.voc_vacancy_description()} error={errors.description}>
            <Textarea
              name="description"
              required
              maxLength={2000}
              defaultValue={vacancy?.description}
            />
          </Field>
          <Field label={m.pkl_vacancy_how()} hint={m.voc_vacancy_how_hint()} error={errors.how}>
            <Textarea name="how" required maxLength={500} defaultValue={vacancy?.how} />
          </Field>
          <Field label={m.pkl_vacancy_until()} error={errors.until}>
            <DatePicker
              name="until"
              required
              today={today}
              min={vacancy ? undefined : today}
              defaultValue={vacancy?.until}
              onChange={changed}
            />
          </Field>
          {vacancy && (
            <Check
              label={m.voc_vacancy_close()}
              checked={closed}
              onChange={(on) => {
                close(on);
                changed();
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
