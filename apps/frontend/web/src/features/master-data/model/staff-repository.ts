import type {
  StaffSummary,
  StaffMatch,
  CreateStaffRequest,
  CreateStaffAssignmentRequest,
  StaffMatchRequest,
  StaffAssignment,
  FirstAssignmentPosition,
} from "@cendekia/api-client/people";
export type StaffWrite =
  | { kind: "create"; body: CreateStaffRequest }
  | { kind: "assign"; body: CreateStaffAssignmentRequest }
  | { kind: "change"; target: StaffAssignment; position: FirstAssignmentPosition }
  | { kind: "end"; target: StaffAssignment; endsOn: string };

export interface StaffRepository {
  list(unit: string): Promise<Pick<StaffSummary, "id" | "fullName" | "positions">[]>;
  history(unit: string, id: string): Promise<StaffAssignment[]>;
  match(
    unit: string,
    body: StaffMatchRequest,
  ): Promise<Pick<StaffMatch, "maskedName" | "matchToken">>;
  write(unit: string, input: StaffWrite, key: string): Promise<void>;
}
