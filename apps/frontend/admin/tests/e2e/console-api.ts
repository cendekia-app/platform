import type { Page, Request } from "@playwright/test";

const day = 86_400_000;
const from = (days: number) => new Date(Date.now() + days * day);
const at = (days: number) => from(days).toISOString();
const on = (days: number) => at(days).slice(0, 10);
export const id = (kind: number, n: number) =>
  `00000000-0000-4000-8${String(kind).padStart(3, "0")}-${String(n).padStart(12, "0")}`;

const names = ["Al-Hikmah", "Bina Insani", "Cahaya Ilmu", "Darul Ulum", "Harapan Bangsa"];
const kinds = ["tk", "ra", "sd", "mi", "smp", "mts", "sma", "ma", "smk", "pesantren"] as const;

const foundations = names.map((name, n) => ({
  id: id(1, n),
  name: `Yayasan ${name}`,
  version: 1,
  createdAt: at(-40 * (names.length - n)),
}));
const institutions = foundations.map(({ id: foundationId, name }, n) => ({
  id: id(2, n),
  foundationId,
  name: name.replace("Yayasan", "Perguruan"),
  version: 1,
  createdAt: at(-30),
}));
const units = foundations.flatMap((foundation, n) =>
  Array.from({ length: 2 }, (_, i) => {
    const level = kinds[(n * 2 + i) % kinds.length] ?? "sd";
    return {
      id: id(3, n * 2 + i),
      foundationId: foundation.id,
      institutionId: id(2, n),
      level,
      name: `${level.toUpperCase()} ${names[n]}`,
      npsn: `2010${String(1000 + n * 2 + i)}`,
      timeZone: "Asia/Jakarta",
      version: 1,
    };
  }),
);
const agreements = foundations.slice(0, 4).map((foundation, n) => ({
  id: id(4, n),
  foundationId: foundation.id,
  reference: `PKS/2026/0${n + 11}`,
  planCode: n % 2 ? "lengkap" : "dasar",
  studentQuota: 300 + n * 150,
  startsOn: on(-200),
  endsOn: on([200, 20, 320, -10][n] ?? 100),
  version: 1,
  createdAt: at(-200),
}));
const plans = [
  { code: "dasar", name: "Dasar", ratePerStudentMonth: 3000 },
  { code: "lengkap", name: "Lengkap", ratePerStudentMonth: 5500 },
].map((plan, n) =>
  Object.assign(plan, {
    id: id(5, n),
    term: "one_year",
    active: true,
    published: n === 0,
    onboardingFee: 1_500_000,
    unitFloorMonth: 250_000,
    termMultiplierBp: 10_000,
    version: 1,
  }),
);
const tickets = [
  { category: "data_import", summary: "Impor murid berhenti di baris 40.", status: "open" },
  { category: "question", summary: "Cara mencetak kuitansi setoran kelas.", status: "responded" },
  { category: "report", summary: "Laporan mingguan belum muncul.", status: "resolved" },
  { category: "question", summary: "Struk setoran kelas tidak keluar.", status: "responded" },
].map((ticket, n) =>
  Object.assign(ticket, {
    id: id(6, n),
    foundationId: id(1, n),
    channel: n === 3 ? "app" : "whatsapp",
    ...(n === 3 ? { page: "/finance/savings", unitId: id(3, 6) } : {}),
    reporterRole: "operator",
    receivedAt: at(-n - 1),
    createdBy: "console",
    version: 1,
    ...(n ? { respondedAt: at(-n), firstResponseWorkingMinutes: 95 } : {}),
    ...(n === 2 ? { resolvedAt: at(-1) } : {}),
  }),
);
/** The one ticket that somebody of a school sent from the app. */
export const questionTicket = tickets.find(({ channel }) => channel === "app");
const questionMessages = [
  { id: id(24, 0), fromSchool: true, text: "Struk setoran tidak tercetak.", sentAt: at(-1) },
];
const incidents = [
  {
    id: id(7, 0),
    foundationId: id(1, 1),
    unitIds: [id(3, 2)],
    severity: "major",
    status: "open",
    summary: "Daftar kelas terkirim ke penerima yang salah.",
    detectedAt: at(-1),
    processorAwareAt: at(-1),
    controllerAwareAt: at(-1),
    affectedSubjectCount: 28,
    version: 1,
    notices: [
      { id: id(8, 0), recipient: "foundation", status: "sent", dueAt: at(1), sentAt: at(-0.5) },
      { id: id(8, 2), recipient: "data_subjects", status: "sent", dueAt: at(2), sentAt: at(-0.5) },
      { id: id(8, 1), recipient: "authority", status: "pending", dueAt: at(2) },
    ],
  },
];
const topUps = [2_000_000, 500_000].map((amount, n) => ({
  id: id(9, n),
  foundationId: id(1, n),
  reference: `TOP-20${n + 1}`,
  amount,
  status: "pending",
  requestedAt: at(-n - 1),
  version: 1,
}));
const invoiceLines = ["2026-10-01", "2026-11-01"].flatMap((month, n) => [
  {
    kind: "usage",
    unitId: units[0]?.id,
    unitName: units[0]?.name,
    month,
    days: n ? 30 : 31,
    studentDays: n ? 3210 : 3100,
    rate: 3000,
    multiplierBp: 10_000,
    amount: n ? 321_000 : 300_000,
  },
]);
const invoices = ["overdue", "partial", "paid", "cancelled"].map((state, n) => ({
  id: id(18, n),
  number: `CDK-2026-000${4 - n}`,
  foundationId: id(1, n),
  foundationName: foundations[n]?.name,
  agreementId: id(4, n),
  reference: agreements[n]?.reference,
  planName: "Dasar",
  fromMonth: "2026-10-01",
  toMonth: "2026-11-01",
  issuedOn: on(-20),
  dueOn: on(n ? 5 : -5),
  total: 621_000,
  paid: { overdue: 0, partial: 200_000, paid: 621_000, cancelled: 0 }[state] ?? 0,
  state,
}));
const runs = units.slice(0, 5).map((unit, n) => ({
  id: id(10, n),
  unitId: unit.id,
  status: n === 1 ? "difference" : "ok",
  startedAt: at(-0.3),
  finishedAt: at(-0.29),
  accountsChecked: 240 + n,
  journalsChecked: 900,
  postingsChecked: 1800,
  differenceCount: n === 1 ? 1 : 0,
  differences:
    n === 1
      ? [{ check: "balance_mismatch", accountId: id(11, 1), expected: 150_000, actual: 145_000 }]
      : [],
}));
const flags = [
  {
    key: "attendance.scan",
    description: "Absen dengan kartu QR",
    module: "attendance",
    client: true,
    defaultEnabled: false,
    globalEnabled: false,
    removeBy: on(90),
  },
];
const audit = (
  [
    ["org.unit.move", "org.unit", 1, [["institutionId", id(2, 0), id(2, 1)]]],
    [
      "entitlement.agreement.update",
      "entitlement.agreement",
      undefined,
      [["studentQuota", 250, 300]],
    ],
    ["org.unit_identity.update", "org.unit", 0, [["npsn", "20109998", "20109999"], ["name"]]],
    ["access.membership.revoke", "access.membership", 0, [["roles", ["teller"], []]]],
    ["billing.topup.verify", "billing.topup", undefined, []],
    ["org.foundation.create", "org.foundation", undefined, [["name"]]],
  ] as const
).map(([action, targetType, unit, changes], n) => ({
  id: id(12, n),
  seq: 46 - n,
  action,
  actorKind: action.startsWith("access") ? "staff" : "console",
  targetType,
  unitId: unit === undefined ? undefined : id(3, unit),
  occurredAt: at(-0.1 - n * 0.7),
  hash: "x",
  changes: changes.map(([field, old, next]) =>
    old === undefined ? { field, secret: true } : { field, old, new: next, secret: false },
  ),
}));

