import { m } from "@cendekia/i18n/messages";
import { useQueries } from "@tanstack/react-query";

import { usePrivateList } from "~/components/directory/use-private-list";
import type { PagePath } from "~/lib/page-path";
import { useRepositories } from "~/providers/repositories";

import type { PersonKind } from "../model/people-finder";
import { useReadPermission, useScopeUnit } from "./use-can-act";
import { shellQueryKey, useShell } from "./use-shell";

const peoplePages = {
  student: { heading: m.nav_students, route: "/people-data/students" },
  guardian: { heading: m.nav_guardians, route: "/people-data/guardians" },
  staff: { heading: m.nav_staff, route: "/people-data/staff" },
} satisfies Record<PersonKind, { heading: () => string; route: PagePath }>;

/** The people of the open unit this person may look up, on the pages their menu lists. The name typed stays private. */
export function usePeopleSearch() {
  const { navigation } = useShell();
  const { people } = useRepositories();
  const unit = useScopeUnit();
  const list = usePrivateList();
  const reads = {
    student: useReadPermission("people.student.read"),
    guardian: useReadPermission("people.guardian.read"),
    staff: useReadPermission("people.staff.read"),
  };
  const listed = new Set(
    navigation?.flatMap(({ groups }) => groups.flatMap(({ items }) => items.map((i) => i.route))),
  );
  const kinds = (["student", "guardian", "staff"] as const).filter(
    (kind) => reads[kind] && listed.has(peoplePages[kind].route),
  );
  const asks = !!unit && !!people && list.term !== "";
  const results = useQueries({
    queries: kinds.map((kind) => ({
      queryKey: [...shellQueryKey, "people", unit, kind, list.token],
      queryFn: () => people!.find(unit!, kind, list.term),
      enabled: asks,
      gcTime: 0,
    })),
  });
  return {
    search: list.type,
    busy: asks && results.some(({ isPending }) => isPending),
    failed: asks && results.some(({ isError }) => isError),
    groups: kinds.flatMap((kind, at) => {
      const items = results[at]?.data ?? [];
      return asks && items.length ? [{ kind, ...peoplePages[kind], items }] : [];
    }),
  };
}
