import type {
  Evaluation,
  EvaluationItemForm,
  EvaluationYearList,
  Grant,
  GrantItem,
  GrantList,
  GrantRecord,
  GrantRecordForm,
} from "@cendekia/api-client/quality";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

// A synthetic evaluation and grant to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/quality";
const today = formatIsoDate(new Date());
const year = Number(today.slice(0, 4));
const id = (tail: string) => `01900000-0000-7000-8000-000000${tail.padStart(6, "0")}`;

const topics: [component: string, texts: string[]][] = [
  [
    "Kinerja pendidik",
    [
      "Pendidik menyediakan dukungan sosial emosional bagi peserta didik dalam proses pembelajaran.",
      "Pendidik mengelola kelas untuk menciptakan suasana belajar yang aman, nyaman, dan mendukung tercapainya tujuan pembelajaran.",
      "Pendidik mengelola proses pembelajaran secara efektif dan bermakna.",
    ],
  ],
  [
    "Kepemimpinan kepala satuan pendidikan",
    [
      "Kepala satuan pendidikan menghadirkan layanan belajar yang partisipatif dan kolaboratif untuk tercapainya visi dan misi.",
      "Kepala satuan pendidikan mengembangkan kurikulum di tingkat satuan pendidikan yang selaras dengan kurikulum nasional.",
    ],
  ],
  [
    "Iklim lingkungan belajar",
    ["Satuan pendidikan memastikan keselamatan peserta didik, pendidik, dan tenaga kependidikan."],
  ],
];
const judgements = [3, 2, 0, 3, 0, 0];
const evaluation: Evaluation = {
  year,
  source: "Kepmendikbudristek 246/O/2024",
  version: 1,
  items: topics
    .flatMap(([component, texts]) => texts.map((text) => ({ component, text })))
    .map(({ component, text }, at) => ({
      component,
      text,
      number: at + 1,
      level: judgements[at] ?? 0,
      evidence: judgements[at] ? "Hasil supervisi kelas semester 1" : "",
      version: 1,
    })),
  improvements: [
    {
      id: id("e01"),
      year,
      item: 2,
      plan: "Guru saling mengamati kelas sebulan sekali",
      lead: "Wakil kepala bidang kurikulum",
      dueOn: `${year}-12-31`,
      version: 1,
    },
  ],
};
const years = (): EvaluationYearList => ({
  items: [
    {
      year,
      judged: evaluation.items.filter(({ level }) => level > 0).length,
      open: evaluation.improvements.length,
      done: 0,
    },
  ],
  total: evaluation.items.length,
  today,
});

const need = (
  tail: string,
  component: string,
  name: string,
  [quantity, unit, price, months]: [number, string, number, number],
): GrantItem => ({
  id: id(tail),
  component,
  name,
  books: component === "library",
  quantity,
  unit,
  price,
  firstMonth: 1,
  lastMonth: months,
  total: quantity * price * months,
  spent: 0,
  used: false,
});
const plan = [
  need("a01", "library", "Buku teks utama kelas 1 sampai 6", [240, "buku", 65_000, 1]),
  need("a02", "administration", "Kertas HVS A4", [10, "rim", 55_000, 12]),
  need("a03", "utilities", "Internet sekolah", [1, "bulan", 450_000, 12]),
  need("a04", "upkeep", "Pengecatan ruang kelas", [4, "ruang", 3_500_000, 1]),
  need("a05", "honor", "Honor guru kelas", [2, "orang", 1_500_000, 12]),
];
const records: Omit<GrantRecord, "balance">[] = [];
const write = (one: Partial<GrantRecord> & Pick<GrantRecord, "day" | "amount">) =>
  records.push({
    id: id(`c${String(records.length).padStart(2, "0")}`),
    stage: 0,
    cash: false,
    party: "",
    proof: "",
    reason: "",
    ...one,
  });
write({ day: `${year}-01-01`, amount: 72_000_000, stage: 1 });
write({
  day: `${year}-01-01`,
  amount: 15_600_000,
  itemId: id("a01"),
  party: "Toko Buku Sejahtera",
  proof: `001/BOS/${year}`,
});

