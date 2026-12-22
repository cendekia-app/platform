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

function seed(): Policy[] {
  const note = (value: number) => ({ value, form: "note" as const });
  const coin = (value: number) => ({ value, form: "coin" as const });
  return [
    money(
      "finance.cash_denominations",
      "denominations",
      {
        denominations: [
          ...[100000, 50000, 20000, 10000, 5000, 2000, 1000].map(note),
          ...[1000, 500, 200, 100].map(coin),
        ],
      },
      { minItems: 1, ...amounts },
    ),
    money(
      "finance.collection_channels",
      "choices",
      { choices: ["collective", "teller"] },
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
  ];
}

const refusal = (status: number, code: string, title: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${code}`);

/** The demo's policy rules in memory: one proposal per key, money waits for a decision. It does not check who. */
export function demoSettings(
  now: () => Date = () => new Date(),
  newId: () => string = () => crypto.randomUUID(),
): SettingsRepository {
  const policies = seed();
  const me = "demo-operator";
  const changes: PolicyChange[] = [];
  const sent = new Map<string, PolicyChange>();
  const find = (key: string) => policies.find((p) => p.key === key)!;
  const today = () => new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta" }).format(now());

  function apply(change: PolicyChange) {
    const policy = find(change.key);
    if (change.effectiveFrom > today()) policy.upcoming = change;
    else {
      policy.value = change.value;
      policy.isDefault = false;
      policy.effectiveFrom = change.effectiveFrom;
    }
  }
  function add(
    partial: Pick<PolicyChange, "key" | "value" | "effectiveFrom" | "reason">,
    by: string,
  ) {
    const policy = find(partial.key);
    if (policy.pendingChangeId)
      throw refusal(409, "change-pending", "Masih ada perubahan yang menunggu persetujuan");
    const change: PolicyChange = {
      ...partial,
      id: newId(),
      previousValue: policy.value,
      status: policy.money ? "proposed" : "approved",
      proposedBy: by,
      createdAt: now().toISOString(),
      version: 1,
    };
    changes.unshift(change);
    if (policy.money) policy.pendingChangeId = change.id;
    else apply(change);
    return change;
  }
  function decide(id: string, status: "approved" | "rejected" | "withdrawn", note?: string) {
    const change = changes.find((c) => c.id === id);
    if (change?.status !== "proposed")
      throw refusal(409, "already-decided", "Perubahan ini sudah diputuskan");
    Object.assign(change, { status, decisionNote: note, version: change.version + 1 });
    delete find(change.key).pendingChangeId;
    if (status === "approved") apply(change);
    return { ...change };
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
    policies: async () => structuredClone(policies),
    changes: async () => structuredClone(changes),
    people: async () => ({ "demo-bendahara": "Siti Rahmawati" }),
    async propose(_unit, body, key) {
      const change = sent.get(key) ?? add(body, me);
      sent.set(key, change);
      return { ...change };
    },
    approve: async (_unit, id) => decide(id, "approved"),
    reject: async (_unit, id, note) => decide(id, "rejected", note),
    withdraw: async (_unit, id) => decide(id, "withdrawn"),
    numbering: async () => series,
  };
}
