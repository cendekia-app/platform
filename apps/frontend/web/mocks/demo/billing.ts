import type { Invoice } from "@cendekia/api-client/billing";
import { formatIsoDate } from "@cendekia/i18n";

import type { BillingRepository, Wallet } from "~/features/billing/model/billing-repository";

const billed = { unitId: "demo", unitName: "SD Bina Bangsa", rate: 2500, multiplierBp: 10_000 };
const invoices: Invoice[] = [
  {
    id: "demo-invoice-2",
    number: "CDK-2026-0002",
    fromMonth: "2026-10-01",
    toMonth: "2026-11-01",
    issuedOn: "2026-12-10",
    dueOn: "2099-12-24",
    state: "partial" as const,
    total: 1_080_000,
    paid: 500_000,
    lines: [
      { ...billed, month: "2026-10-01", days: 31, studentDays: 6696, amount: 540_000 },
      { ...billed, month: "2026-11-01", days: 30, studentDays: 6480, amount: 540_000 },
    ],
    payments: [{ amount: 500_000, receivedOn: "2026-12-14", bankReference: "TRF-1214" }],
  },
  {
    id: "demo-invoice-1",
    number: "CDK-2026-0001",
    fromMonth: "2026-09-01",
    toMonth: "2026-09-01",
    issuedOn: "2026-10-02",
    dueOn: "2026-10-16",
    state: "paid" as const,
    total: 1_537_500,
    paid: 1_537_500,
    lines: [
      { ...billed, month: "2026-09-01", days: 30, studentDays: 6450, amount: 537_500 },
      { kind: "onboarding" as const, amount: 1_000_000 },
    ],
    payments: [{ amount: 1_537_500, receivedOn: "2026-10-09", bankReference: "TRF-1009" }],
  },
].map(({ lines, payments, ...invoice }) =>
  Object.assign(invoice, {
    foundationId: "demo",
    foundationName: "Yayasan Bina Bangsa",
    agreementId: "demo",
    reference: "PKS/2026/001",
    planName: "Sekolah Mandiri",
    lines: lines.map((line) => Object.assign({ kind: "usage" as const }, line)),
    payments: payments.map((payment) =>
      Object.assign(payment, {
        id: payment.bankReference,
        recordedAt: `${payment.receivedOn}T03:00:00Z`,
      }),
    ),
  }),
);

const tariffs = (effectiveFrom: string): Wallet["tariffs"] => [
  {
    feature: "whatsapp",
    current: {
      feature: "whatsapp",
      unitLabel: "message",
      unitPrice: 250,
      id: "demo",
      effectiveFrom,
    },
  },
  { feature: "sms" },
  { feature: "ai" },
];

export function demoBilling(): BillingRepository {
  const requests = new Map<string, Wallet["requests"]>();
  const now = new Date();
  const today = formatIsoDate(now);
  const startsOn = today.slice(0, 4) + "-01-01";
  const endsOn = today.slice(0, 4) + "-12-31";
  return {
    async subscription() {
      return {
        agreement: {
          planCode: "tahunan",
          reference: "DEMO",
          activeCount: 216,
          countedAt: now.toISOString(),
          startsOn,
          endsOn,
          studentQuota: 300,
        },
        plan: {
          id: "demo",
          code: "tahunan",
          term: "one_year",
          name: "Sekolah Mandiri",
          ratePerStudentMonth: 2500,
          termMultiplierBp: 10000,
          unitFloorMonth: 0,
          onboardingFee: 0,
          active: true,
          published: false,
          version: 1,
        },
        quota: {
          agreementId: "demo",
          limit: 300,
          activeCount: 216,
          countedAt: now.toISOString(),
          agreementEndsOn: endsOn,
        },
        modules: [
          { module: "finance", title: "Keuangan", state: "active", startsOn, endsOn },
          { module: "library", title: "Perpustakaan", state: "read_only", startsOn, endsOn },
          { module: "health", title: "Kesehatan", state: "not_active" },
        ],
      };
    },
    invoices: async () => invoices,
    async invoice(_, id) {
      const found = invoices.find((invoice) => invoice.id === id);
      if (!found) throw new Error();
      return found;
    },
    async wallet(unit, month) {
      return {
        balance: {
          available: 35000,
          balance: 45000,
          reserved: 10000,
          lowBalanceAlert: 50000,
          low: true,
          version: 1,
        },
        usage: {
          month,
          services: [{ feature: "whatsapp", quantity: 100, amount: 25000, units: [] }],
        },
        tariffs: tariffs(startsOn),
        requests: requests.get(unit) ?? [],
      };
    },
    async entries(_, filters) {
      const items = [
        {
          id: "1",
          amount: 25000,
          createdAt: now.toISOString(),
          feature: "whatsapp",
          source: "demo",
          kind: "consume",
        } as const,
      ];
      return {
        items: items.filter(
          (item) =>
            (!filters.feature || filters.feature === item.feature) &&
            (!filters.kind || filters.kind === item.kind) &&
            (!filters.from || today >= filters.from) &&
            (!filters.to || today <= filters.to),
        ),
      };
    },
    async request(unit, amount, key) {
      const pending = requests.get(unit) ?? [];
      const same = pending.find((r) => r.id === key);
      if (same) return same;
      if (pending.length >= 3) throw new Error();
      const row = {
        amount,
        id: key,
        reference: "KRD-" + key.slice(0, 8).toUpperCase(),
        requestedAt: new Date().toISOString(),
        status: "pending",
        version: 1,
      } as const;
      requests.set(unit, [row, ...pending]);
      return row;
    },
    async cancel(unit, id) {
      requests.set(unit, requests.get(unit)?.filter((r) => r.id !== id) ?? []);
    },
  };
}
