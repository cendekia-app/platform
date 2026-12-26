import type { PocketPot, PocketTransferForm } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { canteenApi } from "../hooks/canteen-api";

type Kind = PocketTransferForm["kind"];

/** Takes cash over from a colleague, or moves it from or to the bank (0070 FR-006). */
export function MoveCashDialog({
  unit,
  pots,
  canUseBank,
  onSaved,
  onClose,
}: {
  unit: string;
  pots: readonly PocketPot[];
  canUseBank: boolean;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>("handover");
  const [amount, setAmount] = useState(0);
  const others = pots.filter(({ mine }) => !mine);
  return (
    <FormDialog
      title={canUseBank ? m.cnt_move() : m.cnt_handover_take()}
      submit={m.cnt_move_save()}
      send={async (key, form) => {
        if (amount <= 0) throw new FormError(m.cnt_amount_first());
        await canteenApi.move(unit, key, {
          kind,
          amount,
          ...(kind === "handover" ? { fromStaffId: formText(form, "fromStaffId") } : {}),
        });
      }}
      onSaved={() => onSaved(m.cnt_moved({ amount: formatRupiah(amount) }))}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {canUseBank && (
            <Field label={m.cnt_move_how()}>
              <ChoiceGroup
                value={kind}
                onValueChange={(next) => {
                  setKind(next as Kind);
                  changed();
                }}
              >
                <ChoiceItem value="handover">{m.cnt_handover_take()}</ChoiceItem>
                <ChoiceItem value="to_bank">{m.cnt_to_bank()}</ChoiceItem>
                <ChoiceItem value="from_bank">{m.cnt_from_bank()}</ChoiceItem>
              </ChoiceGroup>
            </Field>
          )}
          {kind === "handover" && (
            <Field
              label={m.cnt_from_whom()}
              hint={others.length === 0 && m.cnt_from_nobody()}
              error={errors.fromStaffId}
            >
              <Select
                name="fromStaffId"
                required
                placeholder={m.cnt_staff_pick()}
                onValueChange={changed}
                options={others.map(({ staffId, staffName, amount: held }) => ({
                  value: staffId,
                  label: staffName,
                  hint: held === undefined ? undefined : formatRupiah(held),
                }))}
              />
            </Field>
          )}
          <Field label={m.cnt_amount()}>
            <RupiahInput
              value={amount}
              onValueChange={(next) => {
                setAmount(next);
                changed();
              }}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
