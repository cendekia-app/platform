import type {
  NewPayComponent,
  OwnPayslips,
  PayComponent,
  PayComponentForm,
  PayComponentList,
  PayRates,
  PayRun,
  PayRunDecision,
  PayRunList,
  PaySetup,
  PaySetupForm,
  PaySetupList,
  PaySlip,
  PaySlipForm,
  SchoolPayRatesForm,
} from "@cendekia/api-client/payroll";
import { http, HttpResponse } from "msw";

// Synthetic pay to look around in mock mode. The server calculates tax and contributions; here they stay as they are.
const base = "*/api/v1/payroll";
const me = "demo-staff-1";
let components: PayComponent[] = [
  { id: "demo-basic", name: "Gaji pokok", kind: "fixed", archived: false, version: 1 },
  { id: "demo-lesson", name: "Honor mengajar", kind: "lesson", archived: false, version: 1 },
  { id: "demo-loan", name: "Cicilan koperasi", kind: "deduction", archived: false, version: 1 },
];
const terms = {
  taxStatus: "K/1",
  permanent: true,
  health: true,
  accident: true,
  oldAge: true,
  pension: true,
} as const;
let people: PaySetup[] = [
  {
    staffId: me,
    name: "Tari Contoh",
    positions: ["teacher"],
    setup: { terms, amounts: [{ componentId: "demo-basic", amount: 4_000_000 }] },
    version: 2,
  },
  {
    staffId: "demo-staff-2",
    name: "Budi Contoh",
    positions: ["treasurer"],
    setup: { terms, amounts: [{ componentId: "demo-basic", amount: 4_500_000 }] },
    version: 2,
  },
  { staffId: "demo-staff-3", name: "Wati Contoh", positions: ["teacher"], version: 1 },
];
let rates: PayRates = {
  national: [
    {
      kind: "income_tax",
      from: "2024-01-01",
      source: "PP 58/2023 dan PMK 168/2023",
      url: "https://peraturan.go.id/files/pp-no-58-tahun-2023.pdf",
    },
    {
      kind: "work",
      from: "2015-07-01",
      source: "PP 44/2015",
      url: "https://peraturan.go.id/files3/pp-no-44-tahun-2015_asli.pdf",
    },
  ],
  rules: {
    accident: [24, 54, 89, 127, 174],
    death: 30,
    health: { employer: 400, worker: 100 },
    healthCeiling: 12_000_000,
    oldAge: { employer: 370, worker: 200 },
    pension: { employer: 200, worker: 100 },
  },
  school: [
    {
      month: "2026-03",
      accidentRate: 24,
      pensionCeiling: 10_000_000,
      minimumWage: 3_000_000,
      source: "Angka contoh",
      version: 1,
    },
  ],
};

const none = { health: 0, accident: 0, death: 0, oldAge: 0, pension: 0 };
const sum = (values: readonly number[]) => values.reduce((all, value) => all + value, 0);
function settle(slip: PaySlip): PaySlip {
  const earnings = sum(slip.lines.filter(({ kind }) => kind !== "deduction").map((l) => l.amount));
  const deductions = sum(
    slip.lines.filter(({ kind }) => kind === "deduction").map((l) => l.amount),
  );
  return { ...slip, earnings, deductions, taxGross: earnings, net: earnings - deductions };
}
const slipOf = ({ staffId, name, setup }: PaySetup): PaySlip[] =>
  setup
    ? [
        settle({
          staffId,
          name,
          terms: setup.terms,
          lines: setup.amounts.flatMap(({ componentId, amount }) => {
            const found = components.find(({ id }) => id === componentId);
            return found
              ? [{ componentId, name: found.name, kind: found.kind, lessons: 0, rate: 0, amount }]
              : [];
          }),
          final: false,
          employer: none,
          worker: none,
          wage: sum(setup.amounts.map(({ amount }) => amount)),
          earnings: 0,
          deductions: 0,
          net: 0,
          tax: 0,
          taxGross: 0,
          taxRate: 0,
          zakat: 0,
        }),
      ]
    : [];
const filled = (run: PayRun): PayRun => {
  const gross = sum(run.slips.map(({ earnings }) => earnings));
  const net = sum(run.slips.map((slip) => slip.net));
  return {
    ...run,
    net,
    people: run.slips.length,
    missing: people.filter(({ setup }) => !setup).map(({ staffId, name }) => ({ staffId, name })),
    journal: [
      { account: "pay", debit: gross, credit: 0 },
      { account: "net_pay", debit: 0, credit: net },
      { account: "deductions", debit: 0, credit: gross - net },
    ],
  };
};
const opened = (id: string, month: string, change: Partial<PayRun> = {}): PayRun =>
  filled({
    id,
    month,
    state: "draft",
    note: "",
    net: 0,
    tax: 0,
    contributions: 0,
    people: 0,
    slips: people.flatMap(slipOf),
    missing: [],
    journal: [],
    ownRun: false,
    followed: false,
    version: 1,
    ...change,
  });
let runs: PayRun[] = [
  opened("demo-run-2", "2026-12", { state: "submitted" }),
  opened("demo-run-1", "2026-11", { state: "paid", paidOn: "2026-11-28", followed: true }),
];

const missing = () =>
  HttpResponse.json({ status: 404, title: "Data tidak ditemukan" }, { status: 404 });
