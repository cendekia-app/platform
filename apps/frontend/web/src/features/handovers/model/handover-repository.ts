export const stages = ["with-teacher", "to-count", "mismatch", "posted"] as const;
export type Manual = { code: string; teacher: string; amount: number; savers: number };
export type Handover = Omit<Manual, "amount"> & {
  id: string;
  students: number;
  at: string;
  late?: boolean;
} & (
    | { status: "to-count"; result?: undefined }
    | { status: "with-teacher" | "posted"; result: { amount: number } }
    | {
        status: "mismatch" | "matched";
        result: { amount: number; counted: number; lines?: number[] };
      }
  );

export interface HandoverRepository {
  date: Date;
  list(): Handover[];
  compare(id: string, counted: number): Handover[];
  add(input: Manual): Handover[];
}
