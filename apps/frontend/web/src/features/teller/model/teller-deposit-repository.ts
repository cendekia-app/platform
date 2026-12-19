import type { CollectiveDeposit, DepositSuggestion } from "@cendekia/api-client/finance";

/** A student the desk can take a deposit for. */
export type DeskStudent = Pick<
  DepositSuggestion,
  "accountId" | "accountStatus" | "studentName" | "suggestedAmount" | "depositedTodayAmount"
>;

/** What the desk needs to record one deposit: the account, the amount and, when a card was scanned, its code. */
export type TellerDepositInput = { accountId: string; amount: number; cardCode?: string };

/**
 * The teller desk's repository port for the live deposit: who can be served and recording the deposit. The
 * composition root plugs in the API adapter; the demo desk (`useDesk`) stays separate until the desk's reads exist.
 */
export interface TellerDepositRepository {
  /** The unit's students with an account, or null when the source cannot list them yet (not the same as none). */
  listStudents(unitId: string | null): Promise<DeskStudent[] | null>;
  /** Records one deposit; the answer carries its receipt. */
  deposit(input: TellerDepositInput, unitId: string | null): Promise<CollectiveDeposit>;
}
