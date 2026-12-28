import { parseAsString, useQueryState } from "nuqs";

/**
 * The unit (TK, MI, MTs, ...) in use, kept in the URL (?unit=...) so a shared
 * link opens the same unit.
 */
export function useUnitParameter() {
  return useQueryState("unit", parseAsString);
}

export function useActiveUnit() {
  const [value, set] = useUnitParameter();
  return [value === "overview" ? null : value, set] as const;
}
