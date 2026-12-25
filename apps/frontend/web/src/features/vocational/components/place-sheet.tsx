import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";

import { keys, vocationalApi } from "../hooks/vocational-api";
import { pickedFrom } from "../model/picked";
import { openPartners } from "../model/standing";
import { PupilsField, sendPupils } from "./pupils-field";
import { TermsFields, termsOf } from "./terms-fields";

/** Places pupils at one partner: all of them, or none (0066 FR-003). */
export function PlaceSheet({
  unit,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [picked, pick] = useState(() => pickedFrom());
  const [starts, setStarts] = useState("");
  const partners = useQuery({
    queryKey: keys.partners(unit),
    queryFn: () => vocationalApi.partners(unit),
  });
  const open = openPartners(partners.data?.items ?? [], today);
  return (
    <FormDialog
      title={m.voc_place()}
      submit={m.voc_place()}
      wide
      send={(_, form) =>
        sendPupils(picked, (studentIds) =>
          vocationalApi.place(unit, {
            ...termsOf(form),
            partnerId: formText(form, "partnerId"),
            starts,
            ends: formText(form, "ends"),
            studentIds,
          }),
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <ListState
            query={partners}
            explain={errorMessage}
            empty={
              partners.data && open.length === 0 ? (
                <p className="text-sm text-muted-foreground">{m.voc_partner_first()}</p>
              ) : undefined
            }
          >
            {() => (
              <Field label={m.voc_partner()} error={errors.partnerId}>
                <SearchSelect
                  name="partnerId"
                  required
                  placeholder={m.voc_partner_pick()}
                  onValueChange={changed}
                  options={open.map(({ id, name, agreementUntil }) => ({
                    value: id,
                    label: name,
                    hint:
                      agreementUntil &&
                      m.voc_agreement_until_short({ day: shortPlainDay(agreementUntil) }),
                  }))}
                />
              </Field>
            )}
          </ListState>
          <div className="grid items-start gap-5 sm:grid-cols-2">
            <Field label={m.voc_starts()} error={errors.starts}>
              <DatePicker
                name="starts"
                required
                today={today}
                onChange={(day) => {
                  setStarts(day);
                  changed();
                }}
              />
            </Field>
            <Field label={m.voc_ends()} error={errors.ends}>
              <DatePicker
                name="ends"
                required
                today={today}
                min={starts || undefined}
                onChange={changed}
              />
            </Field>
          </div>
          <TermsFields unit={unit} errors={errors} onChange={changed} />
          <PupilsField
            {...{ unit, today, picked }}
            onPick={(next) => {
              pick(next);
              changed();
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
