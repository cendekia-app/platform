import type { UnitTransfer } from "@cendekia/api-client/accounting";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";

/** Money that came and transfers that were refused: what this unit has to look at before anything else. */
export function WaitingTransfers({
  items,
  onReceive,
  onRefuse,
  onUndo,
}: {
  items: readonly UnitTransfer[];
  onReceive?: (transfer: UnitTransfer) => void;
  onRefuse?: (transfer: UnitTransfer) => void;
  onUndo?: (transfer: UnitTransfer) => void;
}) {
  return (
    <Card>
      <CardHeader title={m.acc_move_waiting()} />
      <ul className="divide-y px-5 pb-2">
        {items.map((one) => (
          <li key={one.id} className="flex flex-wrap items-center gap-x-4 gap-y-3 py-4">
            <div className="min-w-48 flex-1">
              <p className="flex flex-wrap items-baseline gap-x-2 font-medium">
                <span className="text-md font-semibold tabular">{formatRupiah(one.amount)}</span>
                <span>
                  {one.out
                    ? m.acc_move_to_name({ name: one.other.name })
                    : m.acc_move_from_name({ name: one.other.name })}
                </span>
              </p>
              <p className="mt-0.5 text-sm text-muted-foreground">
                {one.memo}, {formatDate(new Date(one.day), { month: "short" })}
              </p>
              {one.out && (
                <p className="mt-1 text-sm text-destructive-ink">
                  {m.acc_move_refused_by({ name: one.other.name, reason: one.reason })}
                </p>
              )}
            </div>
            <div className="flex gap-2 max-sm:w-full max-sm:*:flex-1">
              {one.out
                ? onUndo && <Button onClick={() => onUndo(one)}>{m.acc_move_cancel()}</Button>
                : onReceive &&
                  onRefuse && (
                    <>
                      <Button onClick={() => onRefuse(one)}>{m.acc_move_refuse()}</Button>
                      <Button variant="primary" onClick={() => onReceive(one)}>
                        {m.acc_move_receive()}
                      </Button>
                    </>
                  )}
            </div>
          </li>
        ))}
      </ul>
    </Card>
  );
}
