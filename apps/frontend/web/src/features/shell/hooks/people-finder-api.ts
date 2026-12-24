import { listGuardians, listStaff, listStudents } from "@cendekia/api-client/people";

import type { PeopleFinder, PersonKind } from "../model/people-finder";

type Find = (
  query: { q: string; limit: number },
  options: { headers: Record<string, string> },
) => ReturnType<PeopleFinder["find"]>;

/** The owning module checks who may read what; each source only shapes its answer. */
const sources: Record<PersonKind, Find> = {
  async student(query, options) {
    const result = await listStudents(query, options);
    if (result.status !== 200) throw new Error("listStudents");
    return result.data.items.map(({ id, fullName, nis }) => ({ id, name: fullName, note: nis }));
  },
  async guardian(query, options) {
    const result = await listGuardians(query, options);
    if (result.status !== 200) throw new Error("listGuardians");
    return result.data.items.map(({ id, fullName }) => ({ id, name: fullName }));
  },
  async staff(query, options) {
    const result = await listStaff(query, options);
    if (result.status !== 200) throw new Error("listStaff");
    return result.data.items.map(({ id, fullName }) => ({ id, name: fullName }));
  },
};

export const peopleFinderApi: PeopleFinder = {
  find: (unit, kind, term) =>
    sources[kind]({ q: term, limit: 5 }, { headers: { "X-Unit-ID": unit } }),
};
