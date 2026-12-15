import type { Lens } from "./catalogue";
import { type Access, defaultLens } from "./lenses";

/**
 * The lens a page renders in: the one in the URL when the person has it on this page, otherwise the page's default,
 * so a shared link never opens a lens its reader lacks. Undefined when the person has no lens on the page.
 */
export function pageLens(
  requested: string | null,
  lenses: readonly Lens[],
  access: Access,
): Lens | undefined {
  const asked = lenses.find((lens) => lens === requested);
  return asked ?? defaultLens(lenses, access);
}