const rule = (n: number, unit: number, patch: object) => ({
  id: id(17, n),
  unitId: id(3, unit),
  revision: n + 1,
  ownership: "private",
  educationStream: "sekolah",
  allowedFeeKinds: ["spp", "admission"],
  acceptVoluntary: true,
  reliefApproved: true,
  custodyApproved: true,
  openingApproved: false,
  validFrom: on(-150),
  validThrough: on(200),
  issuer: "Ketua Pengurus Yayasan",
  decreeNumber: `0${n + 12}/SK/2026`,
  decreedOn: on(-160),
  jurisdiction: "Dinas Pendidikan Contoh",
  status: "approved",
  proposedByMe: true,
  proposedAt: at(-155),
  version: 2,
  ...patch,
});
/** The first school's rule applies while its next one waits for this member of staff. */
const feeRules: Record<string, object[]> = {
  [id(3, 0)]: [
    rule(1, 0, {
      status: "proposed",
      proposedByMe: false,
      proposedAt: at(-1),
      validFrom: on(201),
      validThrough: on(565),
      allowedFeeKinds: ["spp", "admission", "activity"],
      version: 1,
    }),
    rule(0, 0, {}),
  ],
};

const signUp = (n: number, state: string, patch: object) => ({
  id: id(20, n),
  state,
  foundationName: [
    "Yayasan Tunas Harapan",
    "Yayasan Harapan Bangsa",
    "Yayasan Mentari",
    "Yayasan Bina Insani",
  ][n],
  planCode: "dasar",
  modules: ["finance", "attendance"],
  submittedAt: at(-3 + n),
  version: 1,
  units: [
    { name: "SD Tunas Harapan", level: "sd", npsn: "20109001", students: 180 },
    { name: "SMP Tunas Harapan", level: "smp", npsn: "20109002", students: 95 },
  ],
  contact: {
    name: "Rahmat Hidayat",
    role: "Kepala sekolah",
    phone: "+6281200000001",
    email: "rahmat@example.test",
  },
  ...patch,
});
/** One request waits and names a number another school uses; two are being prepared; one was declined. */
const signUps = [
  signUp(0, "submitted", {
    note: "Kami ingin mulai bulan Januari.",
    units: [
      { name: "SD Tunas Harapan", level: "sd", npsn: "20109001", students: 180 },
      { name: "RA Al-Hikmah", level: "ra", npsn: "20101001", students: 40 },
    ],
  }),
  signUp(1, "accepted", {
    decidedAt: at(-1),
    foundationId: id(1, 4),
    units: [{ name: "SMK Harapan Bangsa", level: "smk", npsn: "20101008", students: 310 }],
  }),
  signUp(3, "accepted", {
    decidedAt: at(-1),
    foundationId: id(1, 1),
    units: [
      { name: "SD Bina Insani", level: "sd", npsn: "20101002", students: 310 },
      { name: "MI Bina Insani", level: "mi", npsn: "20101003", students: 120 },
      { name: "SMP Bina Insani", level: "smp", npsn: "20101091", students: 90 },
    ],
  }),
  signUp(2, "declined", {
    contact: undefined,
    decidedAt: at(-1),
    declineReason: "NPSN sekolah tidak ditemukan.",
  }),
];

