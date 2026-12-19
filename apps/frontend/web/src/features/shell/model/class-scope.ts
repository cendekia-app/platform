import { m } from "@cendekia/i18n/messages";

import type { Lens } from "./catalogue";

/** The value of the "Semua kelas" option; no class group id looks like it, so it never collides with one. */
export const ALL_CLASSES = "all";

export type ScopeClassGroup = { id: string; name: string; gradeLevelId: string };
export type ScopeGradeLevel = { id: string; name: string; position: number };
export type ScopeChild = { id: string; name: string };

type ScopeOption = {
  value: string;
  label: string;
  /** The grade level a class group belongs to, shown beside it. */
  group?: string;
  /** The class group's own name ("7A"), for filtering records that carry the name; absent on "Semua kelas" and children. */
  name?: string;
};

/** What a page reads: the choices, the one in force, whether to draw a selector and the scope line otherwise. */
export type ClassScope = {
  kind: "class" | "child" | "none";
  options: ScopeOption[];
  /** The option value in force; null when there is nothing to choose from. */
  selected: string | null;
  showSelector: boolean;
  /** True when the URL named an option on this page; pages narrow their data only then (see `className`). */
  chosen: boolean;
  /**
   * The name ("7A") of the class group in force; null for "Semua kelas", a child or nothing. A page narrows its records
   * by it only when `chosen`: until then the API's own relation filter is the scope (a homeroom teacher gets just
   * their groups), and the first group is only what the selector shows.
   */
  className: string | null;
  /** "Kelas 7A" or the child's name, for a list limited to one class or child (spec 0005 UX-004). */
  label: string | null;
};

const none: ClassScope = {
  kind: "none",
  options: [],
  selected: null,
  showSelector: false,
  chosen: false,
  className: null,
  label: null,
};

/**
 * The class or child a page is limited to. The URL value is only a request: one that is not among the options (an
 * unknown or foreign id) falls back to the default, because the API enforces the relation and the URL is not trusted
 * for scope.
 *
 * - Kelas: the class groups the caller leads (the API already filters them); one means a label, several a selector
 *   that opens on the first, with no combined view.
 * - Kelola and Pantau: "Semua kelas" first, then every class group by grade level; it opens on "Semua kelas".
 * - Pribadi: the linked children; one means a label, several a selector that opens on the first.
 */
export function classScope(input: {
  lens: Lens | undefined;
  classGroups: readonly ScopeClassGroup[];
  gradeLevels: readonly ScopeGradeLevel[];
  children: readonly ScopeChild[];
  /** `?kelas=` for the class lenses, `?anak=` for Pribadi. */
  requested: string | null;
}): ClassScope {
  const { lens, requested } = input;
  if (lens === "pribadi") {
    const options = input.children.map((c) => ({ value: c.id, label: c.name }));
    return choose("child", options, requested, input.children.length > 1);
  }
  if (lens !== "kelas" && lens !== "kelola" && lens !== "pantau") return none;

  const grades = new Map(input.gradeLevels.map((g) => [g.id, g]));
  const position = (g: ScopeClassGroup) => grades.get(g.gradeLevelId)?.position ?? Infinity;
  const groups = input.classGroups
    .toSorted((a, b) => position(a) - position(b) || a.name.localeCompare(b.name, "id"))
    .map((g) => ({
      value: g.id,
      label: m.shell_scope_class({ name: g.name }),
      group: grades.get(g.gradeLevelId)?.name,
      name: g.name,
    }));
  if (lens === "kelas") return choose("class", groups, requested, groups.length > 1);
  if (groups.length === 0) return none;
  const all = { value: ALL_CLASSES, label: m.shell_scope_all_classes() };
  return choose("class", [all, ...groups], requested, true);
}

function choose(
  kind: "class" | "child",
  options: ScopeOption[],
  requested: string | null,
  several: boolean,
): ClassScope {
  const first = options[0];
  if (!first) return none;
  const asked = options.find((o) => o.value === requested);
  const selected = asked ?? first;
  return {
    kind,
    options,
    selected: selected.value,
    showSelector: several,
    chosen: !!asked,
    className: selected.name ?? null,
    label: selected.label,
  };
}
