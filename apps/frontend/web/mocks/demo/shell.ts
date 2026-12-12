import { sections } from "~/features/shell/model/catalogue";
import type { UnitEntitlement } from "~/features/shell/model/entitlements";
import type { Access } from "~/features/shell/model/lenses";
import type { ShellRepository } from "~/features/shell/model/shell-repository";

import { familyNames, femaleNames } from "./names";
import type { DemoData } from "./seed";
import type { DemoStore } from "./store";

/**
 * The demo person: the foundation's administrator, who acts across every unit and may write on every page the
 * catalogue lists for staff. A synthetic name from the demo word lists.
 */
const person = `${femaleNames[0]} ${familyNames[0]}`;
const access: Access = {
  roles: ["operator"],
  readOnly: false,
  permissions: [...new Set(sections.flatMap((s) => s.features.map((f) => f.permission)))].map(
    (resource) => ({ key: `${resource}.create`, relation: "all" }),
  ),
};

/**
 * The entitlement rows of `units`, as `listUnitEntitlements` would answer for one unit; for the foundation overview
 * the modules any unit has. A module with no parts listed counts every part as bought.
 */
export function entitlementsOf(units: DemoData["units"]): UnitEntitlement[] {
  const parts = new Map<string, Set<string> | null>();
  for (const unit of units) {
    for (const [module, own] of Object.entries(unit.modules)) {
      const seen = parts.get(module);
      if (own.length === 0 || seen === null) parts.set(module, null);
      else parts.set(module, new Set([...(seen ?? []), ...own]));
    }
  }
  return [...parts].map(([module, bought]): UnitEntitlement =>
    bought ? { module, state: "active", parts: [...bought] } : { module, state: "active" },
  );
}

/** The shell's demo adapter: the tenant's foundation and units, and each unit's entitlements. */
export function createDemoShell(store: DemoStore): ShellRepository {
  return {
    getWorkspace: async () => {
      const data = store.read();
      return {
        foundation: data.foundation,
        units: data.units.map((u) => ({ id: u.id, name: u.name })),
        acrossUnits: true,
        person,
      };
    },
    getContext: async (unitId) => {
      const units = store.read().units.filter((u) => unitId === null || u.id === unitId);
      return { entitlements: entitlementsOf(units), flags: [], access };
    },
  };
}
