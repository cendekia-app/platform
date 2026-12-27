import type { Grant, GrantItem } from "@cendekia/api-client/quality";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Progress } from "@cendekia/ui/components/progress";
import { ListChecksIcon } from "@phosphor-icons/react";

import { byComponent } from "../model/grant";

/** Every planned need with what is left of it. Spending starts here, from what was bought (UX-003). */
export function SpendingCard({
  grant,
  onSpend,
}: {
  grant: Grant;
  onSpend?: (item: GrantItem) => void;
}) {
  if (grant.items.length === 0)
    return (
      <Card>
        <EmptyState icon={<ListChecksIcon aria-hidden />} title={m.bos_items_none()} />
      </Card>
    );
  return (
    <Card>
      {byComponent(grant).map(({ component, items, total, spent }) => (
        <section key={component.code} aria-label={component.name}>
          <h3 className="flex flex-wrap items-baseline justify-between gap-x-4 border-b bg-subtle px-5 py-2.5 text-sm font-semibold">
            {component.name}
            <span className="font-normal text-muted-foreground tabular">
              {m.bos_group_spent({ spent: formatRupiah(spent), planned: formatRupiah(total) })}
            </span>
          </h3>
          <ul className="divide-y border-b in-[section:last-child]:border-b-0">
            {items.map((item) => (
              <Line key={item.id} {...{ item, onSpend }} />
            ))}
          </ul>
        </section>
      ))}
    </Card>
  );
}

function Line({ item, onSpend }: { item: GrantItem; onSpend?: (item: GrantItem) => void }) {
  const left = item.total - item.spent;
  return (
    <li className="flex items-center gap-4 px-5 py-3 text-sm">
      <span className="min-w-0 flex-1">
        <span className="block font-medium">{item.name}</span>
        <span className="mt-0.5 mb-2 block text-muted-foreground tabular">
          {left > 0
            ? m.bos_item_left({ amount: formatRupiah(left), total: formatRupiah(item.total) })
            : m.bos_item_spent()}
        </span>
        <Progress
          size="sm"
          value={item.spent}
          max={item.total}
          tone={left > 0 ? "primary" : "success"}
          aria-label={item.name}
        />
      </span>
      {onSpend && left > 0 && (
        <Button aria-label={m.bos_spend_for({ name: item.name })} onClick={() => onSpend(item)}>
          {m.bos_spend()}
        </Button>
      )}
    </li>
  );
}
