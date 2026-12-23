import { useCanAct, useReadPermission } from "./use-can-act";

/** What the user may do with guardians, on the guardians page and on a student's page. */
export function useGuardianAccess(route: string) {
  const match = useCanAct(route, "people.guardian.match");
  const create = useCanAct(route, "people.guardian.create");
  const link = useCanAct(route, "people.guardian_link.create");
  return {
    list: useReadPermission("people.guardian.list"),
    read: useReadPermission("people.guardian.read"),
    edit: useCanAct(route, "people.guardian.update"),
    add: match && create && link,
    change: useCanAct(route, "people.guardian_link.update"),
    end: useCanAct(route, "people.guardian_link.end"),
    setPin: useCanAct(route, "people.guardian.set_pin"),
    resetPin: useCanAct(route, "people.guardian.reset_pin"),
  };
}
