import type { CoopMemberAccount, CoopMovement } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useState } from "react";

import { Facts } from "~/components/display/fact-list";
import { momentText } from "~/lib/day-text";

import { MovementRow } from "./movement-row";

const shownAtOnce = 20;

/** One member's savings, what they got of the profit, and every record of the last year. */
export function AccountView({
  account: { savings, bought, movements, shares },
  onCorrect,
}: {
  account: CoopMemberAccount;
  onCorrect?: (movement: CoopMovement) => void;
}) {
  const [all, showAll] = useState(false);
  return (
    <div className="flex flex-col gap-6">
      <section aria-label={m.cop_savings()}>
        <Facts
          items={[
            {
              label: m.cop_savings(),
              value: formatRupiah(savings.entry + savings.regular + savings.voluntary),
              strong: true,
            },
            { label: m.cop_entry(), value: formatRupiah(savings.entry) },
            { label: m.cop_regular(), value: formatRupiah(savings.regular) },
            { label: m.cop_voluntary(), value: formatRupiah(savings.voluntary) },
            { label: m.cps_bought(), value: formatRupiah(bought) },
          ]}
        />
      </section>
      {shares.length > 0 && (
        <section aria-label={m.cop_profit()}>
          <h3 className="font-medium">{m.cop_profit()}</h3>
          <Facts
            items={shares.map(({ year, fromSavings, fromPurchases, at }) => ({
              label: m.cps_share_of({ year: String(year), when: momentText(at) }),
              value: formatRupiah(fromSavings + fromPurchases),
            }))}
          />
        </section>
      )}
      <section aria-label={m.cps_records()}>
        <h3 className="font-medium">{m.cps_records()}</h3>
        {movements.length === 0 ? (
          <p className="mt-1 text-sm text-muted-foreground">{m.cps_records_none()}</p>
        ) : (
          <ul className="mt-1 divide-y">
            {(all ? movements : movements.slice(0, shownAtOnce)).map((movement) => (
              <MovementRow key={movement.id} movement={movement} onCorrect={onCorrect} />
            ))}
          </ul>
        )}
        {!all && movements.length > shownAtOnce && (
          <Button className="mt-3 pointer-coarse:min-h-11" onClick={() => showAll(true)}>
            {m.cps_records_all({ count: formatNumber(movements.length) })}
          </Button>
        )}
      </section>
    </div>
  );
}
