import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Progress } from "@cendekia/ui/components/progress";
import { WalletIcon, QrCodeIcon, ShoppingBagIcon, ClockIcon } from "@heroicons/react/24/outline";

import { Money } from "~/components/dashboard/money";
import { Block } from "~/components/page/page";

import { useDesk } from "../hooks/use-desk";
import { totals } from "../model/teller-repository";
import { DeskCard, CardFooter } from "./desk-card";
import { CashLink, DeskLayout, Transactions } from "./desk-layout";
export function TellerHistoryPage() {
  const session = useDesk();
  if (!session) return <DeskLayout title={m.teller_mine()} />;
  const { rows, sent } = session.desk;
  const sum = totals(rows);
  return (
    <DeskLayout title={m.teller_mine()}>
      <Block className="grid gap-3 @sm:grid-cols-2 @5xl:grid-cols-4">
        <DeskCard icon={WalletIcon} title={m.teller_deposits()}>
          <Money value={sum.deposit} size="lg" />
          {sum.count} {m.teller_deposit()}
        </DeskCard>
        <DeskCard icon={QrCodeIcon} title={m.teller_qr()}>
          <strong className="text-xl tabular">
            {sum.qr} / {rows.length}
          </strong>
          <Progress aria-label={m.teller_qr()} value={sum.qr} max={rows.length || 1} />
          {m.teller_manual()} · {rows.length - sum.qr}
        </DeskCard>
        <DeskCard icon={ShoppingBagIcon} title={m.teller_charge()}>
          <Money value={sum.charge} size="lg" />
          {m.teller_noncash()}
        </DeskCard>
        <DeskCard icon={ClockIcon} title={m.teller_hand()}>
          <strong className="text-xl">{sent ? m.teller_sent() : "14.00"}</strong>
          {sent ? m.teller_pending() : m.teller_due()}
        </DeskCard>
      </Block>
      <Block>
        <DeskCard icon={ClockIcon} title={m.teller_today()}>
          <Transactions rows={rows} />
          <CardFooter>
            <span>
              {m.teller_deposits()} {formatRupiah(sum.deposit)}
            </span>
            <CashLink primary />
          </CardFooter>
        </DeskCard>
      </Block>
    </DeskLayout>
  );
}
