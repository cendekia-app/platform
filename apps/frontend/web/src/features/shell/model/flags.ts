/** A rollout flag key, `module.flow` (spec 0006 BR-006), such as `finance.teller_deposit`. */
export type FlagKey = `${string}.${string}`;

/** One row of `listUnitFlags`: the flag's effective value for the unit (spec 0006 FR-022). */
export type UnitFlag = { key: string; enabled: boolean };

/**
 * True when the flow behind `flag` is released for the unit. No flag means nothing to wait for; a flag the unit has no
 * value for stays off, so an unfinished flow never shows by accident.
 */
export function isReleased(flags: readonly UnitFlag[], flag: FlagKey | undefined): boolean {
  if (flag === undefined) return true;
  return flags.some((f) => f.key === flag && f.enabled);
}
