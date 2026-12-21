import {
  listStaff,
  getStaff,
  createStaff,
  matchStaff,
  createStaffAssignment,
  updateStaffAssignment,
  endStaffAssignment,
} from "@cendekia/api-client/people";

import { allPages } from "~/api/all-pages";

import type { StaffRepository } from "../model/staff-repository";
const scope = (unit: string) => ({ headers: { "X-Unit-ID": unit } });
export const staffApi: StaffRepository = {
  async list(unit: string) {
    const rows = await allPages(async (cursor) => {
      const response = await listStaff({ cursor, limit: 100, includeEnded: true }, scope(unit));
      if (response.status !== 200) throw new Error("listStaff");
      return response.data;
    });
    return rows.map(({ id, fullName, positions }) => ({ id, fullName, positions }));
  },
  async history(unit: string, id: string) {
    const response = await getStaff(id, scope(unit));
    if (response.status !== 200) throw new Error("getStaff");
    return response.data.assignments;
  },
  async match(unit, body) {
    const response = await matchStaff(body, scope(unit));
    if (response.status !== 200) throw new Error("matchStaff");
    const { maskedName, matchToken } = response.data;
    return { maskedName, matchToken };
  },
  async write(unit, input, key) {
    const options = { headers: { ...scope(unit).headers, "Idempotency-Key": key } };
    if (input.kind === "create") await createStaff(input.body, options);
    else if (input.kind === "assign") await createStaffAssignment(input.body, options);
    else {
      const version = {
        headers: { ...options.headers, "If-Match": '"' + input.target.version + '"' },
      };
      if (input.kind === "end")
        await endStaffAssignment(input.target.id, { endsOn: input.endsOn }, version);
      else await updateStaffAssignment(input.target.id, { position: input.position }, version);
    }
  },
};
