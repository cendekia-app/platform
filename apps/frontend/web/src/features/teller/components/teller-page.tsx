import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Block } from "@cendekia/ui/components/page";
import { ArrowsRightLeftIcon } from "@heroicons/react/20/solid";
import { Link } from "@tanstack/react-router";

import { DeskLayout } from "./desk-layout";
import { LiveDepositCard } from "./live-deposit-card";
import { RecentReceipts } from "./live-receipts";
const handoverAction = (
  <Button asChild>
    <Link to="/teller-desk/handover" search={true}>
      <ArrowsRightLeftIcon />
      {m.teller_count()}
    </Link>
  </Button>
);

export function TellerPage({
  canWrite,
  canMine,
  canHand,
}: {
  canWrite: boolean;
  canMine?: boolean;
  canHand?: boolean;
}) {
  return (
    <DeskLayout title={m.teller_deposit()} actions={canHand && handoverAction}>
      {canWrite ? (
        <Block className="grid items-start gap-3 @4xl:grid-cols-12">
          <div className="@container min-w-0 @4xl:col-span-7">
            <LiveDepositCard />
          </div>
          <div className="min-w-0 @4xl:col-span-5">
            <RecentReceipts canMine={!!canMine} />
          </div>
        </Block>
      ) : null}
    </DeskLayout>
  );
}
