import type { SeatMove } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";

import { day } from "../model/intake";

/** Seats that came from another track of the wave or went there, so the seat count explains itself. */
export function SeatMovesCard({ moves }: { moves: readonly SeatMove[] }) {
  return (
    <Card>
      <CardHeader icon={false} title={m.adm_seats_moved()} />
      <ul className="divide-y px-5 pb-1.5 text-sm">
        {moves.map(({ seats, track, reason, by }) => (
          <li key={by.at} className="flex flex-col gap-0.5 py-3">
            <span className="font-medium tabular">
              {seats > 0
                ? m.adm_seats_came({ count: formatNumber(seats), track })
                : m.adm_seats_left({ count: formatNumber(-seats), track })}
            </span>
            <span className="wrap-anywhere">{reason}</span>
            <span className="text-muted-foreground">
              {[by.name, day(by.at)].filter(Boolean).join(", ")}
            </span>
          </li>
        ))}
      </ul>
    </Card>
  );
}
