import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { clock } from "./policy-text";
import type { Policy, PolicyValue } from "./settings-repository";

const same = (a: PolicyValue, b: PolicyValue) => {
  const norm = (v: PolicyValue) =>
    JSON.stringify({
      ...v,
      choices: v.choices && [...v.choices].sort(),
      weekdays: v.weekdays && [...v.weekdays].sort((x, y) => x - y),
      denominations: v.denominations?.map((d) => `${d.form}${d.value}`).sort(),
    });
  return norm(a) === norm(b);
};

/** What is wrong with a new value, in words that say how to fix it; null when the server will take it. */
export function draftProblem(policy: Policy, draft: PolicyValue): string | null {
  const c = policy.constraints;
  switch (policy.type) {
    case "choices":
      if (!draft.choices?.length) return m.policy_need_choice();
      break;
    case "weekdays":
      if (!draft.weekdays?.length) return m.policy_need_day();
      break;
    case "denominations":
      if (!draft.denominations?.length) return m.policy_need_denomination();
      break;
    case "amount_limit": {
      const min = c.minAmount ?? 1;
      const max = c.maxAmount ?? 100_000_000;
      if (!draft.noLimit && !(draft.amount! >= min && draft.amount! <= max))
        return m.policy_need_amount({ min: formatRupiah(min), max: formatRupiah(max) });
      break;
    }
    case "integer": {
      const min = c.minInteger ?? 1;
      const max = c.maxInteger ?? 730;
      const n = draft.integer;
      if (n === undefined || !Number.isInteger(n) || n < min || n > max)
        return m.policy_need_number({ min, max });
      break;
    }
    case "time_of_day": {
      const t = draft.timeOfDay ?? "";
      const earliest = c.earliest ?? "00:00";
      const latest = c.latest ?? "23:55";
      if (!/^\d\d:\d[05]$/.test(t) || t < earliest || t > latest)
        return m.policy_need_time({ earliest: clock(earliest), latest: clock(latest) });
      break;
    }
  }
  return same(policy.value, draft) ? m.policy_unchanged() : null;
}
