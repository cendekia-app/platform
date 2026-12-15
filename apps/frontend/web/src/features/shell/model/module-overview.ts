import { type SystemKey, sections, systems } from "./catalogue";
import { isEntitled, type UnitEntitlement } from "./entitlements";

/** Where a system stands for the unit: in use, on trial for the foundation, or not bought. */
export type ModuleStanding = "active" | "trial" | "off";

/**
 * Every catalogue system with its standing, for the "Lihat modul" dialog: on trial when it is the foundation's trial
 * system, active when the unit may use any of its modules, otherwise off. Order follows the rail.
 */
export function moduleOverview(
  entitlements: readonly UnitEntitlement[],
  trial: SystemKey | null,
): { key: SystemKey; standing: ModuleStanding }[] {
  return systems.map(({ key }) => {
    if (key === trial) return { key, standing: "trial" };
    const bought = sections.some((s) => s.system === key && isEntitled(entitlements, s));
    return { key, standing: bought ? "active" : "off" };
  });
}
