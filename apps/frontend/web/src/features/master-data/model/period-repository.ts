import type {
  SchoolYear,
  Semester,
  GradeLevel,
  CreateSchoolYearRequest,
  CreateGradeLevelRequest,
  UpdateGradeLevelRequest,
  UpdateSchoolYearRequest,
  UpdateSemesterRequest,
} from "@cendekia/api-client/roster";

export type CalendarData = { years: SchoolYear[]; grades: GradeLevel[] };
export type Change =
  | { kind: "seed"; key: string }
  | { kind: "year"; body: CreateSchoolYearRequest; key: string }
  | { kind: "grade"; body: CreateGradeLevelRequest; key: string }
  | { kind: "editYear"; row: SchoolYear; body: UpdateSchoolYearRequest }
  | { kind: "semester"; row: Semester; body: UpdateSemesterRequest }
  | { kind: "editGrade"; row: GradeLevel; body: UpdateGradeLevelRequest }
  | { kind: "activate"; row: SchoolYear }
  | { kind: "archive"; row: GradeLevel };
export type PeriodRepository = {
  read: (unit: string, withGrades: boolean) => Promise<CalendarData>;
  save: (unit: string, change: Change) => Promise<void>;
};
