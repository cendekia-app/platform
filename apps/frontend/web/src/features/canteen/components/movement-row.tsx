import type { PocketMovement } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import type { ReactNode } from "react";

import { CorrectButton as Correct, CorrectionBadge } from "~/components/desk/correction";
import { RecordRow } from "~/components/display/record-row";
import { momentText } from "~/lib/day-text";
import { boughtText, pocketKinds } from "~/lib/pocket-money";

/** One movement of pocket money as a line. */
export function MovementRow({
  movement,
  amount,
  about,
  action,
}: {
  movement: PocketMovement;
  amount: ReactNode;
  /** Whom it is about, where the list is not of one pupil. */
  about?: string;
  action?: ReactNode;
}) {
  const { kind, recordedAt, staffName, fromStaff, stallName, lines, note, late, returned } =
    movement;
  const what = [
    about,
    fromStaff && m.cnt_from({ name: fromStaff }),
    stallName,
    boughtText(lines),
    note,
  ].filter(Boolean);
  const when = momentText(recordedAt);
  return (
    <RecordRow
      title={pocketKinds[kind]()}
      about={what.join(". ")}
      when={staffName ? m.cnt_when_who({ when, name: staffName }) : when}
      amount={amount}
      action={action}
      badges={
        (movement.correction || late || returned) && (
          <>
            {movement.correction && <CorrectionBadge state={movement.correction} />}
            {late && <Badge tone="warning">{m.pkt_late()}</Badge>}
            {returned && <Badge>{m.pkt_refund()}</Badge>}
          </>
        )
      }
    />
  );
}

/** Asks for the correction of a record, where that is still possible. */
export const CorrectButton = ({
  movement,
  onCorrect,
}: {
  movement: PocketMovement;
  onCorrect?: (movement: PocketMovement) => void;
}) => onCorrect && movement.correctable && <Correct onPress={() => onCorrect(movement)} />;
