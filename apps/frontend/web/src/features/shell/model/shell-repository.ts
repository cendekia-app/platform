import type { NavigationContext } from "./navigation";

/** A unit (lembaga) the person may open. */
export type WorkspaceUnit = { id: string; name: string };

/**
 * Where the person may work (spec 0004): the yayasan, the units they may open, and whether they act for the whole
 * foundation (a foundation administrator or superadmin), which lets them switch between the overview and each unit.
 */
export type Workspace = {
  foundation: string | null;
  units: readonly WorkspaceUnit[];
  acrossUnits: boolean;
  /** The signed-in person's name, or null when it is not known. */
  person: string | null;
};

/**
 * The shell's repository port (spec 0031 BR-003): where the person may work and, for one unit or the foundation
 * overview (null), what the navigation reads (`listUnitEntitlements`, `listUnitFlags`, `getMyAccess`).
 */
export interface ShellRepository {
  getWorkspace(): Promise<Workspace>;
  getContext(unitId: string | null): Promise<NavigationContext>;
}
