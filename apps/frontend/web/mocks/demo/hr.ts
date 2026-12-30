import type {
  StaffCredential,
  StaffCredentialForm,
  Employee,
  EmployeeList,
  EmploymentForm,
  OwnStaffLeave,
  StaffContractEnd,
  StaffContractForm,
  StaffLeave,
  StaffLeaveDays,
  StaffLeaveDecision,
  StaffLeaveForm,
  StaffLeavePage,
  StaffLeaveRules,
  StaffLeaveRulesForm,
} from "@cendekia/api-client/hr";
import { http, HttpResponse } from "msw";

// A synthetic staff office to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/hr";
const me = "demo-staff-1";
let staff: Employee[] = [
  {
    staffId: me,
    name: "Tari Contoh",
    positions: ["teacher"],
    employment: { status: "permanent", joinedOn: "2021-07-12", education: "s1", certified: true },
    contracts: [],
    overLimit: false,
    version: 2,
  },
  {
    staffId: "demo-staff-2",
    name: "Budi Contoh",
    positions: ["treasurer"],
    employment: { status: "contract", joinedOn: "2025-01-06", education: "s1", certified: false },
    contracts: [
      {
        id: "demo-paper-1",
        kind: "contract",
        number: "021/PK/2025",
        duty: "Bendahara",
        startsOn: "2025-01-06",
        endsOn: "2027-01-05",
        version: 1,
      },
    ],
    alert: "ends-soon",
    overLimit: false,
    version: 2,
  },
  {
    staffId: "demo-staff-3",
    name: "Wati Contoh",
    positions: ["teacher"],
    contracts: [],
    overLimit: false,
    version: 1,
  },
];
let leaves: StaffLeave[] = [
  {
    id: "demo-leave-1",
    staffId: "demo-staff-2",
    name: "Budi Contoh",
    kind: "annual",
    startsOn: "2027-01-11",
    endsOn: "2027-01-13",
    days: 3,
    reason: "Acara keluarga di luar kota",
    substitute: "Wati Contoh",
    state: "requested",
    note: "",
    canDecide: true,
    canWithdraw: true,
    version: 1,
  },
];
let rules: StaffLeaveRules = { annualDays: 12, afterMonths: 12, version: 1 };

const missing = () =>
  HttpResponse.json({ status: 404, title: "Data tidak ditemukan" }, { status: 404 });
/** The paper that counts today: the first one that did not end. */
const settled = (one: Employee): Employee => {
  const { contract: _, ...rest } = one;
  const contract = one.contracts.find(({ endedOn }) => !endedOn);
  return { ...rest, version: one.version + 1, ...(contract ? { contract } : {}) };
};
staff = staff.map(settled);
const save = (next: Employee | undefined) => {
  if (!next) return missing();
  const kept = settled(next);
  staff = staff.map((one) => (one.staffId === kept.staffId ? kept : one));
  return HttpResponse.json<Employee>(kept);
};
const withPaper = (id: unknown) =>
  staff.find(({ contracts }) => contracts.some((p) => p.id === id));
const daysOf = (first: string, last: string) =>
  Math.max(0, (Date.parse(last) - Date.parse(first)) / 86_400_000 + 1);
const saveLeave = (id: unknown, change: Partial<StaffLeave>) => {
  const leave = leaves.find((one) => one.id === id);
  if (!leave) return missing();
  const next = { ...leave, ...change, canWithdraw: false, version: leave.version + 1 };
  leaves = leaves.map((one) => (one.id === id ? next : one));
  return HttpResponse.json<StaffLeave>(next);
};

const records = new Map<string, StaffCredential[]>([
  [
    me,
    [
      {
        id: "demo-line",
        kind: "superior",
        startsOn: "2025-01-06",
        superiorId: "demo-staff-2",
        superiorName: "Budi Contoh",
        version: 2,
      },
      { id: "demo-health", kind: "health", startsOn: "2025-01-06", masked: "****1001", version: 2 },
    ],
  ],
]);
const leadsTo = (from: string, to: string): boolean =>
  from === to || (records.get(from) ?? []).some((r) => r.superiorId && leadsTo(r.superiorId, to));
