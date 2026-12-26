import type { PocketMoney, PocketMovement } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { ArrowsLeftRightIcon, HandCoinsIcon } from "@phosphor-icons/react";

import { Facts } from "~/components/display/fact-list";

import { CorrectButton, MovementRow } from "./movement-row";

/** Who holds how much of the pocket money, and how it moved between them and the bank (0070 FR-006, FR-015). */
export function KeeperCash({
  money: { pots, bank, transfers },
  onMove,
  onCorrect,
}: {
  money: PocketMoney;
  onMove?: () => void;
  onCorrect?: (movement: PocketMovement) => void;
}) {
  const known = pots.flatMap(({ staffId, staffName, mine, amount }) =>
    amount === undefined
      ? []
      : [
          {
            key: staffId,
            label: mine ? m.cnt_mine({ name: staffName }) : staffName,
            value: formatRupiah(amount),
          },
        ],
  );
  const held = [
    ...known,
    ...(bank === undefined ? [] : [{ label: m.cnt_bank(), value: formatRupiah(bank) }]),
  ];
  return (
    <div className="grid items-start gap-3 @4xl:grid-cols-2">
      <Card>
        <CardHeader
          icon={<HandCoinsIcon />}
          title={m.cnt_held()}
          actions={
            onMove && (
              <Button className="pointer-coarse:min-h-11" onClick={onMove}>
                {m.cnt_move()}
              </Button>
            )
          }
        />
        <CardBody>
          {held.length > 0 ? (
            <Facts items={held} />
          ) : (
            <p className="text-sm text-muted-foreground">{m.cnt_held_none()}</p>
          )}
        </CardBody>
      </Card>
      <Card>
        <CardHeader icon={<ArrowsLeftRightIcon />} title={m.cnt_moves()} />
        <CardBody>
          {transfers.length === 0 ? (
            <p className="text-sm text-muted-foreground">{m.cnt_moves_none()}</p>
          ) : (
            <ul className="divide-y">
              {transfers.map((movement) => (
                <MovementRow
                  key={movement.id}
                  movement={movement}
                  amount={formatRupiah(movement.amount)}
                  action={<CorrectButton {...{ movement, onCorrect }} />}
                />
              ))}
            </ul>
          )}
        </CardBody>
      </Card>
    </div>
  );
}
