import type {
  CollectiveDeposit,
  DepositSuggestion,
  Receipt,
  ReceiptList,
} from "@cendekia/api-client/finance";

/** A student the desk can take a deposit for. */
export type DeskStudent = Pick<
  DepositSuggestion,
  "accountId" | "accountStatus" | "studentName" | "suggestedAmount" | "depositedTodayAmount"
>;

/** What the desk needs to record one deposit: the account, the amount and, when a card was scanned, the card's UUID. */
export type TellerDepositInput = { accountId: string; amount: number; cardId?: string };

/** The account a scanned card belongs to, with the card's own UUID and whether it is blocked. */
type ScannedCard = {
  accountId: string;
  studentName: string;
  cardId: string;
  blocked: boolean;
  /** The usual amount and what the student already deposited today, when the server has them. */
  suggestedAmount?: number;
  depositedTodayAmount?: number;
};

/**
 * The teller desk's repository port for the live deposit: who can be served and recording the deposit. The
 * composition root plugs in the API adapter; the demo desk (`useDesk`) stays separate until the desk's reads exist.
 */
export interface TellerDepositRepository {
  mine(unit: string | null, filter: { cursor?: string; depositId?: string }): Promise<ReceiptList>;
  receipt(row: Receipt, unit: string | null): Promise<Receipt>;
  print(depositId: string, unit: string | null): Promise<Blob>;
  /** One class's students with an account, or null when the source cannot list them yet (not the same as none). */
  listStudents(unitId: string | null, classGroupId: string): Promise<DeskStudent[] | null>;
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
