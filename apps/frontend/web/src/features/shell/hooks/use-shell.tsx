import { configureApi } from "@cendekia/api-client";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  createContext,
  type ReactNode,
  use,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import type { SystemKey } from "../model/catalogue";
import { homeGroups, isFamilyOnly } from "../model/home-navigation";
import { type LockReason, lockedSystems } from "../model/locked-systems";
import { type NavigationContext, navigationFor } from "../model/navigation";
import { heldByUnit } from "../model/unit-queries";
import { scopeOf, unitOf } from "../model/workspace-scope";
import { useSidebarCollapsed } from "./use-sidebar-collapsed";
import { useTheme } from "./use-theme";
import { useWorkspaceSwitch } from "./use-workspace-switch";

/** Every query the shell owns; invalidating it reloads the workspace and the navigation. */
export const shellQueryKey = ["shell"] as const;

/**
 * The rail, Beranda and the panels for the loaded context. Every page the person may open is listed, built or not,
 * as in the prototype; one not built yet opens a page that says so. The foundation overview (no unit) is the
 * foundation tier, where Yayasan sits in the rail.
 */
function useNavigation(context: NavigationContext | undefined, unit: string | null) {
  return useMemo(() => {
    if (!context) return { navigation: undefined, home: [], locked: [] };
    const { entitlements, access } = context;
    const foundationTier = unit === null;
    const listed = navigationFor(context);
    return {
      navigation: listed,
      home: homeGroups(access.roles, entitlements, foundationTier),
      locked: isFamilyOnly(access.roles) ? [] : lockedSystems(entitlements, listed, foundationTier),
    };
  }, [context, unit]);
}

/**
 * Cancels and drops the queries of the unit left behind whenever the scope in use changes, whether through the
 * switcher, Back or Forward, or a link (spec 0004), so nothing of it is shown again from the cache. The workspace,
 * which names no unit, stays.
 */
function useDropUnitLeft(unit: string | null) {
  const queryClient = useQueryClient();
  const held = useRef(unit);
  useEffect(() => {
    const left = held.current;
    held.current = unit;
    if (left === unit) return;
    const filter = {
      predicate: (q: { queryKey: readonly unknown[] }) => heldByUnit(q.queryKey, left),
    };
    // A quick switch straight back makes the unit current again before the cancel settles; it is then kept.
    const drop = async () => {
      await queryClient.cancelQueries(filter);
      if (held.current !== left) queryClient.removeQueries(filter);
    };
    void drop();
  }, [unit, queryClient]);
}

/** During a switch, successful notices alone cannot unblock the inbox before the destination context settles. */
function noticeStatusForSwitch(
  status: "pending" | "error" | "success",
  switchRouteState: ReturnType<typeof useWorkspaceSwitch>["switchRouteState"],
  contextFetching: boolean,
) {
  if (switchRouteState === "loading") return "pending";
  if (switchRouteState === "error") return contextFetching ? "pending" : "error";
  return status;
}

