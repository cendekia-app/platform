import type { PayoutBatch } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { ActionDock } from "@cendekia/ui/components/action-dock";
import { Button } from "@cendekia/ui/components/button";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { PlusIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { PageMessage } from "~/components/states/page-message";

import { payoutApi } from "../hooks/payout-api";
import type { Access } from "../model/payout";
import { BatchSheet } from "./batch-sheet";
import { DeskCard } from "./desk-card";
import { PlanSheet } from "./plan-sheet";
import { ScheduleCard } from "./schedule-card";

/** Savings payout (spec 0029): plan a day, have it approved, and hand each balance to a guardian. */
export function PayoutsPage({ unit, can }: { unit: string | null; can: Access }) {
  if (unit) return <Payouts unit={unit} can={can} />;
  return (
    <Page>
      <PageHeader title={m.nav_payouts()} />
      <Block>
        <PageMessage>{m.payout_pick_unit()}</PageMessage>
      </Block>
    </Page>
  );
}

function Payouts({ unit, can }: { unit: string; can: Access }) {
  const client = useQueryClient();
  const batches = useQuery({
    queryKey: ["cash", unit, "payouts", "batches"],
    queryFn: () => payoutApi.batches(unit),
  });
  const [planning, plan] = useState(false);
  const [openId, open] = useState<string>();
  const opened = batches.data?.find((batch) => batch.id === openId);
  const saved = (next: PayoutBatch, message: string) => {
    toast.success(message);
    client.setQueryData<PayoutBatch[]>(["cash", unit, "payouts", "batches"], (all = []) =>
      all.some((batch) => batch.id === next.id)
        ? all.map((batch) => (batch.id === next.id ? next : batch))
        : [next, ...all],
    );
    void client.invalidateQueries({ queryKey: ["cash", unit] });
  };
  const action = can.plan && batches.data && (
    <Button variant="primary" onClick={() => plan(true)}>
      <PlusIcon aria-hidden />
      {m.payout_plan()}
    </Button>
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_payouts()}
        actions={action && <span className="max-sm:hidden">{action}</span>}
      />
      <Block className="grid items-start gap-3 @4xl:grid-cols-3">
        {/* On a phone the desk comes first for whoever pays, the days first for whoever plans or decides. */}
        <ScheduleCard
          className={can.pay ? "order-last" : "@4xl:order-last"}
          query={batches}
          onOpen={open}
        />
        <DeskCard
          className="@4xl:col-span-2"
          unit={unit}
          batches={batches.data ?? []}
          mayPay={can.pay}
        />
      </Block>
      {action && <ActionDock>{action}</ActionDock>}
      {planning && (
        <PlanSheet
          unit={unit}
          batches={batches.data ?? []}
          onSaved={(next) => {
            plan(false);
            saved(next, m.payout_planned());
          }}
          onClose={() => plan(false)}
        />
      )}
      {opened && (
        <BatchSheet
          key={opened.id}
          unit={unit}
          batch={opened}
          can={can}
          onSaved={saved}
          onClose={() => {
            open(undefined);
            // A refused change means the day moved on; show it as it is now.
            void batches.refetch();
          }}
        />
      )}
    </Page>
  );
}
