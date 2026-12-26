import type { PocketMovement } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { CorrectDialog as Correct } from "~/components/desk/correction";
import { momentText } from "~/lib/day-text";
import { pocketKinds } from "~/lib/pocket-money";

import { canteenApi } from "../hooks/canteen-api";

/** Asks somebody else to reverse a wrong record (0070 FR-008). */
export const CorrectDialog = ({
  unit,
  movement: { id, kind, amount, recordedAt },
  ...actions
}: {
  unit: string;
  movement: PocketMovement;
  onSaved: (text: string) => void;
  onClose: () => void;
}) => (
  <Correct
    about={m.cnt_correct_about({
      what: pocketKinds[kind](),
      amount: formatRupiah(amount),
      when: momentText(recordedAt),
    })}
    send={(reason) => canteenApi.askCorrection(unit, id, reason)}
    {...actions}
  />
);
