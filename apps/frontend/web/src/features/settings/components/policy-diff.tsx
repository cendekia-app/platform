import { m } from "@cendekia/i18n/messages";

import { valueItems, valueText } from "../model/policy-text";
import type { Policy, PolicyValue } from "../model/settings-repository";

/** Old and new side by side, so nobody approves a value they have not compared (spec 0010 UX-003). */
export function PolicyDiff({
  policy,
  before,
  after,
}: {
  policy: Policy["key"];
  before?: PolicyValue;
  after: PolicyValue;
}) {
  const old = before ? valueItems(before) : [];
  const next = valueItems(after);
  const added = next.filter((x) => before && !old.includes(x));
  const removed = old.filter((x) => !next.includes(x));
  return (
    <div className="flex flex-col gap-2">
      <dl className="grid grid-cols-2 overflow-hidden rounded-xl bg-subtle">
        <div className="min-w-0 px-4 py-3">
          <dt className="text-xs text-muted-foreground">{m.policy_old()}</dt>
          <dd className="mt-1 text-base font-semibold break-words tabular">
            {before ? valueText(before, policy) : "-"}
          </dd>
        </div>
        <div className="min-w-0 border-l border-border px-4 py-3">
          <dt className="text-xs text-muted-foreground">{m.policy_new()}</dt>
          <dd className="mt-1 text-base font-semibold break-words tabular">
            {valueText(after, policy)}
          </dd>
        </div>
      </dl>
      {added.length > 0 && <p className="text-sm">{m.policy_added({ items: added.join(", ") })}</p>}
      {removed.length > 0 && (
        <p className="text-sm">{m.policy_removed({ items: removed.join(", ") })}</p>
      )}
    </div>
  );
}
