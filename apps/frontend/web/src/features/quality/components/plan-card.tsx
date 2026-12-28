import type { Grant, GrantItem } from "@cendekia/api-client/quality";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListChecksIcon, PencilSimpleIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";

import { byComponent, itemSum } from "../model/grant";

/** The needs of the school under what they are for, with how each total came about. */
export function PlanCard({
  grant,
  onAdd,
  onEdit,
  onRemove,
}: {
  grant: Grant;
  onAdd?: () => void;
  onEdit?: (item: GrantItem) => void;
  onRemove?: (item: GrantItem) => void;
}) {
  const add = onAdd && (
    <Button variant="primary" onClick={onAdd}>
      <PlusIcon aria-hidden />
      {m.bos_item_add()}
    </Button>
  );
  if (grant.items.length === 0)
    return (
      <Card>
        <EmptyState
          icon={<ListChecksIcon aria-hidden />}
          title={m.bos_items_none()}
          description={onAdd && m.bos_items_none_hint()}
          action={add}
        />
      </Card>
    );
  return (
    <Card>
      <CardHeader title={m.bos_items()} icon={<ListChecksIcon aria-hidden />} actions={add} />
      <div className="mt-3 flex flex-col">
        {byComponent(grant).map(({ component, items, total }) => (
          <section key={component.code} aria-label={component.name}>
            <h4 className="flex items-baseline justify-between gap-4 border-y bg-subtle px-5 py-2.5 text-sm font-semibold">
              {component.name}
              <span className="shrink-0 tabular">{formatRupiah(total)}</span>
            </h4>
            <ul className="divide-y">
              {items.map((item) => (
                <li key={item.id} className="flex items-start gap-2 px-5 py-3 text-sm">
                  <span className="flex min-w-0 flex-1 flex-col gap-x-6 @xl:flex-row @xl:items-baseline">
                    <span className="min-w-0 flex-1">
                      <span className="block font-medium">{item.name}</span>
                      <span className="block text-muted-foreground tabular">{itemSum(item)}</span>
                    </span>
                    <span className="shrink-0 font-medium tabular">{formatRupiah(item.total)}</span>
                  </span>
                  {onEdit && (
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={`${m.bos_item_edit()}: ${item.name}`}
                      onClick={() => onEdit(item)}
                    >
                      <PencilSimpleIcon aria-hidden />
                    </Button>
                  )}
                  {onRemove && !item.used && (
                    <Button
                      variant="ghost"
                      size="icon"
                      aria-label={m.bos_item_remove({ name: item.name })}
                      onClick={() => onRemove(item)}
                    >
                      <TrashIcon aria-hidden />
                    </Button>
                  )}
                </li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </Card>
  );
}
