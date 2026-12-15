import { parseAsString, useQueryState } from "nuqs";

import { findFeature } from "../model/catalogue";
import { moduleState } from "../model/entitlements";
import { canAct, lensesFor } from "../model/lenses";
import { pageLens } from "../model/page-lens";
import { useShell } from "./use-shell";

/**
 * True when the page at `route` may show the write action behind `permission` (a full key, `finance.deposit.create`)
 * in the lens in view (spec 0006 UX-002, spec 0031 FR-007).
 * False until the scope's context loads, so a write action never flashes for a reader.
 */
export function useCanAct(route: string, permission: string): boolean {
  const { context } = useShell();
  const [requested] = useQueryState("lens", parseAsString);
  const found = findFeature(route);
  if (!context || !found) return false;
  const { section, feature } = found;
  const lens = pageLens(requested, lensesFor(feature, context.access), context.access);
  if (!lens) return false;
  return canAct(permission, lens, {
    access: context.access,
    state: moduleState(context.entitlements, section),
  });
}

/** Entitlement of the current feature, absent until its workspace context is resolved. */
export function useFeatureEntitlementState(route: string) {
  const { context } = useShell();
  const feature = findFeature(route);
  return context && feature ? moduleState(context.entitlements, feature.section) : undefined;
}
