import { useListClassGroups, useListGradeLevels } from "@cendekia/api-client/roster";
import { parseAsString, useQueryState } from "nuqs";
import { createContext, type ReactNode, use, useMemo } from "react";

import { ClassScopeContext } from "~/hooks";

import { findFeature, isClassScoped } from "../model/catalogue";
import { ALL_CLASSES, type ClassScope, classScope, type ScopeChild } from "../model/class-scope";
import { pageLens } from "../model/page-lens";
import { useReadPermission } from "./use-can-act";
import { useCurrentRoute } from "./use-current-route";
import { useShell } from "./use-shell";

export type UsedScope = ClassScope & { setSelected: (value: string) => void };

const idle: UsedScope = {
  ...classScope({
    lens: undefined,
    classGroups: [],
    gradeLevels: [],
    children: [],
    requested: null,
  }),
  setSelected: () => {},
};
const SelectorContext = createContext<UsedScope>(idle);

const noChildren: readonly ScopeChild[] = [];

/**
 * The class (`?kelas=`) or child (`?anak=`) the page in view is limited to; the page header draws the selector and
 * pages read `scope.selected` to filter. The class groups come from the roster API, which already limits a
 * homeroom teacher to the groups they lead (spec 0005 FR-007); in mock mode the mock layer answers.
 * TODO: a guardian's linked children have no endpoint yet, so Pribadi has no children and shows no selector.
 */
function useResolvedScope(): UsedScope {
  const { navigation, context } = useShell();
  const route = useCurrentRoute();
  const item = navigation
    ?.flatMap((s) => s.groups.flatMap((g) => g.items))
    .find((i) => i.route === route);
  const [lensParam] = useQueryState("lens", parseAsString);
  const [kelas, setKelas] = useQueryState("kelas", parseAsString);
  const [anak, setAnak] = useQueryState("anak", parseAsString);
  const lens = item && context ? pageLens(lensParam, item.lenses, context.access) : undefined;
  const feature = findFeature(route)?.feature;
  const classScopedPage = !!feature && isClassScoped(feature);
  // A subject teacher works on these pages but may not list the classes, so there is nothing to select from.
  const listsClasses = useReadPermission("roster.class_group.read");
  const wantsClasses = listsClasses && !!item && classScopedPage && !!lens && lens !== "pribadi";
  const groups = useListClassGroups({ limit: 200 }, { query: { enabled: wantsClasses } });
  const grades = useListGradeLevels({ limit: 200 }, { query: { enabled: wantsClasses } });
  const classGroups = groups.data?.status === 200 ? groups.data.data.items : undefined;
  const gradeLevels = grades.data?.status === 200 ? grades.data.data.items : undefined;
  const scope = useMemo(
    () =>
      classScope({
        lens: item && (wantsClasses || lens === "pribadi") ? lens : undefined,
        classGroups: classGroups ?? [],
        gradeLevels: gradeLevels ?? [],
        children: noChildren,
        requested: lens === "pribadi" ? anak : kelas,
      }),
    [item, wantsClasses, lens, classGroups, gradeLevels, anak, kelas],
  );
  const setSelected = (value: string) =>
    void (scope.kind === "child" ? setAnak(value) : setKelas(value));
  return { ...scope, setSelected };
}

/** Resolves the scope once for the page in view; the header selector and the page read the same value. Needs the shell and router. */
export function ClassScopeProvider({ children }: { children: ReactNode }) {
  const scope = useResolvedScope();
  const page = useMemo(
    () => ({
      chosen: scope.chosen,
      className: scope.className,
      classGroupId:
        scope.chosen && scope.kind === "class" && scope.selected !== ALL_CLASSES
          ? scope.selected
          : null,
      resolvedClassGroupId:
        scope.kind === "class" && scope.selected !== ALL_CLASSES ? scope.selected : null,
    }),
    [scope.chosen, scope.className, scope.kind, scope.selected],
  );
  return (
    <SelectorContext value={scope}>
      <ClassScopeContext value={page}>{children}</ClassScopeContext>
    </SelectorContext>
  );
}

/** The full scope, with its options and setter, for the header selector. */
export function useScopeSelector(): UsedScope {
  return use(SelectorContext);
}
