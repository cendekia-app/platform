/**
 * The custom properties declared in one top-level block of a stylesheet, such as `:root` or `.dark`, keyed by name
 * without the leading dashes. Values are trimmed and lower-cased so hex colours compare equal regardless of case.
 */
export function cssVariables(css: string, selector: string): Map<string, string> {
  const active = css.replace(/\/\*[\s\S]*?\*\//g, " ");
  const start = active.indexOf(`\n${selector} {`);
  if (start === -1) throw new Error(`no top-level "${selector}" block`);
  const body = active.slice(start, active.indexOf("\n}", start));
  const vars = new Map<string, string>();
  for (const [, name = "", value = ""] of body.matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)) {
    vars.set(name, value.trim().toLowerCase());
  }
  return vars;
}
