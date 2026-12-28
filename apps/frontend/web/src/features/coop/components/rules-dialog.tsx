import type { CoopRules, CoopStaff } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { NamesField } from "~/components/forms/names-field";

import { coopApi, keys } from "../hooks/coop-api";

type Props = { unit: string; onSaved: (text: string) => void; onClose: () => void };

/** The usual savings, and who runs the cooperative and who watches over them (0071 FR-001). */
export function RulesDialog(props: Props) {
  const rules = useQuery({
    queryKey: keys.rules(props.unit),
    queryFn: () => coopApi.rules(props.unit),
  });
  const staff = useQuery({
    queryKey: keys.staff(props.unit),
    queryFn: () => coopApi.staff(props.unit),
  });
  return rules.data && staff.data ? (
    <Form {...props} rules={rules.data} staff={staff.data.items} />
  ) : null;
}

const idsOf = (people: readonly CoopStaff[]) => people.map(({ id }) => id);

function Form({
  unit,
  rules,
  staff,
  onSaved,
  onClose,
}: Props & { rules: CoopRules; staff: CoopStaff[] }) {
  const [entry, setEntry] = useState(rules.entry);
  const [regular, setRegular] = useState(rules.regular);
  const [officers, setOfficers] = useState(rules.officers);
  const [supervisors, setSupervisors] = useState(rules.supervisors);
  const without = (some: readonly CoopStaff[]) =>
    staff.filter(({ id }) => !some.some((one) => one.id === id));
  return (
    <FormDialog
      title={m.cps_rules()}
      submit={m.cnt_rules_save()}
      send={async () =>
        coopApi.saveRules(unit, rules.version, {
          entry,
          regular,
          officerIds: idsOf(officers),
          supervisorIds: idsOf(supervisors),
        })
      }
      onSaved={() => onSaved(m.cnt_rules_saved())}
      onClose={onClose}
    >
      {(_, changed) => {
        const then =
          <T,>(set: (next: T) => void) =>
          (next: T) => {
            set(next);
            changed();
          };
        return (
          <>
            <div className="grid gap-5 sm:grid-cols-2 sm:gap-3">
              <Field label={m.cop_entry()} hint={m.cps_entry_hint()}>
                <RupiahInput value={entry} onValueChange={then(setEntry)} />
              </Field>
              <Field label={m.cop_regular()} hint={m.cps_regular_hint()}>
                <RupiahInput value={regular} onValueChange={then(setRegular)} />
              </Field>
            </div>
            {/* Nobody is both, so each list leaves out who is on the other. */}
            <NamesField
              label={m.cps_officers()}
              hint={m.cps_officers_hint()}
              people={without(supervisors)}
              picked={officers}
              onChange={then(setOfficers)}
            />
            <NamesField
              label={m.cps_supervisors()}
              hint={m.cps_supervisors_hint()}
              people={without(officers)}
              picked={supervisors}
              onChange={then(setSupervisors)}
            />
          </>
        );
      }}
    </FormDialog>
  );
}
