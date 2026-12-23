import type { CollectiveDeposit, ReceiptList } from "@cendekia/api-client/finance";

/** A student the desk can take a deposit for. */
export type DeskStudent = {
  accountId: string;
  studentName: string;
  /** Null when the roster does not say, or this role may not read it. */
  className: string | null;
  status: "active" | "frozen" | "closed";
  /** Whole rupiah already counted by the treasurer. */
  balance: number;
  /** Cash recorded but not counted yet; absent while the server withholds it. */
  pendingAmount?: number;
};

/** What the desk needs to record one deposit: the account, the amount and, when a card was scanned, the card's UUID. */
export type TellerDepositInput = { accountId: string; amount: number; cardId?: string };

/** The account a scanned card belongs to, with the card's own UUID and whether it is blocked. */
export type ScannedCard = Omit<DeskStudent, "className"> & { cardId: string; blocked: boolean };

/** What the student usually deposits, when there is a pattern, and already deposited today. */
export type UsualDeposit = { suggestedAmount?: number; depositedTodayAmount: number };

/**
 * The teller desk's repository port for the live deposit: who can be served, recording the deposit and its receipts.
 * The composition root plugs in the API adapter; the demo desk (`useDesk`) stays separate.
 */
export interface TellerDepositRepository {
  /** The signed-in person's own receipts, newest first. */
  mine(unit: string | null, filter: { cursor?: string }): Promise<ReceiptList>;
  print(depositId: string, unit: string | null): Promise<Blob>;
  /** Every student of the unit with a savings account. */
  students(unit: string): Promise<DeskStudent[]>;
  usual(accountId: string, unit: string | null): Promise<UsualDeposit | null>;
  /** The account and card behind a printed card code, or null when no card has that code. */
  scanCard(code: string, unitId: string | null): Promise<ScannedCard | null>;
  /**
   * Records one deposit; the answer carries its receipt. A retry of the same submission passes the same
   * `idempotencyKey`, so it never records twice.
   */
  deposit(
    input: TellerDepositInput,
    idempotencyKey: string,
    unitId: string | null,
  ): Promise<CollectiveDeposit>;
}
