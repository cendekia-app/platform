/** What a person may do in the journal. Reading needs no entry: the page is not shown without it. */
export type JournalAccess = {
  /** Opens the books and keeps the accounts and funds. */
  setUp: boolean;
  record: boolean;
  close: boolean;
  reopen: boolean;
};

export type BudgetAccess = { setUp: boolean; plan: boolean; approve: boolean };

/** `ask` also opens the books; whether the unit is an office comes with its contributions. */
export type TransferAccess = { record: boolean; ask: boolean };
