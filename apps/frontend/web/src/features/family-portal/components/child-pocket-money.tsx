import type { ChildPocketMoney as Money, ChildPocketMovement } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { WalletIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { DailyLimitFields, limitFrom, limitOf } from "~/components/forms/daily-limit-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { momentText } from "~/lib/day-text";
import { boughtText, changeText, limitText, pocketKinds } from "~/lib/pocket-money";

import { childPocketQuery, setPocketLimit } from "../hooks/child-api";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const recent = 5;

/** What the school keeps for the child, what was bought with it, and the limit for a day (0070 FR-018, UX-005). */
export function ChildPocketMoney({ child }: { child: string }) {
  const client = useQueryClient();
  const query = useQuery(childPocketQuery(child));
  const [limiting, limit] = useState(false);
  const [all, showAll] = useState(false);
  return (
    <PartCard title={m.pkt_title()} icon={<WalletIcon />} query={query} only>
      {(money) => (
        <>
          <p className="text-sm text-muted-foreground">{m.pkt_balance()}</p>
          <p className="text-3xl font-semibold tracking-tight wrap-anywhere tabular">
            {formatRupiah(money.balance)}
          </p>
          <Facts
            className="mt-3"
            items={[
              { label: m.pkt_spent_today(), value: formatRupiah(money.spentToday) },
              { label: m.pkt_limit_school(), value: limitText(money.schoolLimit) },
              { label: m.pkt_limit_own(), value: limitText(money.ownLimit) },
            ]}
          />
          <Button className="mt-3 min-h-11" onClick={() => limit(true)}>
            {m.pkt_limit_set()}
          </Button>
          {money.movements.length === 0 ? (
            <div className="mt-4">
              <PartNote>{m.pkt_none()}</PartNote>
            </div>
          ) : (
            <ul className="mt-4 divide-y divide-border border-t">
              {(all ? money.movements : money.movements.slice(0, recent)).map((movement) => (
                <Movement key={movement.id} movement={movement} />
              ))}
            </ul>
          )}
          {!all && money.movements.length > recent && (
            <Button className="mt-3 min-h-11" onClick={() => showAll(true)}>
              {m.deposit_more()}
            </Button>
          )}
          {limiting && (
            <Limit
              child={child}
              money={money}
              onSaved={() => {
                void client.invalidateQueries({ queryKey: childPocketQuery(child).queryKey });
                toast.success(m.pkt_limit_saved());
                limit(false);
              }}
              onClose={() => limit(false)}
            />
          )}
        </>
      )}
    </PartCard>
  );
}

function Limit({
  child,
  money: { ownLimit },
  onSaved,
  onClose,
}: {
  child: string;
  money: Money;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [limit, setLimit] = useState(limitFrom(ownLimit));
  return (
    <FormDialog
      title={m.pkt_limit_set()}
      submit={m.pkt_limit_save()}
      send={async () => setPocketLimit(child, limitOf(limit))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <DailyLimitFields
          value={limit}
          none={m.pkt_limit_follow()}
          hint={m.pkt_limit_lower()}
          onChange={(next) => {
            setLimit(next);
            changed();
          }}
        />
      )}
    </FormDialog>
  );
}

function Movement({ movement }: { movement: ChildPocketMovement }) {
  const { kind, stallName, lines, note, late, corrected, recordedAt } = movement;
  const about = boughtText(lines) || note || momentText(recordedAt);
  return (
    <ReaderRow
      title={pocketKinds[kind]()}
      about={about}
      subtitle={momentText(recordedAt)}
      badge={
        <span className="flex shrink-0 flex-col items-end gap-1">
          <span className="font-medium tabular">{changeText(movement)}</span>
          {corrected && <Badge>{m.pkt_corrected()}</Badge>}
          {late && <Badge tone="warning">{m.pkt_late()}</Badge>}
        </span>
      }
    >
      <Facts
        items={[
          ...lines.map((line, index) => ({
            label: boughtText([line]) + (line.learning ? ` (${m.pkt_learning()})` : ""),
            value: formatRupiah(line.price * line.quantity),
            key: index,
          })),
          { label: m.pkt_amount(), value: changeText(movement), strong: true },
          ...(stallName ? [{ label: m.pkt_stall(), value: stallName }] : []),
          ...(note ? [{ label: m.pkt_note(), value: note }] : []),
        ]}
      />
      {late && <p className="mt-3 text-sm text-muted-foreground">{m.pkt_late_about()}</p>}
    </ReaderRow>
  );
}
