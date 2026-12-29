/** The page a person left for help: its address for the way back, and the page of the menu it belongs to, if any. */
export type Origin = { href: string; page?: { route: string; name: string } };

/**
 * Reads the address a person came from. Only the menu page is ever sent on: a student's page counts as the list it was
 * opened from, so no number of a record leaves the browser.
 */
export function originOf(
  from: string | null,
  labelOf: (route: string) => (() => string) | undefined,
): Origin | undefined {
  // One slash: "//host" and "/\host" would lead to another site.
  if (!from || !/^\/(?![/\\])/.test(from)) return undefined;
  const path = (from.split(/[?#]/)[0] ?? "").toLowerCase().replace(/\/+$/, "");
  const parts = path.split("/");
  for (let length = parts.length; length > 0; length--) {
    const route = parts.slice(0, length).join("/") || "/";
    const label = labelOf(route);
    if (label && (route !== "/" || path === ""))
      return { href: from, page: { route, name: label() } };
  }
  return { href: from };
}
