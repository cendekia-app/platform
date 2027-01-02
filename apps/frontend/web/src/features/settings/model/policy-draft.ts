import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { clock } from "./policy-text";
import type { Policy, PolicyChange, PolicyValue } from "./settings-repository";

export type PolicyDraft = Partial<PolicyValue>;

const sorted = (v: PolicyDraft) =>
  JSON.stringify({
    ...v,
    choices: v.choices?.toSorted(),
    dates: v.dates?.toSorted(),
    weekdays: v.weekdays?.toSorted((x, y) => x - y),
    denominations: v.denominations?.map((d) => `${d.form}${d.value}`).toSorted(),
  });
const same = (a: PolicyDraft, b: PolicyDraft) => sorted(a) === sorted(b);

type Check = (
  draft: PolicyDraft,
  limits: Policy["constraints"],
  key: Policy["key"],
) => string | null;

const amountLimit: Check = (draft, c) => {
  const min = c.minAmount ?? 1;
  const max = c.maxAmount ?? 100_000_000;
  if (draft.noLimit || (draft.amount! >= min && draft.amount! <= max)) return null;
  return m.policy_need_amount({ min: formatRupiah(min), max: formatRupiah(max) });
};

const integer: Check = ({ integer: n }, c) => {
  const min = c.minInteger ?? 1;
  const max = c.maxInteger ?? 730;
  if (n !== undefined && Number.isInteger(n) && n >= min && n <= max) return null;
  return m.policy_need_number({ min, max });
};

const timeOfDay: Check = (draft, c, key) => {
  const t = draft.timeOfDay ?? "";
  const earliest = c.earliest ?? "00:00";
  const latest = c.latest ?? "23:55";
  if (/^\d\d:\d[05]$/.test(t) && t >= earliest && t <= latest) return null;
  return m.policy_need_time({ earliest: clock(earliest, key), latest: clock(latest, key) });
};

const checks: Partial<Record<Policy["type"], Check>> = {
  choices: (draft) => (draft.choices?.length ? null : m.policy_need_choice()),
  weekdays: (draft) => (draft.weekdays?.length ? null : m.policy_need_day()),
  denominations: (draft) => (draft.denominations?.length ? null : m.policy_need_denomination()),
  amount_limit: amountLimit,
  integer,
  time_of_day: timeOfDay,
  dates: (draft, { maxItems = 50 }) =>
    (draft.dates?.length ?? 0) > maxItems ? m.policy_need_fewer_dates({ max: maxItems }) : null,
};

/** What is wrong with a new value, in words that say how to fix it; null when the server will take it. */
export function draftProblem(policy: Policy, draft: PolicyDraft): string | null {
  return (
    checks[policy.type]?.(draft, policy.constraints, policy.key) ??
    (same(policy.value, draft) ? m.policy_unchanged() : null)
  );
}

/** The proposals this person may decide on: nobody approves their own. */
export const toDecide = (changes: readonly PolicyChange[], me: string | undefined) =>
  changes.filter(({ status, proposedBy }) => status === "proposed" && proposedBy !== me);
