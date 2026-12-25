import type { Reader } from "~/features/governance";
import { useScopeFoundation, useScopeUnit } from "~/features/shell";

/** Whose governance records the page shows: the unit in view, or the whole foundation for the board. */
export function useReader(): Reader | undefined {
  const unit = useScopeUnit();
  const foundation = useScopeFoundation();
  if (unit) return { unit };
  return foundation ? { foundation } : undefined;
}
