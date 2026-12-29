import { ApiError } from "@cendekia/api-client";
import { http, HttpResponse } from "msw";

import type {
  CustomField,
  NumberSeries,
  Policy,
  PolicyChange,
  SettingsRepository,
} from "~/features/settings";
import { sampleNumber } from "~/features/settings/model/number-format";

// Synthetic school rules: the registry's launch defaults, one change in force and one waiting for the principal.

const series = (
  code: string,
  title: string,
  format: string,
  nextNumber: string,
  resetPeriod: NumberSeries["resetPeriod"],
): NumberSeries => ({
  id: code,
  code,
  title,
  format,
  nextNumber,
  resetPeriod,
  startAt: 1,
  version: 1,
});

const numbered: readonly NumberSeries[] = [
  series("administration.incoming_letter", "Surat masuk", "{SEQ:4}/{YYYY}", "0112/2026", "yearly"),
  series("administration.letter", "Surat keluar", "{SEQ:3}/{ROM}/{YYYY}", "046/XI/2026", "yearly"),
  series(
    "finance.closing_report",
    "Berita acara tutup kas",
    "BA/{YYYY}{MM}/{SEQ:3}",
    "BA/202611/006",
    "monthly",
  ),
  series("finance.receipt", "Kuitansi", "KW/{YYYY}/{SEQ:6}", "KW/2026/004813", "yearly"),
  series("people.nis", "NIS", "{YYYY}-{SEQ:4}", "2026-0129", "yearly"),
];

const added = (
  key: string,
  label: string,
  position: number,
  rest: Partial<CustomField>,
): CustomField => ({
  id: key,
  entity: "student",
  key,
  label,
  type: "text",
  required: false,
  position,
  active: true,
  version: 1,
  ...rest,
});

/** What the demo school asks about its pupils beyond the standard form. */
export const demoFields: readonly CustomField[] = [
  added("ukuran_seragam", "Ukuran seragam", 0, {
    type: "choice",
    required: true,
    options: ["S", "M", "L"].map((label) => ({ value: label.toLowerCase(), label })),
  }),
  added("nomor_loker", "Nomor loker", 1, { maxLength: 10 }),
];

const paper = (value: number) => ({ value, form: "note" as const });
const coin = (value: number) => ({ value, form: "coin" as const });

const money = (
  key: string,
  type: Policy["type"],
  value: Policy["value"],
  constraints: Policy["constraints"] = {},
): Policy => ({
  key,
  module: "finance",
  type,
  money: true,
  constraints,
  value,
  isDefault: true,
});
const free = (...args: Parameters<typeof money>): Policy => ({ ...money(...args), money: false });
const amounts = { minAmount: 1, maxAmount: 100_000_000 };

const attendance = (...args: Parameters<typeof money>): Policy => ({
  ...money(...args),
  module: "attendance",
});

/** SchoolToday reads the same attendance calendar that the policy editor changes. */
export function calendarPolicyHandlers(settings?: SettingsRepository) {
  return [
    http.get("*/api/v1/setting/policies", async ({ request }) => {
      const unit = request.headers.get("X-Unit-ID");
      if (!unit || new URL(request.url).searchParams.get("module") !== "attendance")
        return undefined;
      const policies = settings ? await settings.policies(unit) : seed();
      return HttpResponse.json({ items: policies.filter((p) => p.module === "attendance") });
    }),
    http.get("*/api/v1/setting/policy-changes", async ({ request }) => {
      const unit = request.headers.get("X-Unit-ID");
      const query = new URL(request.url).searchParams;
      const key = query.get("key");
      if (!unit || !key?.startsWith("attendance.") || query.get("status") !== "approved")
        return undefined;
      const changes = settings ? await settings.changes(unit) : [];
      return HttpResponse.json({
        items: changes.filter((c) => c.key === key && c.status === "approved"),
      });
    }),
  ];
}

