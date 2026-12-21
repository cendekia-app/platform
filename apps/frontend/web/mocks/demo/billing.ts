import { formatIsoDate } from "@cendekia/i18n";

import type { BillingRepository, Wallet } from "~/features/billing/model/billing-repository";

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
        tariffs: [
          {
            feature: "whatsapp",
            current: {
              feature: "whatsapp",
              unitLabel: "message",
              unitPrice: 250,
              id: "demo",
              effectiveFrom: startsOn,
            },
          },
          { feature: "sms" },
          { feature: "ai" },
        ],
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
