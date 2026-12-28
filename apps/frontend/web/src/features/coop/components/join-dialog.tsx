import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { coopApi, keys } from "../hooks/coop-api";
import { idOf } from "../model/people";

/** Makes a member of staff or a pupil a member (0071 FR-002). */
export function JoinDialog({
  unit,
  onSaved,
  onClose,
}: {
  unit: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const people = useQuery({ queryKey: keys.people(unit), queryFn: () => coopApi.people(unit) });
  const [who, choose] = useState("");
  const [today] = useState(() => formatIsoDate(new Date()));
  const others = people.data?.items.filter(({ memberId }) => !memberId) ?? [];
  const person = others.find((one) => idOf(one) === who);
  return (
    <FormDialog
      title={m.cps_join()}
      submit={m.cps_join_do()}
      send={(_, form) =>
        coopApi.join(
          unit,
          person?.studentId
            ? { studentId: person.studentId, guardianAgreedOn: formText(form, "agreedOn") }
            : { staffId: person?.staffId },
        )
      }
      onSaved={({ number }) =>
        onSaved(m.cps_joined({ name: person?.name ?? "", number: formatNumber(number) }))
      }
      onClose={onClose}
    >
      {(errors, changed) => (
        <ListState query={people} explain={errorMessage}>
          {() => (
            <>
              <Field label={m.cps_who()} error={errors.who}>
                <SearchSelect
                  name="who"
                  required
                  value={who}
                  onValueChange={(next) => {
                    choose(next);
                    changed();
                  }}
                  options={others.map((one) => ({
                    value: idOf(one),
                    label: one.name,
                    hint: one.className || m.cps_staff(),
                  }))}
                />
              </Field>
              {person?.studentId && (
                <Field
                  label={m.cps_agreed_on()}
                  hint={m.cps_agreed_hint()}
                  error={errors.agreedOn ?? errors.guardianAgreedOn}
                >
                  <DatePicker name="agreedOn" required max={today} onChange={changed} />
                </Field>
              )}
            </>
          )}
        </ListState>
      )}
    </FormDialog>
  );
}