function seed(): Policy[] {
  return [
    attendance("attendance.calendar_confirmed", "boolean", { boolean: true }),
    attendance(
      "attendance.correction_school_days",
      "integer",
      { integer: 3 },
      { minInteger: 1, maxInteger: 10 },
    ),
    attendance(
      "attendance.holidays",
      "dates",
      { dates: ["2027-01-01", "2027-03-15", "2027-03-16", "2027-03-17"] },
      { maxItems: 50 },
    ),
    attendance(
      "attendance.school_week",
      "weekdays",
      { weekdays: [1, 2, 3, 4, 5, 6] },
      { minItems: 1, maxItems: 7 },
    ),
    money(
      "finance.cash_denominations",
      "denominations",
      {
        denominations: [
          ...[100000, 50000, 20000, 10000, 5000, 2000, 1000].map(paper),
          ...[1000, 500, 200, 100].map(coin),
        ],
      },
      { minItems: 1, ...amounts },
    ),
    money(
      "finance.collection_channels",
      "choices",
      { choices: ["collective"] },
      { options: ["collective", "teller"], minItems: 1, maxItems: 2 },
    ),
    free(
      "finance.day_close_time",
      "time_of_day",
      { timeOfDay: "15:00" },
      {
        earliest: "06:00",
        latest: "23:00",
      },
    ),
    money(
      "finance.deduction_expiry_days",
      "integer",
      { integer: 14 },
      {
        minInteger: 1,
        maxInteger: 60,
      },
    ),
    money(
      "finance.deduction_max_amount",
      "amount_limit",
      { noLimit: true },
      {
        ...amounts,
        noLimitAllowed: true,
      },
    ),
    money("finance.deposit_line_max_amount", "amount_limit", { amount: 100_000_000 }, amounts),
    free(
      "finance.dormant_after_days",
      "integer",
      { integer: 180 },
      {
        minInteger: 30,
        maxInteger: 730,
      },
    ),
    free(
      "finance.handover_due_time",
      "time_of_day",
      { timeOfDay: "13:00" },
      {
        earliest: "06:00",
        latest: "20:00",
      },
    ),
    free(
      "finance.receipt_channels",
      "choices",
      { choices: ["print"] },
      {
        options: ["print", "email"],
        minItems: 1,
        maxItems: 2,
      },
    ),
    money(
      "finance.school_week",
      "weekdays",
      { weekdays: [1, 2, 3, 4, 5, 6] },
      {
        minItems: 1,
        maxItems: 7,
      },
    ),
    money(
      "finance.withdrawal_max_amount",
      "amount_limit",
      { amount: 500_000 },
      {
        ...amounts,
        noLimitAllowed: true,
      },
    ),
    money("finance.withdrawals_enabled", "boolean", { boolean: true }),
    { ...free("people.nis_auto_number", "boolean", { boolean: false }), module: "people" },
  ];
}