const saveRun = (id: unknown, change: (run: PayRun) => Partial<PayRun>) => {
  const run = runs.find((one) => one.id === id);
  if (!run) return missing();
  const next = filled({ ...run, ...change(run), version: run.version + 1 });
  runs = runs.map((one) => (one.id === id ? next : one));
  return HttpResponse.json<PayRun>(next);
};
const decided = { approved: "approved", returned: "draft", void: "void" } as const;

export const demoPayrollHandlers = [
  http.get(`${base}/components`, () => HttpResponse.json<PayComponentList>({ items: components })),
  http.post<never, NewPayComponent>(`${base}/components`, async ({ request }) => {
    const made = {
      ...(await request.json()),
      id: `demo-component-${Date.now()}`,
      archived: false,
      version: 1,
    };
    components = [...components, made];
    return HttpResponse.json<PayComponent>(made, { status: 201 });
  }),
  http.put<{ id: string }, PayComponentForm>(
    `${base}/components/:id`,
    async ({ params, request }) => {
      const form = await request.json();
      const known = components.find(({ id }) => id === params.id);
      if (!known) return missing();
      const next = { ...known, ...form, version: known.version + 1 };
      components = components.map((one) => (one.id === next.id ? next : one));
      return HttpResponse.json<PayComponent>(next);
    },
  ),
  http.get(`${base}/staff`, () => HttpResponse.json<PaySetupList>({ items: people })),
  http.get(`${base}/staff/:id`, ({ params }) => {
    const one = people.find(({ staffId }) => staffId === params.id);
    return one ? HttpResponse.json<PaySetup>(one) : missing();
  }),
  http.put<{ id: string }, PaySetupForm>(`${base}/staff/:id`, async ({ params, request }) => {
    const setup = await request.json();
    const known = people.find(({ staffId }) => staffId === params.id);
    if (!known) return missing();
    const next = { ...known, setup, version: known.version + 1 };
    people = people.map((one) => (one.staffId === next.staffId ? next : one));
    return HttpResponse.json<PaySetup>(next);
  }),
  http.get(`${base}/rates`, () => HttpResponse.json<PayRates>(rates)),
  http.put<{ month: string }, SchoolPayRatesForm>(
    `${base}/rates/:month`,
    async ({ params: { month }, request }) => {
      const form = await request.json();
      const version = (rates.school.find((one) => one.month === month)?.version ?? 0) + 1;
      const school = [
        { ...form, month, version },
        ...rates.school.filter((one) => one.month !== month),
      ].toSorted((a, b) => b.month.localeCompare(a.month));
      rates = { ...rates, school };
      return HttpResponse.json<PayRates>(rates);
    },
  ),
  http.get(`${base}/runs`, () => HttpResponse.json<PayRunList>({ items: runs })),
  http.post<never, { month: string }>(`${base}/runs`, async ({ request }) => {
    const { month } = await request.json();
    const run = opened(`demo-run-${Date.now()}`, month);
    runs = [run, ...runs];
    return HttpResponse.json<PayRun>(run, { status: 201 });
  }),
  http.get(`${base}/runs/:id`, ({ params }) => {
    const run = runs.find(({ id }) => id === params.id);
    return run ? HttpResponse.json<PayRun>(run) : missing();
  }),
  http.post(`${base}/runs/:id/rebuild`, ({ params }) =>
    saveRun(params.id, () => ({ slips: people.flatMap(slipOf) })),
  ),
  http.put<{ id: string; staff: string }, PaySlipForm>(
    `${base}/runs/:id/slips/:staff`,
    async ({ params, request }) => {
      const { final, lines } = await request.json();
      const changed = (slip: PaySlip) =>
        settle({
          ...slip,
          final,
          lines: lines.flatMap(({ componentId, lessons, amount }) => {
            const found = components.find(({ id }) => id === componentId);
            if (!found) return [];
            const { name, kind } = found;
            const lesson = kind === "lesson";
            return [
              {
                componentId,
                name,
                kind,
                lessons,
                rate: lesson ? amount : 0,
                amount: lesson ? lessons * amount : amount,
              },
            ];
          }),
        });
      return saveRun(params.id, ({ slips }) => ({
        slips: slips.map((slip) => (slip.staffId === params.staff ? changed(slip) : slip)),
      }));
    },
  ),
  http.post(`${base}/runs/:id/submission`, ({ params }) =>
    saveRun(params.id, () => ({ state: "submitted", note: "" })),
  ),
  http.post<{ id: string }, PayRunDecision>(
    `${base}/runs/:id/decision`,
    async ({ params, request }) => {
      const { decision, note } = await request.json();
      return saveRun(params.id, () => ({ state: decided[decision], note }));
    },
  ),
  http.post<{ id: string }, { paidOn: string }>(
    `${base}/runs/:id/payment`,
    async ({ params, request }) => {
      const { paidOn } = await request.json();
      return saveRun(params.id, () => ({ state: "paid", paidOn }));
    },
  ),
  http.get(`${base}/my-payslips`, () =>
    HttpResponse.json<OwnPayslips>({
      items: runs.flatMap(({ id, month, paidOn, slips }) => {
        const slip = slips.find(({ staffId }) => staffId === me);
        return slip && paidOn ? [{ runId: id, month, paidOn, slip }] : [];
      }),
    }),
  ),
];
