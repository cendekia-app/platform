import type { CollectiveDeposit, DepositList, Receipt } from "@cendekia/api-client/finance";
type StudentBalance = {
  nis: string;
  name: string;
  amount: number;
  usual: number;
  balance: number;
  weeks: number[];
  monthDeposits: number;
  usage: { week: number; month: number };
};
export type Handover = {
  id: string;
  date: string;
  at: string;
  amount: number;
  savers: number;
  posted: boolean;
  difference: number;
};
export type ClassSavings = {
  unitName: string;
  group: string;
  students: StudentBalance[];
  history: [Handover, ...Handover[]];
};
export interface ClassSavingsRepository {
  /**
   * One class: the one named, or the first the caller may see. Null until a source can provide a scoped snapshot.
   * TODO: the API takes no class filter yet; the demo adapter selects by `className`.
   */
  snapshot(unitId: string, className?: string | null): ClassSavings | null;
}
export type ClassPageProps = { data: ClassSavings; canExport: boolean; canDeposit?: boolean };

export interface DepositHistoryRepository {
  list(unit: string, group: string, cursor: string): Promise<DepositList>;
  detail(unit: string, row: CollectiveDeposit): Promise<CollectiveDeposit>;
  receipt(unit: string, id: string): Promise<Receipt>;
}
