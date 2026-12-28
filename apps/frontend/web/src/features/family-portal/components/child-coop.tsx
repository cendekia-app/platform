import type {
  ChildCoop as Coop,
  ChildCoopMovement,
  ChildCoopOrder,
} from "@cendekia/api-client/coop";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { HandshakeIcon } from "@phosphor-icons/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { Facts } from "~/components/display/fact-list";
import { AskDialog } from "~/components/forms/ask-dialog";
import { orderStates } from "~/lib/coop-orders";
import { momentText } from "~/lib/day-text";
import { sumRupiah } from "~/lib/rupiah";

import { cancelCoopOrder, childCoopQuery } from "../hooks/child-api";
import { CoopOrderDialog } from "./coop-order-dialog";
import { PartCard, PartNote } from "./part-card";
import { ReaderRow } from "./reader-row";

const recent = 5;

const names: Record<ChildCoopMovement["kind"], () => string> = {
  entry: m.cop_entry,
  regular: m.cop_regular,
  voluntary: m.cop_voluntary,
  withdrawal: m.cop_withdrawal,
  leaving: m.cop_leaving,
  sale: m.cop_sale,
  return: m.cop_return,
  profit: m.cop_profit,
};

type Lines = ChildCoopOrder["lines"];
const goodsText = (lines: Lines) =>
  lines
    .map(({ name, quantity }) => (quantity > 1 ? `${name} × ${formatNumber(quantity)}` : name))
    .join(", ");
const totalOf = (lines: Lines) =>
  formatRupiah(sumRupiah(lines.map(({ price, quantity }) => price * quantity)));

/** What the child saved with the cooperative and bought in its shop, and what a guardian ordered there (0071 FR-015). */
export function ChildCoop({ child }: { child: string }) {
  const client = useQueryClient();
  const query = useQuery(childCoopQuery(child));
  const [ordering, order] = useState(false);
  const [all, showAll] = useState(false);
  const settle = (text: string) => {
    void client.invalidateQueries({ queryKey: childCoopQuery(child).queryKey });
    toast.success(text);
  };
  return (
    <PartCard title={m.cop_title()} icon={<HandshakeIcon />} query={query} only>
      {({ member, movements, products, orders }) => (
        <div className="flex flex-col gap-4">
          {member && <Savings member={member} />}
          {!member && products.length === 0 && movements.length === 0 && (
            <PartNote>{m.cop_none()}</PartNote>
          )}
          {products.length > 0 && (
            <Button className="min-h-11 self-start" onClick={() => order(true)}>
              {m.cop_order()}
            </Button>
          )}
          {orders.length > 0 && (
            <section aria-label={m.cop_orders()}>
              <h3 className="font-medium">{m.cop_orders()}</h3>
              <ul className="divide-y divide-border">
                {orders.slice(0, recent).map((one) => (
                  <Order key={one.id} child={child} order={one} onGone={settle} />
                ))}
              </ul>
            </section>
          )}
          {movements.length > 0 && (
            <ul className="divide-y divide-border border-t">
              {(all ? movements : movements.slice(0, recent)).map((movement) => (
                <Movement key={`${movement.id} ${movement.recordedAt}`} movement={movement} />
              ))}
            </ul>
          )}
          {!all && movements.length > recent && (
            <Button className="min-h-11 self-start" onClick={() => showAll(true)}>
              {m.deposit_more()}
            </Button>
          )}
          {ordering && (
            <CoopOrderDialog
              child={child}
              products={products}
              onSaved={() => {
                settle(m.cop_order_sent());
                order(false);
              }}
              onClose={() => order(false)}
            />
          )}
        </div>
      )}
    </PartCard>
  );
}

const Savings = ({
  member: { number, joinedOn, savings },
}: {
  member: NonNullable<Coop["member"]>;
}) => (
  <div>
    <p className="text-sm text-muted-foreground">{m.cop_savings()}</p>
    <p className="text-3xl font-semibold tracking-tight wrap-anywhere tabular">
      {formatRupiah(savings.entry + savings.regular + savings.voluntary)}
    </p>
    <p className="text-sm text-muted-foreground">
      {m.cop_member_since({
        number: formatNumber(number),
        day: formatDate(new Date(joinedOn), { month: "short" }),
      })}
    </p>
    <Facts
      className="mt-3"
      items={[
        { label: m.cop_entry(), value: formatRupiah(savings.entry) },
        { label: m.cop_regular(), value: formatRupiah(savings.regular) },
        { label: m.cop_voluntary(), value: formatRupiah(savings.voluntary) },
      ]}
    />
  </div>
);

const LineFacts = ({ lines }: { lines: Lines }) => (
  <Facts
    items={[
      ...lines.map((line) => ({
        label: goodsText([line]),
        value: formatRupiah(line.price * line.quantity),
      })),
      { label: m.cop_order_total(), value: totalOf(lines), strong: true },
    ]}
  />
);

function Order({
  child,
  order: { id, state, reason, orderedAt, lines },
  onGone,
}: {
  child: string;
  order: ChildCoopOrder;
  onGone: (text: string) => void;
}) {
  const [asking, ask] = useState(false);
  const { name, tone } = orderStates[state];
  return (
    <ReaderRow
      title={goodsText(lines)}
      about={reason || momentText(orderedAt)}
      subtitle={momentText(orderedAt)}
      badge={<Badge tone={tone}>{name()}</Badge>}
      foot={
        state === "placed" && (
          <Button className="min-h-11" onClick={() => ask(true)}>
            {m.cop_order_cancel()}
          </Button>
        )
      }
    >
      <LineFacts lines={lines} />
      {(state === "placed" || state === "ready") && (
        <p className="mt-3 text-sm text-muted-foreground">{m.cop_order_about()}</p>
      )}
      {reason && <p className="mt-3 text-sm wrap-anywhere">{reason}</p>}
      {asking && (
        <AskDialog
          title={m.cop_order_cancel_ask()}
          about={m.cop_order_cancel_about()}
          action={m.cop_order_cancel()}
          send={() => cancelCoopOrder(child, id)}
          onDone={() => onGone(m.cop_order_gone())}
          onClose={() => ask(false)}
        />
      )}
    </ReaderRow>
  );
}

function Movement({ movement }: { movement: ChildCoopMovement }) {
  const { kind, amount, note, recordedAt, corrected, lines } = movement;
  const out = kind === "withdrawal" || kind === "leaving";
  const shown = (out ? "−" : "") + formatRupiah(amount);
  const title = kind === "profit" ? m.cop_profit_of({ year: note }) : names[kind]();
  return (
    <ReaderRow
      title={title}
      about={goodsText(lines) || momentText(recordedAt)}
      subtitle={momentText(recordedAt)}
      badge={
        <span className="flex shrink-0 flex-col items-end gap-1">
          <span className="font-medium tabular">{shown}</span>
          {corrected && <Badge>{m.cop_undone()}</Badge>}
        </span>
      }
    >
      {lines.length > 0 ? (
        <LineFacts lines={lines} />
      ) : (
        <Facts
          items={[
            { label: title, value: shown, strong: true },
            ...(note && kind !== "profit" ? [{ label: m.pkt_note(), value: note }] : []),
          ]}
        />
      )}
    </ReaderRow>
  );
}