const refusal = (status: number, code: string, title: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${code}`);

type Decided = "approved" | "rejected" | "withdrawn";
type Draft = Pick<PolicyChange, "key" | "value" | "effectiveFrom" | "reason">;

/** One unit's rules: the launch defaults and every change made to them. */
function unitRules(now: () => Date, newId: () => string) {
  const defaults = seed();
  const changes: PolicyChange[] = [];
  const sent = new Map<string, PolicyChange>();
  const today = () => new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta" }).format(now());

  /** What a key holds today, worked out on every read so a scheduled value arrives on its day. */
  function read(base: Policy): Policy {
    const own = changes.filter((c) => c.key === base.key);
    // Newest first in `changes`, and the sort is stable: a later decision wins the same date.
    const approved = own
      .filter((c) => c.status === "approved")
      .toSorted((a, b) => b.effectiveFrom.localeCompare(a.effectiveFrom));
    const current = approved.find((c) => c.effectiveFrom <= today());
    return {
      ...base,
      ...(current && {
        value: current.value,
        isDefault: false,
        effectiveFrom: current.effectiveFrom,
      }),
      upcoming: approved.findLast((c) => c.effectiveFrom > today()),
      pendingChangeId: own.find((c) => c.status === "proposed")?.id,
    };
  }
  const find = (key: string) => read(defaults.find((p) => p.key === key)!);

  function add(draft: Draft, by: string) {
    const policy = find(draft.key);
    if (policy.pendingChangeId)
      throw refusal(409, "change-pending", "Masih ada perubahan yang menunggu persetujuan");
    const change: PolicyChange = {
      ...draft,
      id: newId(),
      previousValue: policy.value,
      status: policy.money ? "proposed" : "approved",
      proposedBy: by,
      createdAt: now().toISOString(),
      version: 1,
    };
    changes.unshift(change);
    return change;
  }

  function decide(id: string, status: Decided, by: string, note?: string) {
    const change = changes.find((c) => c.id === id);
    if (status === "withdrawn" && change && change.proposedBy !== by)
      throw refusal(403, "forbidden", "Anda tidak punya akses");
    if (change?.status !== "proposed")
      throw refusal(409, "already-decided", "Perubahan ini sudah diputuskan");
    if (status === "approved" && change.proposedBy === by)
      throw refusal(403, "same-person", "Perubahan harus disetujui orang lain");
    Object.assign(change, { status, decisionNote: note, version: change.version + 1 });
    return structuredClone(change);
  }

  add(
    {
      key: "finance.withdrawal_max_amount",
      value: { amount: 750_000 },
      effectiveFrom: today(),
      reason: "Biaya kegiatan akhir semester naik",
    },
    "demo-bendahara",
  );

  return {
    // Copies, so a later change never rewrites what a screen already holds.
    policies: () => structuredClone(defaults.map(read)),
    changes: () => structuredClone(changes),
    propose(body: Draft, key: string, by: string) {
      const change = sent.get(key) ?? add(body, by);
      sent.set(key, change);
      return structuredClone(change);
    },
    decide,
  };
}

/** The demo's policy rules in memory, kept per unit: one proposal per key, money waits for another person. */
export function demoSettings(
  now: () => Date = () => new Date(),
  newId: () => string = () => crypto.randomUUID(),
  actor: () => string = () => "demo-operator",
): SettingsRepository {
  const units = new Map<string, ReturnType<typeof unitRules>>();
  let held = numbered;
  let fields = demoFields;
  const put = (next: CustomField) => {
    fields = [...fields.filter(({ id }) => id !== next.id), next].toSorted(
      (a, b) => a.position - b.position,
    );
    return next;
  };
  function rules(unit: string) {
    const kept = units.get(unit) ?? unitRules(now, newId);
    units.set(unit, kept);
    return kept;
  }
  return {
    actor,
    policies: async (unit) => rules(unit).policies(),
    changes: async (unit) => rules(unit).changes(),
    people: async () => ({ "demo-bendahara": "Siti Rahmawati" }),
    propose: async (unit, body, key) => rules(unit).propose(body, key, actor()),
    approve: async (unit, id) => rules(unit).decide(id, "approved", actor()),
    reject: async (unit, id, note) => rules(unit).decide(id, "rejected", actor(), note),
    withdraw: async (unit, id) => rules(unit).decide(id, "withdrawn", actor()),
    numbering: async () => [...held],
    renumber: async (_unit, one, change) => {
      const next = { ...one, ...change, version: one.version + 1 };
      const day = now().toISOString().slice(0, 10);
      next.nextNumber = sampleNumber(next.format, next.startAt, day) ?? one.nextNumber;
      held = held.map((item) => (item.id === one.id ? next : item));
      return next;
    },
    fields: async (_unit, entity) => fields.filter((field) => field.entity === entity),
    addField: async (_unit, body) =>
      put({ position: 0, required: false, ...body, id: newId(), active: true, version: 1 }),
    editField: async (_unit, field, change) =>
      put({ ...field, ...change, version: field.version + 1 }),
    archiveField: async (_unit, field) =>
      put({ ...field, active: false, version: field.version + 1 }),
  };
}
