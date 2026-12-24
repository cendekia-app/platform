import { useCanAct, useIsReleased, useReadPermission } from "./use-can-act";

/** What the user may do with guardians, on the guardians page and on a student's page. */
export function useGuardianAccess(route: string) {
  const match = useCanAct(route, "people.guardian.match");
  const create = useCanAct(route, "people.guardian.create");
  const link = useCanAct(route, "people.guardian_link.create");
  const released = useIsReleased("access.family_portal");
  return {
    list: useReadPermission("people.guardian.list"),
    read: useReadPermission("people.guardian.read"),
    edit: useCanAct(route, "people.guardian.update"),
    add: match && create && link,
    change: useCanAct(route, "people.guardian_link.update"),
    end: useCanAct(route, "people.guardian_link.end"),
    setPin: useCanAct(route, "people.guardian.set_pin"),
    resetPin: useCanAct(route, "people.guardian.reset_pin"),
    portal: useReadPermission("auth.guardian_account_link.read") && released,
    invitePortal: useCanAct(route, "auth.guardian_pairing.confirm"),
    endPortal: useCanAct(route, "auth.guardian_account_link.revoke"),
    recordConsent: useReadPermission("privacy.consent.record"),
  };
}

/** What the user may do with the accounts of students (0038); undefined where there is nothing to look after. */
export function useStudentAccounts(route: string) {
  const read = useReadPermission("auth.student_account_link.read");
  const released = useIsReleased("access.student_accounts");
  const access = {
    invite: useCanAct(route, "auth.student_account_link.create"),
    end: useCanAct(route, "auth.student_account_link.revoke"),
    recordConsent: useReadPermission("privacy.consent.record"),
  };
  return read && released ? access : undefined;
}
