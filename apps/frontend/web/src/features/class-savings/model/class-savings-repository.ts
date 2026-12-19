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
  /** The assigned class only. Null until a source can provide a scoped snapshot. */
  snapshot(unitId: string): ClassSavings | null;
}
export type ClassPageProps = { data: ClassSavings; canExport: boolean };