const numbers = new Map([["demo-health", "DEMO1001"]]);
export const demoHrHandlers = [
  http.get(`${base}/chart`, ({ request }) => {
    const on = new URL(request.url).searchParams.get("on") ?? "";
    return HttpResponse.json({
      items: staff.map(({ staffId, name, positions }) => ({
        staffId,
        name,
        positions,
        superiorId: records
          .get(staffId)
          ?.find((r) => r.kind === "superior" && r.startsOn <= on && (!r.endsOn || r.endsOn >= on))
          ?.superiorId,
      })),
    });
  }),
  http.get(`${base}/credentials`, ({ request }) => {
    const id = new URL(request.url).searchParams.get("staffId") ?? me;
    const person = staff.find((p) => p.staffId === id);
    return person
      ? HttpResponse.json({
          items: records.get(id) ?? [],
          education: person.employment?.education,
          certified: person.employment?.certified,
        })
      : missing();
  }),
  http.get(`${base}/credentials/:id`, ({ params }) => {
    const number = numbers.get(String(params.id));
    return number ? HttpResponse.json({ number }) : missing();
  }),
  http.put(`${base}/employees/:id/credentials`, async ({ request, params }) => {
    const key = String(params.id);
    const { number, ...body } = (await request.json()) as StaffCredentialForm;
    if (body.superiorId && leadsTo(body.superiorId, key))
      return HttpResponse.json(
        { status: 409, title: "Atasan membentuk lingkaran", code: "hr-circle" },
        { status: 409 },
      );
    const list = records.get(key) ?? [];
    const old = list.find((r) => r.kind === body.kind && r.startsOn === body.startsOn);
    const id = old?.id ?? crypto.randomUUID();
    if (number) numbers.set(id, number);
    const kept = numbers.get(id);
    const superiorName = staff.find((p) => p.staffId === body.superiorId)?.name;
    const next: StaffCredential = {
      ...body,
      id,
      version: (old?.version ?? 1) + 1,
      ...(kept ? { masked: "****" + kept.slice(-4) } : {}),
      ...(superiorName ? { superiorName } : {}),
    };
    records.set(key, [next, ...list.filter((r) => r !== old)]);
    return HttpResponse.json(next);
  }),
  http.get(`${base}/employees`, () =>
    HttpResponse.json<EmployeeList>({
      items: staff.map(({ contracts: _, overLimit: __, version: ___, ...one }) => one),
    }),
  ),
  http.get(`${base}/employees/:id`, ({ params }) => {
    const one = staff.find(({ staffId }) => staffId === params.id);
    return one ? HttpResponse.json<Employee>(one) : missing();
  }),
  http.put<{ id: string }, EmploymentForm>(`${base}/employees/:id`, async ({ params, request }) => {
    const one = staff.find(({ staffId }) => staffId === params.id);
    return save(one && { ...one, employment: await request.json() });
  }),
  http.post<never, StaffContractForm & { staffId: string }>(
    `${base}/contracts`,
    async ({ request }) => {
      const { staffId, ...form } = await request.json();
      const one = staff.find((known) => known.staffId === staffId);
      const paper = { ...form, id: `demo-paper-${Date.now()}`, version: 1 };
      return save(one && { ...one, contracts: [paper, ...one.contracts] });
    },
  ),
  http.put<{ id: string }, StaffContractForm>(
    `${base}/contracts/:id`,
    async ({ params, request }) => {
      const form = await request.json();
      const one = withPaper(params.id);
      return save(
        one && {
          ...one,
          contracts: one.contracts.map((p) =>
            p.id === params.id ? Object.assign({}, form, { id: p.id, version: p.version + 1 }) : p,
          ),
        },
      );
    },
  ),
  http.post<{ id: string }, StaffContractEnd>(
    `${base}/contracts/:id/end`,
    async ({ params, request }) => {
      const { endedOn, reason } = await request.json();
      const one = withPaper(params.id);
      return save(
        one && {
          ...one,
          contracts: one.contracts.map((p) =>
            p.id === params.id
              ? Object.assign({}, p, { endedOn, endReason: reason, version: p.version + 1 })
              : p,
          ),
        },
      );
    },
  ),
  http.get(`${base}/leaves`, ({ request }) => {
    const state = new URL(request.url).searchParams.get("state");
    return HttpResponse.json<StaffLeavePage>({
      items: leaves.filter((one) => !state || one.state === state),
    });
  }),
  http.get(`${base}/my-leave`, () =>
    HttpResponse.json<OwnStaffLeave>({
      staffId: me,
      allowance: { year: 2026, days: rules.annualDays, used: 0, left: rules.annualDays },
      items: leaves.filter(({ staffId }) => staffId === me),
    }),
  ),
  http.get(`${base}/leave-days`, ({ request }) => {
    const { searchParams } = new URL(request.url);
    return HttpResponse.json<StaffLeaveDays>({
      days: daysOf(searchParams.get("startsOn") ?? "", searchParams.get("endsOn") ?? ""),
      calendarKnown: true,
    });
  }),
  http.post<never, StaffLeaveForm>(`${base}/leaves`, async ({ request }) => {
    const form = await request.json();
    const staffId = form.staffId ?? me;
    const leave: StaffLeave = {
      ...form,
      id: `demo-leave-${Date.now()}`,
      staffId,
      name: staff.find((one) => one.staffId === staffId)?.name ?? "",
      days: daysOf(form.startsOn, form.endsOn),
      state: "requested",
      note: "",
      canDecide: staffId !== me,
      canWithdraw: true,
      version: 1,
    };
    leaves = [leave, ...leaves];
    return HttpResponse.json<StaffLeave>(leave, { status: 201 });
  }),
  http.post<{ id: string }, StaffLeaveDecision>(
    `${base}/leaves/:id/decision`,
    async ({ params, request }) => {
      const { state, note } = await request.json();
      return saveLeave(params.id, { state, note, canDecide: state === "approved" });
    },
  ),
  http.post(`${base}/leaves/:id/withdrawal`, ({ params }) =>
    saveLeave(params.id, { state: "withdrawn", canDecide: false }),
  ),
  http.get(`${base}/leave-rules`, () => HttpResponse.json<StaffLeaveRules>(rules)),
  http.put<never, StaffLeaveRulesForm>(`${base}/leave-rules`, async ({ request }) => {
    rules = { ...(await request.json()), version: rules.version + 1 };
    return HttpResponse.json<StaffLeaveRules>(rules);
  }),
];
