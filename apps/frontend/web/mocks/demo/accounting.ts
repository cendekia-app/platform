import type {
  AccountLedger,
  BookAccount,
  BookAccountLine,
  BookBudget,
  BookEntry,
  BookEntryList,
  Books,
  FinanceJournal,
  FinancialStatement,
  FinancialStatements,
} from "@cendekia/api-client/accounting";
import { http, HttpResponse } from "msw";

// Synthetic books to look around in mock mode. The server keeps the rules.
const base = "*/api/v1/accounting";
const today = "2026-12-14";

const account = (
  code: string,
  name: string,
  kind: BookAccount["kind"],
  line: BookAccountLine,
  locked = false,
): BookAccount => ({
  id: `demo-account-${code}`,
  code,
  name,
  kind,
  line,
  locked,
  fromFinance: locked || code === "1110" || code === "4110",
  archived: false,
  version: 1,
});
const accounts = [
  account("1110", "Kas biaya sekolah", "asset", "cash"),
  account("1130", "Kas kecil", "asset", "cash"),
  account("1140", "Bank BOS", "asset", "cash"),
  account("1150", "Kas tabungan murid", "asset", "cash", true),
  account("1210", "Piutang biaya sekolah", "asset", "receivable", true),
  account("1530", "Peralatan dan mebel", "asset", "fixed"),
  account("2110", "Utang usaha", "liability", "payable"),
  account("2310", "Tabungan murid", "liability", "savings", true),
  account("3110", "Saldo awal aset neto", "equity", "opening"),
  account("4110", "Uang sekolah", "income", "service"),
  account("4130", "Dana BOS", "income", "donation"),
  account("5110", "Gaji guru dan pegawai", "expense", "salaries"),
  account("5310", "Alat tulis dan perlengkapan", "expense", "administrative"),
  account("5320", "Listrik, air, dan internet", "expense", "administrative"),
];
const fund = (id: string, name: string, restricted: boolean) => ({
  id,
  name,
  restricted,
  general: !restricted,
  archived: false,
  version: 1,
});
const books: Books = {
  calendar: {
    firstMonth: 7,
    since: "2026-07-01",
    closedThrough: "2026-10-31",
    nextClose: "2026-11-30",
    reopenReason: "",
    version: 5,
  },
  accounts,
  funds: [fund("demo-fund-general", "Umum", false), fund("demo-fund-bos", "BOS", true)],
  today,
};

const entry = (
  number: string,
  day: string,
  memo: string,
  [to, from, amount]: [string, string, number],
  fundId = "demo-fund-general",
): BookEntry => ({
  id: `demo-entry-${number}`,
  number: `JU/2026/${number}`,
  day,
  memo,
  proof: `N-${number}`,
  opening: false,
  reason: "",
  lines: [
    { accountId: `demo-account-${to}`, fundId, amount },
    { accountId: `demo-account-${from}`, fundId, amount: -amount },
  ],
});
const entries: BookEntry[] = [
  entry("0041", "2026-12-12", "Kertas dan tinta printer", ["5310", "1130", 385_000]),
  entry("0040", "2026-12-10", "Buku perpustakaan", ["5310", "1140", 2_400_000], "demo-fund-bos"),
  entry("0039", "2026-12-05", "Listrik dan internet November", ["5320", "1110", 1_260_000]),
  entry("0038", "2026-12-01", "Honor guru November", ["5110", "1110", 18_500_000]),
];
const posted: FinanceJournal = {
  items: [
    {
      day: "2026-12-01",
      source: "finance.fee_invoice",
      lines: [
        { accountId: "demo-account-1210", fundId: "demo-fund-general", amount: 42_000_000 },
        { accountId: "demo-account-4110", fundId: "demo-fund-general", amount: -42_000_000 },
      ],
    },
    {
      day: "2026-12-07",
      source: "finance.fee_payment",
      lines: [
        { accountId: "demo-account-1110", fundId: "demo-fund-general", amount: 27_500_000 },
        { accountId: "demo-account-1210", fundId: "demo-fund-general", amount: -27_500_000 },
      ],
    },
  ],
};

