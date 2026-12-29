import {
  addBookCopies,
  createBook,
  findBorrower,
  getBook,
  getLendingRules,
  importBooks,
  lendBook,
  listBooks,
  listLibraryPeople,
  listLoans,
  renewLoan,
  returnBook,
  saveLendingRules,
  updateBook,
  updateBookCopy,
  type BorrowerLookup,
  type LendingRules,
  type LendingRulesForm,
  type LibraryAccount,
  type LibraryBook,
  type LibraryBookForm,
  type LibraryBookPage,
  type LibraryCopiesForm,
  type LibraryCopyState,
  type LibraryImport,
  type LibraryLoan,
  type LibraryLoanForm,
  type LibraryLoanPage,
  type LibraryPeople,
  type ListLoansParams,
  type NewLibraryBook,
} from "@cendekia/api-client/library";

import { json, ok } from "~/api/desk-requests";
import { atVersion, idempotent } from "~/api/unit-requests";

type Ref = { id: string; version: number };

const after = (cursor: string | undefined) => (cursor ? { cursor } : {});

/** Which loans to list. */
export type LoanFilter = Pick<ListLoansParams, "late" | "classId" | "staff">;

export const keys = {
  books: (unit: string) => ["library", unit, "books"],
  book: (unit: string, id: string) => ["library", unit, "book", id],
  loans: (unit: string) => ["library", unit, "loans"],
  people: (unit: string, classId = "") => ["library", unit, "people", classId],
  rules: (unit: string) => ["library", unit, "rules"],
};

export const libraryApi = {
  books: (unit: string, q: string, cursor?: string) =>
    ok<LibraryBookPage>(
      listBooks({ limit: 50, ...(q ? { q } : {}), ...after(cursor) }, json(unit)),
    ),
  book: (unit: string, id: string) => ok<LibraryBook>(getBook(id, json(unit))),
  addBook: (unit: string, key: string, body: NewLibraryBook) =>
    ok<LibraryBook>(createBook(body, idempotent(unit, key))),
  saveBook: (unit: string, one: Ref, body: LibraryBookForm) =>
    ok<LibraryBook>(updateBook(one.id, body, atVersion(unit, one.version))),
  addCopies: (unit: string, one: Ref, body: LibraryCopiesForm) =>
    ok<LibraryBook>(addBookCopies(one.id, body, atVersion(unit, one.version))),
  saveCopy: (unit: string, copy: Ref, state: LibraryCopyState["state"]) =>
    ok<LibraryBook>(updateBookCopy(copy.id, { state }, atVersion(unit, copy.version))),
  importBooks: (unit: string, rows: NewLibraryBook[]) =>
    ok<LibraryImport>(importBooks({ rows }, json(unit))),

  rules: (unit: string) => ok<LendingRules>(getLendingRules(json(unit))),
  saveRules: (unit: string, version: number, body: LendingRulesForm) =>
    ok<LendingRules>(saveLendingRules(body, atVersion(unit, version))),

  /** The classes and the staff, and the pupils of one class. */
  people: (unit: string, classId?: string) =>
    ok<LibraryPeople>(listLibraryPeople(classId ? { classId } : {}, json(unit))),
  account: (unit: string, who: BorrowerLookup) => ok<LibraryAccount>(findBorrower(who, json(unit))),
  loans: (unit: string, filter: LoanFilter, cursor?: string) =>
    ok<LibraryLoanPage>(listLoans({ limit: 50, ...filter, ...after(cursor) }, json(unit))),
  lend: (unit: string, key: string, body: LibraryLoanForm) =>
    ok<LibraryAccount>(lendBook(body, idempotent(unit, key))),
  takeBack: (unit: string, code: string) => ok<LibraryLoan>(returnBook({ code }, json(unit))),
  renew: (unit: string, loan: Ref) =>
    ok<LibraryLoan>(renewLoan(loan.id, atVersion(unit, loan.version))),
};
