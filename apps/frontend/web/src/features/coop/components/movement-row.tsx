import type { CoopMovement } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { CorrectButton, CorrectDialog, CorrectionBadge } from "~/components/desk/correction";
import { RecordRow } from "~/components/display/record-row";
import { momentText } from "~/lib/day-text";

import { coopApi } from "../hooks/coop-api";
import { goodsText, movementNames } from "../model/words";

/** One record of the cooperative as a line. */
export function MovementRow({
  movement,
  onCorrect,
}: {
  movement: CoopMovement;
  onCorrect?: (movement: CoopMovement) => void;
}) {
  const { kind, amount, lines, fromStaff, note, staffName, recordedAt, correction } = movement;
  const what = [fromStaff && m.cnt_from({ name: fromStaff }), goodsText(lines), note];
  return (
    <RecordRow
      title={movementNames[kind]()}
      about={what.filter(Boolean).join(". ")}
      when={m.cnt_when_who({ when: momentText(recordedAt), name: staffName })}
      amount={formatRupiah(amount)}
      badges={correction && <CorrectionBadge state={correction} />}
      action={
        onCorrect && movement.correctable && <CorrectButton onPress={() => onCorrect(movement)} />
      }
    />
  );
}

/** Asks a supervisor to reverse a wrong record (0071 FR-009). */
export const CorrectMovement = ({
  unit,
  movement: { id, kind, amount, recordedAt },
  ...actions
}: {
  unit: string;
  movement: CoopMovement;
  onSaved: (text: string) => void;
  onClose: () => void;
}) => (
  <CorrectDialog
    about={m.cnt_correct_about({
      what: movementNames[kind](),
      amount: formatRupiah(amount),
      when: momentText(recordedAt),
    })}
    send={(reason) => coopApi.askCorrection(unit, id, reason)}
    {...actions}
  />
);