const list = (items: unknown[]) => ({ items });
const byFoundation = <T extends { foundationId: string }>(items: T[], url: URL) => {
  const wanted = url.searchParams.get("foundationId");
  return wanted ? items.filter((item) => item.foundationId === wanted) : items;
};
const byStatus = <T extends { status: string }>(items: T[], url: URL) => {
  const wanted = url.searchParams.get("status");
  return wanted ? items.filter((item) => item.status === wanted) : items;
};

function withLines(invoice: (typeof invoices)[number]) {
  return {
    ...invoice,
    lines: invoiceLines,
    payments: invoice.paid
      ? [
          {
            id: id(19, 0),
            amount: invoice.paid,
            receivedOn: on(-3),
            bankReference: "BCA-101",
            recordedAt: at(-3),
          },
        ]
      : [],
  };
}

/** What a foundation's own parts answer: `/foundations/<id>/<part>`. */
const parts: Record<string, () => unknown> = {
  onboarding: () => ({ state: "none" }),
  credits: () => ({
    balance: 1_250_000,
    available: 1_200_000,
    reserved: 50_000,
    lowBalanceAlert: 200_000,
    low: false,
    version: 1,
  }),
  "board-members": () =>
    list([{ accountId: id(13, 0), foundationId: id(1, 0), createdAt: at(-20) }]),
  "credits/entries": () =>
    list([{ id: id(14, 0), kind: "topup", amount: 1_250_000, createdAt: at(-9), source: "bank" }]),
  notices: () =>
    list(
      [30, -60, -300].map((days, n) => ({
        id: id(15, n),
        foundationId: id(1, 0),
        version: 3 - n,
        title: "Pemberitahuan privasi untuk wali murid",
        body: "Sekolah menyimpan data murid untuk menyelenggarakan pendidikan.\n\nWali dapat meminta untuk melihat atau memperbaiki data anaknya di kantor tata usaha.",
        effectiveFrom: on(days),
        publishedAt: at(days - 7),
      })),
    ),
  "consent-purposes": () =>
    list(
      ["Foto kegiatan di brosur sekolah", "Kabar sekolah lewat email"].map((title, n) => ({
        id: id(16, n),
        code: `purpose_${n}`,
        title,
        description: "Hanya dipakai setelah wali menyetujuinya.",
        active: n === 0,
      })),
    ),
};