const sum = (amounts: number[]) => amounts.reduce((all, one) => all + one, 0);
function grant(): Grant {
  const granted = 144_000_000;
  const spentOn = (item?: string) =>
    sum(records.filter(({ itemId }) => itemId === item).map(({ amount }) => amount));
  const items = plan.map((item) => {
    const spent = spentOn(item.id);
    return Object.assign({}, item, { spent, used: spent > 0 });
  });
  const limit = (use: "books" | "upkeep" | "honor", component: string, percent: number) => {
    const own = items.filter((item) => item.component === component);
    const planned = sum(own.map(({ total }) => total));
    const bound = (granted * percent) / 100;
    const atLeast = use === "books";
    return {
      use,
      atLeast,
      percent,
      bound,
      planned,
      spent: sum(own.map(({ spent }) => spent)),
      broken: atLeast ? planned < bound : planned > bound,
    };
  };
  const spent = sum(items.map((item) => item.spent));
  const received = spentOn();
  let balance = 0;
  return {
    id: id("b01"),
    title: "BOS Reguler",
    programme: "regular",
    year,
    stateSchool: false,
    granted,
    carried: 0,
    approved: true,
    metOn: `${year}-01-01`,
    reason: "",
    source: "Permendikdasmen 8 Tahun 2026",
    components: [
      ["library", "Perpustakaan dan buku", "Buku teks, buku nonteks, dan pojok baca"],
      ["administration", "Administrasi sekolah", "Alat tulis kantor dan fotokopi"],
      ["utilities", "Langganan daya dan jasa", "Listrik, air, telepon, dan internet"],
      ["upkeep", "Pemeliharaan sarana dan prasarana", "Pengecatan dan perbaikan"],
      ["honor", "Pembayaran honor", "Honor bulanan guru dan tendik yang memenuhi syarat"],
    ].map(([code = "", name = "", example = ""]) => ({ code, name, example })),
    items,
    limits: [
      limit("books", "library", 10),
      limit("upkeep", "upkeep", 20),
      limit("honor", "honor", 40),
    ],
    records: records.map((one) => {
      balance += one.itemId ? -one.amount : one.amount;
      return Object.assign({}, one, { balance });
    }),
    reports: [
      {
        stage: "half",
        dueOn: `${year}-07-31`,
        sentOn: `${year}-01-01`,
        cut: 0,
        lost: false,
        toSpend: 0,
      },
      { stage: "year", dueOn: `${year + 1}-01-31`, cut: 0, lost: false, toSpend: 0 },
    ],
    totals: {
      planned: sum(items.map(({ total }) => total)),
      received,
      spent,
      left: received - spent,
    },
    today,
    version: 1,
  };
}
const grants = (): GrantList => {
  const {
    components: _c,
    items: _i,
    limits: _l,
    records: _r,
    reason: _w,
    source: _s,
    ...rest
  } = grant();
  const { today: _t, metOn: _m, ...head } = rest;
  return { items: [head], programmes: [{ programme: "regular", title: "BOS Reguler" }], today };
};

export const demoQualityHandlers = [
  http.get(`${base}/evaluations`, () => HttpResponse.json(years())),
  http.get(`${base}/evaluations/:year`, ({ params }) =>
    HttpResponse.json(
      Number(params["year"]) === year
        ? evaluation
        : {
            ...evaluation,
            year: Number(params["year"]),
            improvements: [],
            items: evaluation.items.map((one) =>
              Object.assign({}, one, { level: 0, evidence: "" }),
            ),
          },
    ),
  ),
  http.put(`${base}/evaluations/:year/items/:number`, async ({ params, request }) => {
    const item = evaluation.items.find(({ number }) => number === Number(params["number"]));
    if (!item) return new HttpResponse(null, { status: 404 });
    Object.assign(item, (await request.json()) as EvaluationItemForm);
    item.version += 1;
    const { component: _component, text: _text, ...saved } = item;
    return HttpResponse.json(saved);
  }),
  http.get(`${base}/grants`, () => HttpResponse.json(grants())),
  http.get(`${base}/grants/:id`, () => HttpResponse.json(grant())),
  http.post(`${base}/grants/:id/records`, async ({ request }) => {
    write((await request.json()) as GrantRecordForm);
    return HttpResponse.json(grant(), { status: 201 });
  }),
];
