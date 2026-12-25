import type {
  AuditFinding,
  FoundationAudit,
  FoundationPolicy,
  FoundationProfile,
} from "@cendekia/api-client/consolidation";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

import { scenario } from "./scenario";
import { createDemoStore } from "./store";

// Synthetic rules and findings: a unit reads as a school, the foundation as its board. The server keeps the rules.
const day = (offset: number) => formatIsoDate(new Date(Date.now() + offset * 86_400_000));
const schools = () =>
  createDemoStore(scenario.tenants[0]!)
    .read()
    .units.map(({ id, name }) => ({ id, name }));

const confirmed = new Set<string>();
const answers = new Map<string, string>();

function policies(): FoundationPolicy[] {
  const receipts = (id: string, read: number) =>
    schools().map((school, at) => ({
      school,
      ...((at < read || confirmed.has(id + school.id)) && { confirmedOn: day(-3 - at) }),
    }));
  return [
    {
      id: "01900000-0000-7000-8000-000000000a01",
      title: "Kas sekolah dihitung dua orang setiap sore",
      number: "014/SK/XII/2026",
      body: "Mulai Januari, kas dihitung oleh bendahara dan satu saksi setiap sore.\n\n1. Hitung uang sebelum pukul 15.00.\n2. Catat hasilnya di Cendekia pada hari yang sama.\n3. Selisih dilaporkan ke kepala sekolah hari itu juga.",
      startsOn: day(18),
      state: "issued",
      issuedOn: day(-4),
      reason: "",
      receipts: receipts("01900000-0000-7000-8000-000000000a01", 0),
      version: 3,
    },
    {
      id: "01900000-0000-7000-8000-000000000a02",
      title: "Pembelian di atas Rp 5.000.000 memakai tiga penawaran",
      number: "009/SK/VII/2026",
      body: "Setiap pembelian di atas Rp 5.000.000 dilengkapi tiga penawaran harga.",
      startsOn: day(-150),
      state: "issued",
      issuedOn: day(-160),
      reason: "",
      receipts: receipts("01900000-0000-7000-8000-000000000a02", 9),
      version: 3,
    },
  ];
}

const finding = (id: string, rest: Partial<AuditFinding>): AuditFinding => ({
  id: `01900000-0000-7000-8000-000000000${id}`,
  title: "Kas tidak dihitung tiap hari",
  condition: "Dari 20 hari kerja, 6 hari tidak ada catatan hitung kas.",
  criterion: "Kas dihitung dua orang setiap sore.",
  cause: "Tidak ada pengganti saat bendahara tidak masuk.",
  effect: "Selisih baru diketahui beberapa hari kemudian.",
  recommendation: "Tunjuk satu petugas pengganti dan catat namanya.",
  weight: "high",
  dueOn: day(9),
  state: "sent",
  sentOn: day(-5),
  answer: "",
  reason: "",
  late: false,
  version: 2,
  ...rest,
});

function audits(): FoundationAudit[] {
  const replied = (one: AuditFinding): AuditFinding => {
    const answer = answers.get(one.id);
    return answer ? { ...one, answer, answeredOn: day(0), state: "answered", version: 3 } : one;
  };
  return schools()
    .slice(0, 2)
    .map((school, at) => ({
      id: `01900000-0000-7000-8000-000000000b0${at}`,
      schoolId: school.id,
      schoolName: school.name,
      subject: "Kas dan tabungan murid",
      checkedFrom: day(-180),
      checkedTo: day(-14),
      startsOn: day(-10),
      endsOn: day(-6),
      lead: "Hasan Basri",
      conclusion: "",
      findings: [
        replied(finding(`c${at}1`, {})),
        finding(`c${at}2`, {
          title: "Bukti pembelian belum lengkap",
          condition: "Tiga pembelian tidak punya nota.",
          criterion: "Setiap pembelian dilampiri nota.",
          cause: "",
          effect: "",
          recommendation: "Minta salinan nota ke toko.",
          weight: "low",
          state: "accepted",
          answer: "Salinan nota sudah disimpan di map kas.",
          answeredOn: day(-2),
          version: 4,
        }),
      ],
      version: 2,
    }));
}

const profile = (): FoundationProfile => ({
  deed: { number: "12", on: "2010-05-04" },
  decree: { number: "AHU-1234.AH.01.04.Tahun 2010", on: "2010-08-19" },
  taxNumber: "012345678901234",
  address: "Jalan Contoh No. 1, Cirebon",
  phone: "0231 123456",
  email: "kantor@example.test",
  website: "www.example.test",
  members: [
    { organ: "patrons", name: "Abdul Karim", position: "Ketua Pembina" },
    {
      organ: "management",
      name: "Hasan Basri",
      position: "Ketua",
      from: day(-1770),
      until: day(55),
    },
    {
      organ: "management",
      name: "Laila Nur",
      position: "Bendahara",
      from: day(-400),
      until: day(1425),
    },
    { organ: "supervisors", name: "Umar Said", position: "Pengawas", from: day(-400) },
  ],
  today: day(0),
  version: 2,
});

const base = "*/api/v1/consolidation";
const unitOf = (request: Request) => request.headers.get("X-Unit-ID") ?? "";
const ownPolicies = (unit: string) =>
  policies().map((one) =>
    Object.assign({}, one, { receipts: one.receipts.filter(({ school }) => school.id === unit) }),
  );
const ownAudits = (unit: string) => audits().filter(({ schoolId }) => schoolId === unit);

export const demoGovernanceHandlers = [
  http.get(`${base}/foundation/governance`, () =>
    HttpResponse.json({
      profile: profile(),
      policies: policies(),
      audits: audits(),
      today: day(0),
    }),
  ),
  http.get(`${base}/policies`, ({ request }) =>
    HttpResponse.json({
      items: ownPolicies(unitOf(request)),
      schools: [],
      office: false,
      today: day(0),
    }),
  ),
  http.post(`${base}/policies/:id/confirm`, ({ request, params }) => {
    const unit = unitOf(request);
    confirmed.add(`${String(params["id"])}${unit}`);
    return HttpResponse.json(ownPolicies(unit).find(({ id }) => id === params["id"]));
  }),
  http.get(`${base}/audits`, ({ request }) =>
    HttpResponse.json({
      items: ownAudits(unitOf(request)),
      schools: [],
      office: false,
      today: day(0),
    }),
  ),
  http.post(`${base}/findings/:id/answer`, async ({ request, params }) => {
    const { answer } = (await request.json()) as { answer: string };
    answers.set(String(params["id"]), answer);
    return HttpResponse.json(
      ownAudits(unitOf(request))
        .flatMap(({ findings }) => findings)
        .find(({ id }) => id === params["id"]),
    );
  }),
];
