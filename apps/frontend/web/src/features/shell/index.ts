// The app frame: rail, sidebar, header with the workspace scope and the lens, and the unit passed to every API call.
export { AppShell } from "./components/app-shell";
export { PhoneClassScope } from "./components/class-scope-select";
export { pageLabel } from "./model/page-label";
export { shellApi, authenticatedShell } from "./hooks/shell-api";
export { peopleFinderApi } from "./hooks/people-finder-api";
export { useAccountIdentity } from "./hooks/use-account-identity";
export {
  useBoardFoundation,
  useScopeFoundation,
  useScopeUnit,
  usePrincipalUnit,
  useDataReports,
  useCanAct,
  useCanDecide,
  useCanWrite,
  useIsOffered,
  useIsReleased,
  useLeadsClass,
  usePageAccess,
  useReadPermission,
} from "./hooks/use-can-act";
export { useHomeContext } from "./hooks/use-home-context";
export { shellQueryKey } from "./hooks/use-shell";
export type { PeopleFinder } from "./model/people-finder";
export type { ShellRepository } from "./model/shell-repository";

// The module catalogue and the rules that read it: what a unit may use and which lens a person has on each page.
export { findFeature, lensLabel, type Lens } from "./model/catalogue";
export {
  isEntitled,
  keepEntitled,
  moduleState,
  type ModuleRef,
  type UnitEntitlement,
} from "./model/entitlements";
export type { UnitFlag } from "./model/flags";
export { type Access, canAct, defaultLens, lensesFor } from "./model/lenses";
export {
  type NavGroup,
  navigationFor,
  type NavigationContext,
  type NavItem,
  type NavSystem,
} from "./model/navigation";
export { ALL_CLASSES } from "./model/class-scope";
export { useCustodyAccess } from "./hooks/use-custody-access";
export { useGuardianAccess, useStudentAccounts } from "./hooks/use-guardian-access";

export { DeliveryPage } from "./components/delivery-page";
export { InboxPage } from "./components/notifications";
