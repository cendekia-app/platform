/**
 * True when a query holds the data of `unit` (or of the foundation overview, null): its key names that unit, as every
 * unit-scoped key does (`["savings", "accounts", unit]`). The workspace query names no unit, so it is never held.
 */
export function heldByUnit(queryKey: readonly unknown[], unit: string | null): boolean {
  return queryKey.includes(unit);
}
