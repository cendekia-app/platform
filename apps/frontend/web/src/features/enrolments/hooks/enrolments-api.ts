import { listStudents } from "@cendekia/api-client/people";
import {
  enrolStudent,
  listClassGroups,
  listEnrolments,
  listSchoolYears,
  moveEnrolment,
  type Enrolment,
  type EnrolStudentRequest,
  type ListEnrolmentsParams,
  type MoveEnrolmentRequest,
} from "@cendekia/api-client/roster";

import { allPages } from "~/api/all-pages";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
export const api = {
  terms: (unit: string) =>
    allPages(async (cursor) => {
      const result = await listSchoolYears({ cursor, limit: 100 }, scope(unit));
      if (result.status !== 200) throw new Error("listSchoolYears");
      return result.data;
    }),
  groups: (unit: string, schoolYearId: string) =>
    allPages(async (cursor) => {
      const result = await listClassGroups(
        { schoolYearId, cursor, limit: 100, includeArchived: true },
        scope(unit),
      );
      if (result.status !== 200) throw new Error("listClassGroups");
      return result.data;
    }),
  async list(unit: string, params: ListEnrolmentsParams) {
    const result = await listEnrolments({ ...params, limit: 25 }, scope(unit));
    if (result.status !== 200) throw new Error("listEnrolments");
    return result.data;
  },
  async students(unit: string, q: string, cursor?: string) {
    const result = await listStudents({ q, cursor, status: "active", limit: 10 }, scope(unit));
    if (result.status !== 200) throw new Error("listStudents");
    return result.data;
  },
  async move(unit: string, row: Enrolment, body: MoveEnrolmentRequest) {
    await moveEnrolment(row.id, body, {
      headers: { "X-Unit-ID": unit, "If-Match": '"' + row.version + '"' },
    });
  },
  async create(unit: string, body: EnrolStudentRequest, key: string) {
    await enrolStudent(body, { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } });
  },
};
