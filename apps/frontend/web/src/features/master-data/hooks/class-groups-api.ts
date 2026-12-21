import { listStaff } from "@cendekia/api-client/people";
import {
  assignHomeroomTeacher,
  createClassGroup,
  listClassGroups,
  listHomeroomAssignments,
  type CreateClassGroupRequest,
  type AssignHomeroomRequest,
} from "@cendekia/api-client/roster";

import { allPages } from "~/api/all-pages";

import { periodApi } from "./period-api";

const scope = (unit: string) => ({ headers: { "X-Unit-ID": unit } });
export type GroupWrite = (
  | { kind: "create"; body: CreateClassGroupRequest }
  | { kind: "assign"; id: string; body: AssignHomeroomRequest }
) & { key: string };

export const classGroupsApi = {
  async options(unit: string, withStaff: boolean) {
    const [calendar, staff] = await Promise.all([
      periodApi.read(unit, true),
      withStaff
        ? allPages(async (cursor) => {
            const result = await listStaff({ cursor, limit: 100, includeEnded: true }, scope(unit));
            if (result.status !== 200) throw new Error("listStaff");
            return result.data;
          })
        : [],
    ]);
    return { ...calendar, staff };
  },
  groups: (unit: string, schoolYearId: string) =>
    allPages(async (cursor) => {
      const result = await listClassGroups({ schoolYearId, cursor, limit: 100 }, scope(unit));
      if (result.status !== 200) throw new Error("listClassGroups");
      return result.data;
    }),
  history: (unit: string, id: string) =>
    allPages(async (cursor) => {
      const result = await listHomeroomAssignments(id, { cursor, limit: 100 }, scope(unit));
      if (result.status !== 200) throw new Error("listHomeroomAssignments");
      return result.data;
    }),
  async write(unit: string, input: GroupWrite) {
    const options = { headers: { ...scope(unit).headers, "Idempotency-Key": input.key } };
    if (input.kind === "create") await createClassGroup(input.body, options);
    else await assignHomeroomTeacher(input.id, input.body, options);
  },
};
