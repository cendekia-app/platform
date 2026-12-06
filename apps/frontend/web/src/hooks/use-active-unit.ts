import { parseAsString, useQueryState } from "nuqs";

/**
 * The unit (TK, MI, MTs, ...) in use, kept in the URL (?unit=...) so a shared
 * link opens the same unit.
 */
export function useActiveUnit() {
  return useQueryState("unit", parseAsString);
}