const ends: Record<string, [start: number, end: number]> = {
  "1110": [21_300_000, 29_040_000],
  "1130": [1_200_000, 815_000],
  "1140": [36_000_000, 33_600_000],
  "1150": [8_450_000, 8_450_000],
  "1210": [9_000_000, 23_500_000],
  "1530": [64_000_000, 64_000_000],
  "2110": [3_500_000, 3_500_000],
  "2310": [8_450_000, 8_450_000],
  "3110": [88_000_000, 88_000_000],
  "4110": [168_000_000, 210_000_000],
  "4130": [60_000_000, 60_000_000],
  "5110": [156_000_000, 174_500_000],
  "5310": [21_600_000, 24_385_000],
  "5320": [10_400_000, 11_660_000],
};
const statement = (from: string, to: string): FinancialStatement => ({
  from,
  to,
  position: [
    { line: "cash", kind: "asset", amount: 71_905_000 },
    { line: "receivable", kind: "asset", amount: 23_500_000 },
    { line: "fixed", kind: "asset", amount: 64_000_000 },
    { line: "payable", kind: "liability", amount: 3_500_000 },
    { line: "savings", kind: "liability", amount: 8_450_000 },
  ],
  activities: [
    { line: "donation", kind: "income", free: 0, restricted: 60_000_000 },
    { line: "service", kind: "income", free: 210_000_000, restricted: 0 },
    { line: "salaries", kind: "expense", free: 174_500_000, restricted: 0 },
    { line: "administrative", kind: "expense", free: 36_045_000, restricted: 0 },
  ],
  netStart: { free: 88_000_000, restricted: 0 },
  netEnd: { free: 113_855_000, restricted: 33_600_000 },
  released: 26_400_000,
  adjusted: { free: 0, restricted: 0 },
  cashFlows: [
    { flow: "pupils", amount: 186_500_000 },
    { flow: "donors", amount: 60_000_000 },
    { flow: "staff", amount: -174_500_000 },
    { flow: "suppliers", amount: -36_045_000 },
    { flow: "savings", amount: 1_950_000 },
  ],
  cashStart: 34_000_000,
  cashEnd: 71_905_000,
  accounts: Object.entries(ends).map(([code, [start, end]]) => ({
    accountId: `demo-account-${code}`,
    start,
    end,
  })),
});

const budget = (year: number): BookBudget => ({
  year,
  from: `${year}-07-01`,
  to: `${year + 1}-06-30`,
  state: "draft",
  planned:
    year === 2026
      ? [
          { accountId: "demo-account-4110", amount: 504_000_000 },
          { accountId: "demo-account-4130", amount: 120_000_000 },
          { accountId: "demo-account-5110", amount: 440_000_000 },
          { accountId: "demo-account-5310", amount: 24_000_000 },
          { accountId: "demo-account-5320", amount: 30_000_000 },
        ]
      : [],
  actual:
    year === 2026
      ? ["4110", "4130", "5110", "5310", "5320"].map((code) => ({
          accountId: `demo-account-${code}`,
          amount: ends[code]?.[1] ?? 0,
        }))
      : [],
  version: 1,
});

/** The rows of an account in a month, from the entries and finance alike. */
function ledger(id: string, from: string, to: string): AccountLedger | undefined {
  const one = accounts.find((known) => known.id === id);
  if (!one) return undefined;
  const sign = one.kind === "asset" || one.kind === "expense" ? 1 : -1;
  const [start] = ends[one.code] ?? [0];
  let balance = start;
  const rows = [
    ...entries.map((own) => ({ ...own, entryId: own.id, source: "" })),
    ...posted.items.map((own) => ({ ...own, entryId: undefined, number: "", memo: "" })),
  ]
    .filter(({ day }) => day >= from && day <= to)
    .toSorted((a, b) => a.day.localeCompare(b.day))
    .flatMap(({ day, entryId, number, memo, source, lines }) =>
      lines
        .filter(({ accountId }) => accountId === id)
        .map(({ amount }) => {
          balance += sign * amount;
          return Object.assign(
            { day, number, memo, source, amount, balance },
            entryId && { entryId },
          );
        }),
    );
  return { account: one, from, to, start, end: balance, rows };
}

const periodOf = (request: Request) => {
  const { searchParams } = new URL(request.url);
  return { from: searchParams.get("from") ?? "", to: searchParams.get("to") ?? "" };
};

export const demoAccountingHandlers = [
  http.get(`${base}/books`, () => HttpResponse.json(books)),
  http.get(`${base}/entries`, ({ request }) => {
    const { from, to } = periodOf(request);
    return HttpResponse.json({
      items: entries.filter(({ day }) => day >= from && day <= to),
    } satisfies BookEntryList);
  }),
  http.get(`${base}/finance-entries`, ({ request }) => {
    const { from, to } = periodOf(request);
    return HttpResponse.json({
      items: posted.items.filter(({ day }) => day >= from && day <= to),
    } satisfies FinanceJournal);
  }),
  http.get(`${base}/accounts/:id/ledger`, ({ params, request }) => {
    const { from, to } = periodOf(request);
    const found = ledger(String(params.id), from, to);
    return found
      ? HttpResponse.json(found)
      : HttpResponse.json(
          { type: "https://cendekia.app/problems/not-found", title: "Data tidak ada", status: 404 },
          { status: 404 },
        );
  }),
  http.get(`${base}/statements`, ({ request }) => {
    const { from, to } = periodOf(request);
    return HttpResponse.json({ current: statement(from, to) } satisfies FinancialStatements);
  }),
  http.get(`${base}/budgets/:year`, ({ params }) => HttpResponse.json(budget(Number(params.year)))),
];