function useShellState() {
  const { shell } = useRepositories();
  const queryClient = useQueryClient();
  const theme = useTheme();
  const sidebar = useSidebarCollapsed();
  const [assistantOpen, setAssistantOpen] = useState(false);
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
  const notices = useQuery({
    queryKey: [...shellQueryKey, "notices", unit],
    queryFn: () => shell.getNotices(unit),
    enabled: workspace.isSuccess,
  });
  // The unit rides with the mutation, so a call paused offline still marks the unit it started in after a switch.
  const { mutate: markRead } = useMutation({
    mutationFn: (of: string | null) => shell.markNoticesRead(of),
    onSettled: (_data, _error, of) =>
      queryClient.invalidateQueries({ queryKey: [...shellQueryKey, "notices", of] }),
  });
  const markNoticesRead = useCallback(() => markRead(unit), [markRead, unit]);
  const counts = useQuery({
    queryKey: [...shellQueryKey, "counts", unit],
    queryFn: () => shell.getCounts(unit),
    enabled: workspace.isSuccess,
  });

  const { refetch: refetchNotices } = notices;
  const retryNoticeQuery = useCallback(() => void refetchNotices(), [refetchNotices]);
  const { isError: workspaceFailed, refetch: refetchWorkspace } = workspace;
  const { refetch: refetchContext } = context;
  const retry = useCallback(
    () => void (workspaceFailed ? refetchWorkspace() : refetchContext()),
    [workspaceFailed, refetchWorkspace, refetchContext],
  );
  useDropUnitLeft(unit);
  const { switchTo, switchRouteState, focusBeranda, finishBeranda } = useWorkspaceSwitch({
    unit,
    units: workspace.isSuccess ? workspace.data.units : undefined,
    context,
    pushUnit: setUnitParam,
  });
  // An explicit switch begins before the URL update commits. Hide the old module context even during that gap.
  const activeContext = switchRouteState ? undefined : context.data;
  const noticeStatus = noticeStatusForSwitch(notices.status, switchRouteState, context.isFetching);
  const { navigation, home, locked } = useNavigation(activeContext, unit);
  const { requestSystem: deliver } = shell;
  const requestSystem = useMemo(
    () =>
      deliver ? (system: SystemKey, reason: LockReason) => deliver(unit, system, reason) : null,
    [deliver, unit],
  );
  const loading = switchRouteState === "loading" || workspace.isPending || context.isPending;
  const failed =
    switchRouteState === "error" || (!switchRouteState && (workspaceFailed || context.isError));

  return useMemo(
    () => ({
      theme,
      workspace: workspace.data,
      scope,
      context: activeContext,
      navigation,
      /** Beranda's sections: the dashboards and the shared pages; empty until the navigation loads. */
      home,
      /** Every catalogue system the person cannot open, shown in the rail with a lock. */
      locked,
      /** The notification bell's notices for the scope in use; empty until they load. */
      notices: switchRouteState ? [] : (notices.data ?? []),
      /** Whether the notices are loading, failed or loaded; the bell says which instead of an empty inbox. */
      noticesStatus: noticeStatus,
      retryNotices: switchRouteState === "error" ? retry : retryNoticeQuery,
      markNoticesRead,
      /** The work waiting behind each sidebar page. */
      counts: switchRouteState ? {} : (counts.data ?? {}),
      /** Sends a locked system's proposal or access request for the scope in use; null when nothing can deliver it. */
      requestSystem,
      sidebar,
      assistantOpen,
      setAssistantOpen,
      /** True while the workspace or the navigation loads; nothing module-bound renders before it settles. */
      loading,
      failed,
      retry,
      /** Switches to one unit, or to the foundation overview (null). */
      switchTo,
      switchRouteState,
      focusBeranda,
      finishBeranda,
    }),
    [
      theme,
      workspace.data,
      scope,
      activeContext,
      navigation,
      home,
      locked,
      notices.data,
      noticeStatus,
      retryNoticeQuery,
      markNoticesRead,
      counts.data,
      requestSystem,
      sidebar,
      assistantOpen,
      loading,
      failed,
      retry,
      switchTo,
      switchRouteState,
      focusBeranda,
      finishBeranda,
    ],
  );
}

type Shell = ReturnType<typeof useShellState>;

const ShellContext = createContext<Shell | null>(null);

/** Loads the workspace and the navigation once for every part of the shell below it. */
export function ShellProvider({ children }: { children: ReactNode }) {
  const shell = useShellState();
  return <ShellContext value={shell}>{children}</ShellContext>;
}

/** The workspace, its scope, the navigation, the notices and the shell's own state, for the parts of the shell. */
export function useShell(): Shell {
  const shell = use(ShellContext);
  if (!shell) throw new Error("useShell needs a ShellProvider");
  return shell;
}
