import { configureApi } from "@cendekia/api-client";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type RegisteredRouter, useRouter } from "@tanstack/react-router";
import { createContext, type ReactNode, use, useCallback, useEffect, useMemo } from "react";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { navigationFor } from "../model/navigation";
import { keepRouted } from "../model/routed-navigation";
import { heldByUnit } from "../model/unit-queries";
import { scopeOf, unitOf } from "../model/workspace-scope";
import { useTheme } from "./use-theme";

/** A path the router has a page for. */
export type ShellRoute = keyof RegisteredRouter["routesByPath"];

/** Every query the shell owns; invalidating it reloads the workspace and the navigation. */
export const shellQueryKey = ["shell"] as const;

function useShellState() {
  const { shell } = useRepositories();
  const router = useRouter();
  const queryClient = useQueryClient();
  const theme = useTheme();
  const [unitParam, setUnitParam] = useActiveUnit();

  const workspace = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
  });
  const scope = useMemo(
    () => (workspace.data ? scopeOf(workspace.data, unitParam) : null),
    [workspace.data, unitParam],
  );
  // Without a scope (nothing the person may open is known) the URL's unit is passed through untouched.
  const unit = scope ? unitOf(scope) : unitParam;

  // The URL names the scope in use, so a link the person shares opens it again; an unknown unit is replaced.
  useEffect(() => {
    if (scope && unit !== unitParam) void setUnitParam(unit, { history: "replace" });
  }, [scope, unit, unitParam, setUnitParam]);
  useEffect(() => configureApi({ getUnitId: () => unit }), [unit]);

  const context = useQuery({
    queryKey: [...shellQueryKey, "context", unit],
    queryFn: () => shell.getContext(unit),
    enabled: workspace.isSuccess,
  });
  const routes = useMemo(() => new Set(Object.keys(router.routesByPath) as ShellRoute[]), [router]);
  const navigation = useMemo(
    () => (context.data ? keepRouted(navigationFor(context.data), routes) : undefined),
    [context.data, routes],
  );

  const { refetch: refetchWorkspace } = workspace;
  const { refetch: refetchContext } = context;
  const workspaceFailed = workspace.isError;
  const retry = useCallback(
    () => void (workspaceFailed ? refetchWorkspace() : refetchContext()),
    [workspaceFailed, refetchWorkspace, refetchContext],
  );
  // Switches in place: the URL changes without a page load and every query keyed by the unit loads that unit's data
  // (spec 0031 FR-008). The old unit's queries are cancelled and dropped first (spec 0004), so nothing of it is
  // shown again from the cache; the workspace, which names no unit, stays.
  const switchTo = useCallback(
    async (unitId: string | null) => {
      if (unitId === unit) return;
      const filter = {
        predicate: (q: { queryKey: readonly unknown[] }) => heldByUnit(q.queryKey, unit),
      };
      await queryClient.cancelQueries(filter);
      queryClient.removeQueries(filter);
      await setUnitParam(unitId, { history: "push" });
    },
    [unit, queryClient, setUnitParam],
  );
  const loading = workspace.isPending || context.isPending;
  const failed = workspaceFailed || context.isError;

  return useMemo(
    () => ({
      theme,
      workspace: workspace.data,
      scope,
      context: context.data,
      navigation,
      /** True while the workspace or the navigation loads; nothing module-bound renders before it settles. */
      loading,
      failed,
      retry,
      /** Switches to one unit, or to the foundation overview (null). */
      switchTo,
    }),
    [theme, workspace.data, scope, context.data, navigation, loading, failed, retry, switchTo],
  );
}

type Shell = ReturnType<typeof useShellState>;

const ShellContext = createContext<Shell | null>(null);

/** Loads the workspace and the navigation once for every part of the shell below it. */
export function ShellProvider({ children }: { children: ReactNode }) {
  const shell = useShellState();
  return <ShellContext value={shell}>{children}</ShellContext>;
}

/** The workspace, its scope, the navigation and the theme, for the parts of the shell. */
export function useShell(): Shell {
  const shell = use(ShellContext);
  if (!shell) throw new Error("useShell needs a ShellProvider");
  return shell;
}
