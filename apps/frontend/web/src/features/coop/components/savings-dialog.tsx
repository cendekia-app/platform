import type { CoopMember, CoopSavingsForm } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { AmountFields } from "~/components/forms/amount-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { ViaField } from "~/components/forms/via-field";
import { type Amounts, entriesOf, totalOf, withPerson } from "~/lib/batch-amounts";
import { formText } from "~/lib/form-text";

import { coopApi, keys } from "../hooks/coop-api";

type Kind = CoopSavingsForm["kind"];

/** Records savings of one or more members, or what one takes out (0071 FR-004, FR-005). All of it is recorded or none. */
export function SavingsDialog({
  unit,
  way,
  members,
  onSaved,
  onClose,
}: {
  unit: string;
  way: "in" | "out";
  members: readonly CoopMember[];
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const mine = useQuery({ queryKey: keys.mine(unit), queryFn: () => coopApi.mine(unit) });
  const [kind, setKind] = useState<Kind>(way === "in" ? "regular" : "withdrawal");
  const [via, setVia] = useState<CoopSavingsForm["via"]>("cash");
  const [typed, setTyped] = useState<Amounts>();
  // Until somebody types an amount, the usual one of the kind stands there.
  const usuals: Partial<Record<Kind, number | undefined>> = {
    entry: mine.data?.usualEntry,
    regular: mine.data?.usualRegular,
  };
  const usual = usuals[kind] ?? 0;
  const amounts = typed ?? { each: usual, own: {} };
  const people = members.map(({ id, name, className, savings }) => ({
    key: id,
    name,
    about:
      way === "out"
        ? m.cps_voluntary_is({ amount: formatRupiah(savings.voluntary) })
        : members.length > 1
          ? className || m.cps_staff()
          : "",
  }));
  const total = totalOf(people, amounts);
  const [only] = members;
  const title = way === "in" ? m.cps_save_in() : m.cps_save_out();
  return (
    <FormDialog
      title={only && members.length === 1 ? m.cnt_record_for({ title, name: only.name }) : title}
      submit={total > 0 ? m.cnt_record_total({ amount: formatRupiah(total) }) : m.cnt_record()}
      send={async (key, form) => {
        const entries = entriesOf(people, amounts).map(({ key: memberId, amount }) => ({
          memberId,
          amount,
        }));
        try {
          await coopApi.save(unit, key, { kind, via, note: formText(form, "note"), entries });
        } catch (error) {
          throw withPerson(error, people);
        }
      }}
      onSaved={() =>
        onSaved(m.cps_saved({ amount: formatRupiah(total), count: formatNumber(members.length) }))
      }
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {way === "in" && (
            <Field label={m.cps_which_saving()}>
              <ChoiceGroup
                value={kind}
                onValueChange={(next) => {
                  setKind(next as Kind);
                  setTyped(undefined);
                  changed();
                }}
              >
                <ChoiceItem value="regular">{m.cop_regular()}</ChoiceItem>
                <ChoiceItem value="voluntary">{m.cop_voluntary()}</ChoiceItem>
                <ChoiceItem value="entry">{m.cop_entry()}</ChoiceItem>
              </ChoiceGroup>
            </Field>
          )}
          <ViaField
            label={way === "in" ? m.cnt_via_in() : m.cnt_via_out()}
            bank={m.cps_bank()}
            value={via}
            onChange={(next) => {
              setVia(next);
              changed();
            }}
          />
          <AmountFields
            people={people}
            amounts={amounts}
            onChange={(next) => {
              setTyped(next);
              changed();
            }}
          />
          <Field label={m.cnt_note()} optional error={errors.note} hint={m.cps_note_hint()}>
            <Input name="note" maxLength={200} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