/** What each read answers; the path without its `/v1/<module>/console` start. */
function answer(path: string, url: URL): unknown {
  const foundation = foundations.find((item) => path === `/foundations/${item.id}`);
  if (foundation) return foundation;
  if (path.endsWith("/invoice-preview"))
    return {
      foundationName: foundations[0]?.name,
      reference: "PKS/2026/011",
      planName: "Dasar",
      total: 621_000,
      lines: invoiceLines,
    };
  const invoice = invoices.find((item) => path === `/invoices/${item.id}`);
  if (invoice) return withLines(invoice);
  if (path.endsWith("/messages")) return { items: questionMessages };
  const ticket = tickets.find((item) => path === `/support-tickets/${item.id}`);
  if (ticket) return ticket;
  if (path.startsWith("/signups/")) return signUps.find((item) => path === `/signups/${item.id}`);
  const known = parts[path.split("/").slice(3).join("/")];
  if (known) return known();
  // Of the foundation being prepared, one school has its basic data on.
  if (path === `/agreements/${id(4, 1)}/activations`)
    return list([
      {
        id: id(23, 0),
        agreementId: id(4, 1),
        unitId: id(3, 2),
        module: "core",
        startsOn: on(-200),
        endsOn: on(20),
        state: "active",
        version: 1,
      },
    ]);
  if (path.endsWith("/fee-authorities")) return list(feeRules[path.split("/")[2] ?? ""] ?? []);
  const lists: Record<string, () => unknown[]> = {
    "/foundations": () => foundations,
    "/institutions": () => byFoundation(institutions, url),
    "/units": () => byFoundation(units, url),
    "/agreements": () => agreements,
    "/plans": () => plans,
    "/support-tickets": () => byStatus(byFoundation(tickets, url), url),
    "/incidents": () => byStatus(incidents, url),
    "/top-up-requests": () => topUps,
    "/invoices": () => {
      const wanted = url.searchParams.get("state");
      return invoices.filter(({ state }) => !wanted || state === wanted);
    },
    "/signups": () => {
      const wanted = url.searchParams.get("state");
      return signUps.filter(({ state }) => !wanted || state === wanted);
    },
    "/ledger/reconciliation-runs": () => byStatus(runs, url),
    "/flags": () => flags,
    "/modules": () => [
      { key: "finance", kind: "optional", title: "Keuangan" },
      { key: "attendance", kind: "optional", title: "Kehadiran" },
    ],
    "/entries": () => audit,
  };
  return list(lists[path]?.() ?? []);
}

/** Serves the console a small, whole business and keeps every change it sends. */
export async function serveConsole(page: Page, { broken }: { broken?: string } = {}) {
  const sent: Request[] = [];
  await page.route("**/v1/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^.*\/console/, "");
    if (broken && path === broken)
      return route.fulfill({
        status: 501,
        contentType: "application/problem+json",
        body: JSON.stringify({ title: "Fitur ini belum tersedia", status: 501 }),
      });
    if (request.method() === "GET") return route.fulfill({ json: answer(path, url) });
    sent.push(request);
    const body = (request.postDataJSON() ?? {}) as Record<string, unknown>;
    return route.fulfill({
      status: request.method() === "POST" && !/respond|resolve|reopen/.test(path) ? 201 : 200,
      json: { ...body, id: foundations[0]?.id, version: 2 },
    });
  });
  return sent;
}
