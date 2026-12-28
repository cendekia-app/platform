import {
  approveBookBudget,
  closeBookMonth,
  createBookAccount,
  createBookFund,
  createJournalEntry,
  getBookBudget,
  getBookLedger,
  getBooks,
  getFinancialStatements,
  getFoundationStatements,
  listFinanceJournal,
  listJournalEntries,
  openBooks,
  reopenBookBudget,
  reopenBookMonth,
  reverseJournalEntry,
  updateBookAccount,
  updateBookBudget,
  updateBookFund,
  type AccountLedger,
  type BookAccountForm,
  type BookBudget,
  type BookEntry,
  type BookEntryForm,
  type BookEntryList,
  type BookFundChange,
  type BookFundForm,
  type Books,
  type BooksForm,
  type FinanceJournal,
  type FinancialStatements,
  type FoundationStatements,
  type PlannedAmount,
} from "@cendekia/api-client/accounting";

import { json, ok } from "~/api/desk-requests";
import type { Period } from "~/lib/period";

export type Ref = { id: string; version: number };

export const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});
/** A retry after a lost answer carries the same key, so nothing is recorded twice. */
export const once = (unit: string, key: string) => ({
  headers: { "X-Unit-ID": unit, "Idempotency-Key": key },
});

/** Everything under `all` depends on the entries, so one change refreshes it together. */
export const keys = {
  all: (unit: string) => ["accounting", unit],
  books: (unit: string) => ["accounting", unit, "books"],
  entries: (unit: string, month: string) => ["accounting", unit, "entries", month],
  finance: (unit: string, month: string) => ["accounting", unit, "finance", month],
  ledger: (unit: string, account: string, month: string) => [
    "accounting",
    unit,
    "ledger",
    account,
    month,
  ],
  statements: (unit: string, { from, to }: Period) => ["accounting", unit, "statements", from, to],
  budget: (unit: string, year: number) => ["accounting", unit, "budget", year],
  group: (foundation: string, { from, to }: Period) => [
    "accounting",
    "foundation",
    foundation,
    from,
    to,
  ],
};

export const booksApi = {
  books: (unit: string) => ok<Books>(getBooks(json(unit))),
  open: (unit: string, key: string, body: BooksForm) => ok<Books>(openBooks(body, once(unit, key))),
  close: (unit: string, version: number, through: string) =>
    ok<unknown>(closeBookMonth({ through }, at(unit, version))),
  reopen: (unit: string, version: number, reason: string) =>
    ok<unknown>(reopenBookMonth({ reason }, at(unit, version))),

  addAccount: (unit: string, key: string, body: BookAccountForm) =>
    ok<unknown>(createBookAccount(body, once(unit, key))),
  saveAccount: (unit: string, one: Ref, body: BookAccountForm) =>
    ok<unknown>(updateBookAccount(one.id, body, at(unit, one.version))),
  addFund: (unit: string, key: string, body: BookFundForm) =>
    ok<unknown>(createBookFund(body, once(unit, key))),
  saveFund: (unit: string, one: Ref, body: BookFundChange) =>
    ok<unknown>(updateBookFund(one.id, body, at(unit, one.version))),

  entries: (unit: string, period: Period, q: string, cursor?: string) =>
    ok<BookEntryList>(
      listJournalEntries(
        { ...period, limit: 50, ...(q ? { q } : {}), ...(cursor ? { cursor } : {}) },
        json(unit),
      ),
    ),
  record: (unit: string, key: string, body: BookEntryForm) =>
    ok<BookEntry>(createJournalEntry(body, once(unit, key))),
  cancel: (unit: string, key: string, id: string, reason: string) =>
    ok<BookEntry>(reverseJournalEntry(id, { reason }, once(unit, key))),
  finance: async (unit: string, period: Period) =>
    (await ok<FinanceJournal>(listFinanceJournal(period, json(unit)))).items,
  ledger: (unit: string, account: string, period: Period) =>
    ok<AccountLedger>(getBookLedger(account, period, json(unit))),
  statements: (unit: string, period: Period) =>
    ok<FinancialStatements>(getFinancialStatements(period, json(unit))),

  group: (foundation: string, period: Period) =>
    ok<FoundationStatements>(
      getFoundationStatements(period, { headers: { "X-Foundation-ID": foundation } }),
    ),

  budget: (unit: string, year: number) => ok<BookBudget>(getBookBudget(year, json(unit))),
  saveBudget: (unit: string, year: number, version: number, lines: PlannedAmount[]) =>
    ok<BookBudget>(updateBookBudget(year, { lines }, at(unit, version))),
  approveBudget: (unit: string, year: number, version: number) =>
    ok<BookBudget>(approveBookBudget(year, at(unit, version))),
  reopenBudget: (unit: string, year: number, version: number) =>
    ok<BookBudget>(reopenBookBudget(year, at(unit, version))),
};
