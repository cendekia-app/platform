// The app frame: navigation, and the unit in use passed to every API call.
export { AppShell } from "./components/app-shell";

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
