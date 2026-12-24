import type { ChildMovement } from "@cendekia/api-client/finance";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { PiggyBankIcon } from "@phosphor-icons/react";
import { useInfiniteQuery } from "@tanstack/react-query";

import { childSavingsQuery } from "../hooks/child-api";
import { movementName } from "../model/wording";
import { MoreButton } from "./more-button";
import { PartCard, PartNote } from "./part-card";

export function ChildSavings({ child }: { child: string }) {
  const query = useInfiniteQuery(childSavingsQuery(child));
  return (
    <PartCard title={m.nav_savings()} icon={<PiggyBankIcon />} query={query}>
      {({ balance, status, items }) => (
        <>
          <p className="text-sm text-muted-foreground">{m.portal_savings_balance()}</p>
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <p className="text-3xl font-semibold tracking-tight wrap-anywhere tabular">
              {formatRupiah(balance)}
            </p>
            {status !== "active" && (
              <Badge>{status === "frozen" ? m.teller_frozen() : m.teller_closed()}</Badge>
            )}
          </div>
          {items.length === 0 ? (
            <PartNote>{m.child_savings_none()}</PartNote>
          ) : (
            <ul className="divide-y divide-border">
              {items.map((movement) => (
                <Movement key={movement.id} movement={movement} />
              ))}
            </ul>
          )}
          <MoreButton query={query} />
        </>
      )}
    </PartCard>
  );
}

function Movement({
  movement: { kind, postedOn, amount, balanceAfter },
}: {
  movement: ChildMovement;
}) {
  return (
    <li className="flex items-start justify-between gap-3 py-2.5">
      <div className="min-w-0">
        <p className="font-medium">{movementName[kind]()}</p>
        <p className="text-sm text-muted-foreground">
          {formatDate(new Date(postedOn), { month: "short" })}
        </p>
      </div>
      <div className="text-right tabular">
        <p className="font-medium">
          {amount > 0 && "+"}
          {formatRupiah(amount)}
        </p>
        <p className="text-sm text-muted-foreground">
          {m.child_balance_after({ amount: formatRupiah(balanceAfter) })}
        </p>
      </div>
    </li>
  );
}
