import type { CoopNeed, CoopOrder, CoopOrders } from "@cendekia/api-client/coop";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { type DataColumn, DataList } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { PackageIcon, ShoppingBagIcon } from "@phosphor-icons/react";
import type { UseQueryResult } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { orderStates } from "~/lib/coop-orders";
import { momentText } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { sumRupiah } from "~/lib/rupiah";

import { coopApi } from "../hooks/coop-api";
import { goodsText } from "../model/words";

type Props = { unit: string; onSaved: (text: string) => void };

/** What guardians ordered, and what is still missing for it (0071 FR-015, FR-016). */
export function OrdersCard({
  unit,
  query,
  onServe,
  onSaved,
}: Props & {
  query: UseQueryResult<CoopOrders>;
  /** Opens the till with the order in it. */
  onServe: (order: CoopOrder) => void;
}) {
  const needs = query.data?.needs.filter(({ ordered, onShelf }) => ordered > onShelf) ?? [];
  return (
    <div className="flex flex-col gap-3">
      {needs.length > 0 && <Missing needs={needs} />}
      <Card>
        <CardHeader icon={<ShoppingBagIcon />} title={m.cps_orders()} />
        <ListState
          query={query}
          explain={errorMessage}
          empty={
            query.data?.items.length === 0 && (
              <EmptyState title={m.cps_orders_none()} description={m.cps_orders_none_hint()} />
            )
          }
        >
          {({ items }) => (
            <ul className="divide-y px-5 pb-2">
              {items.map((order) => (
                <Order
                  key={order.id}
                  {...{ unit, order, onSaved }}
                  onServe={() => onServe(order)}
                />
              ))}
            </ul>
          )}
        </ListState>
      </Card>
    </div>
  );
}

const columns: DataColumn[] = [
  { label: m.cps_goods_one(), main: true },
  { label: m.cps_ordered(), width: "w-20", align: "right" },
  { label: m.cps_on_shelf(), width: "w-20", align: "right", hide: "@md" },
  { label: m.cps_missing(), width: "w-20", align: "right", strong: true },
];

/** What to buy or to have made before every order can be handed over. */
const Missing = ({ needs }: { needs: readonly CoopNeed[] }) => (
  <Card>
    <CardHeader icon={<PackageIcon />} title={m.cps_needs()} description={m.cps_needs_about()} />
    <DataList
      columns={columns}
      rows={needs.map(({ variantId, name, ordered, onShelf }) => ({
        key: variantId,
        cells: [
          name,
          formatNumber(ordered),
          formatNumber(onShelf),
          formatNumber(ordered - onShelf),
        ],
      }))}
    />
  </Card>
);

function Order({
  unit,
  order: { id, studentName, className, state, reason, orderedAt, lines },
  onServe,
  onSaved,
}: Props & { order: CoopOrder; onServe: () => void }) {
  const [cancelling, cancel] = useState(false);
  const ready = useCommand<void, unknown>({
    send: () => coopApi.changeOrder(unit, id, { state: "ready", reason: "" }),
    done: () => onSaved(m.cps_order_ready_told()),
  });
  const open = state === "placed" || state === "ready";
  const { name, tone } = orderStates[state];
  return (
    <li className="flex flex-col gap-3 py-4 text-sm sm:flex-row sm:items-start sm:justify-between">
      <div className="flex min-w-0 flex-col gap-1">
        <span className="font-medium wrap-anywhere">
          {[studentName, className].filter(Boolean).join(", ")}
        </span>
        <span className="wrap-anywhere">{goodsText(lines)}</span>
        <span className="text-muted-foreground tabular">
          {m.cps_order_sum({
            when: momentText(orderedAt),
            amount: formatRupiah(sumRupiah(lines.map((line) => line.price * line.quantity))),
          })}
        </span>
        <span className="mt-1 flex flex-wrap items-center gap-2">
          <Badge tone={tone}>{name()}</Badge>
          {reason && <span className="text-muted-foreground">{reason}</span>}
        </span>
        {ready.failure && (
          <span role="alert" className="text-destructive-ink">
            {ready.failure}
          </span>
        )}
      </div>
      {open && (
        <div className="flex shrink-0 flex-wrap gap-2 *:flex-1 sm:*:flex-none">
          <Button className="pointer-coarse:min-h-11" onClick={() => cancel(true)}>
            {m.cps_order_cancel()}
          </Button>
          {state === "placed" && (
            <Button
              className="pointer-coarse:min-h-11"
              loading={ready.busy}
              onClick={() => ready.run()}
            >
              {m.cps_order_ready()}
            </Button>
          )}
          <Button variant="primary" className="pointer-coarse:min-h-11" onClick={onServe}>
            {m.cps_order_serve()}
          </Button>
        </div>
      )}
      {cancelling && (
        <FormDialog
          title={m.cps_order_cancel_of({ name: studentName })}
          submit={m.cps_order_cancel()}
          send={(_, form) =>
            coopApi.changeOrder(unit, id, { state: "cancelled", reason: formText(form, "reason") })
          }
          onSaved={() => {
            onSaved(m.cps_order_cancelled());
            cancel(false);
          }}
          onClose={() => cancel(false)}
        >
          {(errors) => (
            <Field label={m.cps_why()} error={errors.reason} hint={m.cps_why_hint()}>
              <Input
                name="reason"
                required
                maxLength={200}
                pattern=".*\S.*"
                title={m.form_required()}
                placeholder={m.cps_why_example()}
              />
            </Field>
          )}
        </FormDialog>
      )}
    </li>
  );
}
