import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { Block } from "@cendekia/ui/components/page";
import { ClockIcon, QrCodeIcon, ShoppingBagIcon, WalletIcon } from "@heroicons/react/24/outline";

import { KpiStrip } from "~/components/common/kpi-strip";
import { Money } from "~/components/dashboard/money";

import { useDesk } from "../hooks/use-desk";
import { totals } from "../model/teller-repository";
import { CashLink, DeskLayout, Transactions } from "./desk-layout";
import { LiveHistory } from "./live-receipts";

const clockIcon = <ClockIcon />;

export function TellerHistoryPage({ canHand }: { canHand?: boolean }) {
  const session = useDesk();
  if (!session) return <LiveHistory canHand={canHand} />;
  const { rows, sent } = session.desk;
  const sum = totals(rows);
  const qrPercent = rows.length > 0 ? (sum.qr / rows.length) * 100 : 0;

  return (
    <DeskLayout title={m.teller_mine()} sample>
      <Block>
        <KpiStrip
          items={[
            {
              icon: <WalletIcon />,
              label: m.teller_deposits(),
              value: <Money value={sum.deposit} size="lg" />,
              foot: (
                <span className="text-xs text-muted-foreground">
                  {sum.count} {m.teller_deposit()}
                </span>
              ),
            },
            {
              icon: <QrCodeIcon />,
              label: m.teller_qr(),
              value: (
                <span className="text-2xl font-semibold tabular">
                  {sum.qr} {m.teller_of()} {rows.length}
                </span>
              ),
              meter: qrPercent,
              meterLabel: [m.teller_manual(), `${rows.length - sum.qr}`],
            },
            {
              icon: <ShoppingBagIcon />,
              label: m.teller_charge(),
              value: <Money value={sum.charge} size="lg" />,
              foot: <span className="text-xs text-muted-foreground">{m.teller_noncash()}</span>,
            },
            {
              icon: <ClockIcon />,
              label: m.teller_hand(),
              value: (
                <span className="text-2xl font-semibold tabular">
                  {sent ? m.teller_sent() : session.desk.due}
                </span>
              ),
              foot: (
                <span className="text-xs text-muted-foreground">
                  {sent ? m.teller_pending() : m.teller_due({ time: session.desk.due })}
                </span>
              ),
            },
          ]}
        />
      </Block>
      <Block>
        <Card>
          <CardHeader icon={clockIcon} title={m.teller_today()} />
          <Transactions rows={rows} />
          <CardFooter actions>
            <span className="text-sm text-muted-foreground">
              {m.teller_deposits()}{" "}
              <span className="font-medium text-foreground tabular">
                {formatRupiah(sum.deposit)}
              </span>
            </span>
            {canHand && <CashLink primary />}
          </CardFooter>
        </Card>
      </Block>
    </DeskLayout>
  );
}
