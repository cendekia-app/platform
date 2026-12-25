import { ApiError } from "@cendekia/api-client";

import type { NumberSeries, Policy, PolicyChange, SettingsRepository } from "~/features/settings";

// Synthetic school rules: the registry's launch defaults, one change in force and one waiting for the principal.

const series: NumberSeries[] = [
  {
    key: "receipt",
    label: "Kuitansi setoran",
    format: "KW/{tahun}/{urut:6}",
    example: "KW/2026/004812",
    next: "004813",
    resets: "Tiap tahun",
  },
  {
    key: "withdrawal",
    label: "Penarikan",
    format: "PNR-{urut:4}",
    example: "PNR-0416",
    next: "0416",
    resets: "Tidak pernah",
  },
  {
    key: "deduction",
    label: "Potongan",
    format: "PT-{urut:4}",
    example: "PT-0233",
    next: "0233",
    resets: "Tidak pernah",
  },
  {
    key: "payment",
    label: "Pembayaran keperluan",
    format: "BK-{urut:4}",
    example: "BK-0045",
    next: "0045",
    resets: "Tidak pernah",
  },
  {
    key: "close",
    label: "Berita acara tutup kas",
    format: "BA/{tahun}{bulan}/{urut:3}",
    example: "BA/202611/006",
    next: "006",
    resets: "Tiap bulan",
  },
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
  function rules(unit: string) {
    const held = units.get(unit) ?? unitRules(now, newId);
    units.set(unit, held);
    return held;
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
    numbering: async () => series,
  };
}
