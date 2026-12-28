import type { PocketMovement } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import type { ReactNode } from "react";

import { momentText } from "~/lib/day-text";
import { boughtText, pocketKinds } from "~/lib/pocket-money";

const standings = {
  asked: { name: m.cnt_correction_asked, tone: "warning" },
  approved: { name: m.cnt_correction_done, tone: "neutral" },
  refused: { name: m.cnt_correction_refused, tone: "neutral" },
} as const;

/** One record as a line: what, when, who wrote it, and how much. */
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
  const standing = movement.correction && standings[movement.correction];
  const what = [
    about,
    fromStaff && m.cnt_from({ name: fromStaff }),
    stallName,
    boughtText(lines),
    note,
  ].filter(Boolean);
  return (
    <li className="flex items-start justify-between gap-3 py-2.5 text-sm">
      <div className="flex min-w-0 flex-col gap-0.5">
        <span className="font-medium">{pocketKinds[kind]()}</span>
        {what.length > 0 && <span className="wrap-anywhere">{what.join(". ")}</span>}
        <span className="text-muted-foreground">
          {staffName
            ? m.cnt_when_who({ when: momentText(recordedAt), name: staffName })
            : momentText(recordedAt)}
        </span>
        {(standing || late || returned) && (
          <span className="mt-1 flex flex-wrap gap-1.5">
            {standing && <Badge tone={standing.tone}>{standing.name()}</Badge>}
            {late && <Badge tone="warning">{m.pkt_late()}</Badge>}
            {returned && <Badge>{m.pkt_refund()}</Badge>}
          </span>
        )}
      </div>
      <div className="flex shrink-0 flex-col items-end gap-1.5">
        <span className="font-medium tabular">{amount}</span>
        {action}
      </div>
    </li>
  );
}

/** Asks for the correction of a record, where that is still possible. */
export const CorrectButton = ({
  movement,
  onCorrect,
}: {
  movement: PocketMovement;
  onCorrect?: (movement: PocketMovement) => void;
}) =>
  onCorrect &&
  movement.correctable && (
    <Button size="sm" className="pointer-coarse:min-h-11" onClick={() => onCorrect(movement)}>
      {m.cnt_correct()}
    </Button>
  );
