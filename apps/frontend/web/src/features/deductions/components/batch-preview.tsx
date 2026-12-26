import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { WarningIcon } from "@phosphor-icons/react";

import type { DeductionPreview, SkipReason } from "../model/deduction-repository";

const reasons: Record<SkipReason, () => string> = {
  no_account: m.deduction_skip_no_account,
  account_frozen: m.deduction_skip_frozen,
  account_closed: m.deduction_skip_closed,
};

/** What will happen before it is sent: how many, how much, who is left out, and whose balance is short today. */
export function BatchPreview({ preview }: { preview: DeductionPreview }) {
  const { charged, short, skipped, total } = preview;
  return (
    <section aria-label={m.deduction_preview()} className="rounded-lg bg-subtle p-4 text-sm">
      <dl className="grid grid-cols-2 gap-2">
        <div>
          <dt className="text-xs text-muted-foreground">{m.deduction_form_charged_count()}</dt>
          <dd className="text-lg font-semibold tabular">{charged.length}</dd>
        </div>
        <div>
          <dt className="text-xs text-muted-foreground">{m.deduction_form_total()}</dt>
          <dd className="text-lg font-semibold tabular">{formatRupiah(total)}</dd>
        </div>
      </dl>
      {short.length > 0 && (
        <div className="mt-3 flex gap-2 border-t pt-3">
          <WarningIcon className="mt-0.5 size-4 shrink-0 text-warning-ink" aria-hidden />
          <div className="min-w-0">
            <p className="font-medium">{m.deduction_short_heading({ count: short.length })}</p>
            <p className="text-muted-foreground">{m.deduction_short_body()}</p>
            <p className="mt-1">{short.map((item) => item.name).join(", ")}</p>
          </div>
        </div>
      )}
      {skipped.length > 0 && (
        <div className="mt-3 border-t pt-3">
          <SkippedList
            items={skipped.map((item) => ({
              name: item.name,
              reason: item.status === "frozen" ? "account_frozen" : "account_closed",
            }))}
          />
        </div>
      )}
    </section>
  );
}

export function SkippedList({ items }: { items: { name: string | null; reason: SkipReason }[] }) {
  if (!items.length) return null;
  return (
    <div className="text-sm">
      <p className="font-medium">{m.deduction_form_skipped_heading({ count: items.length })}</p>
      <ul className="mt-1.5 flex flex-col gap-1">
        {items.map((item, index) => (
          <li key={`${item.name ?? ""}-${String(index)}`} className="flex justify-between gap-4">
            <span>{item.name ?? m.deduction_unnamed()}</span>
            <span className="text-muted-foreground">{reasons[item.reason]()}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
