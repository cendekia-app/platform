import { configureApi } from "@cendekia/api-client";
import { readChoice, saveChoice } from "@cendekia/ui/lib/stored-choice";
import { useTheme } from "@cendekia/ui/lib/use-theme";
import {
  onlineManager,
  type RefetchOptions,
  useMutation,
  useQuery,
  useQueryClient,
  type UseQueryResult,
} from "@tanstack/react-query";
import {
  createContext,
  type ReactNode,
  use,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  useSyncExternalStore,
} from "react";

import { isClientError, isNetworkError } from "~/api/errors";
import { orBefore } from "~/api/or-before";
import { useUnitParameter } from "~/hooks";
import { workspaceKey } from "~/lib/workspace-choice";
import { useRepositories } from "~/providers/repositories";

import type { SystemKey } from "../model/catalogue";
import { homeGroups, isFamilyOnly } from "../model/home-navigation";
import type { Access } from "../model/lenses";
import { type LockReason, lockedSystems } from "../model/locked-systems";
import { type NavigationContext, navigationFor } from "../model/navigation";
import type { Notice } from "../model/shell-repository";
import { heldByUnit } from "../model/unit-queries";
import { scopeOf, unitOf } from "../model/workspace-scope";
import { useSidebarCollapsed } from "./use-sidebar-collapsed";
import { useWorkspaceSwitch } from "./use-workspace-switch";

/** Every query the shell owns; invalidating it reloads the workspace and the navigation. */
export const shellQueryKey = ["shell"] as const;

/**
 * The rail, Beranda and the panels for the loaded context. Every page the person may open is listed. The foundation overview (no unit) is the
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
      home: homeGroups(access.roles),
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

type NoticeStatus = "pending" | "error" | "success" | "stale";
type NoticeSnapshot = { kind: "available"; items: Notice[]; unread: number } | { kind: "refused" };

class OfflineNoticeRead extends TypeError {}

const subscribeOnline = (listener: () => void) => onlineManager.subscribe(listener);
const readOnline = () => onlineManager.isOnline();

/**
 * A reconnect can reuse a fresh cache without a new read. Hold the exact cached generation read-only
 * and join or start one current-unit refresh. A refused response still takes precedence.
 */
function useInboxRecovery({
  unit,
  eligible,
  track,
  online,
  refetch,
}: {
  unit: string | null;
  eligible: boolean;
  track: boolean;
  online: boolean;
  refetch: (options?: RefetchOptions) => Promise<unknown>;
}) {
  const queryClient = useQueryClient();
  const key = useMemo(() => [...shellQueryKey, "notices", unit] as const, [unit]);
  const cache = queryClient.getQueryCache();
  const query = cache.find<NoticeSnapshot>({ queryKey: key, exact: true });
  const observeReads = useCallback(
    (listener: () => void) =>
      cache.subscribe((event) => {
        if (event.type === "updated" && event.query === query) listener();
      }),
    [cache, query],
  );
  const reads = useSyncExternalStore(observeReads, () => query?.state.dataUpdateCount ?? 0);
  const [held, setHeld] = useState<{ query: object; reads: number } | null>(null);
  const attempted = useRef<typeof held>(null);
  const recovering = eligible && held !== null && held.query === query && held.reads === reads;

  useEffect(() => {
    // Keep only query identity and read generation even while the unit context is pending.
    // Authorization still decides whether anything may be displayed or refreshed.
    if (!track) return undefined;
    const retain = (connected: boolean) => {
      if (connected) return;
      const active = cache.find<NoticeSnapshot>({ queryKey: key, exact: true });
      if (active?.state.data?.kind === "available")
        setHeld({ query: active, reads: active.state.dataUpdateCount });
    };
    const unsubscribe = onlineManager.subscribe(retain);
    const observeCachedRead = cache.subscribe((event) => {
      if (
        event.type === "updated" &&
        event.action.type === "success" &&
        event.query === cache.find({ queryKey: key, exact: true })
      )
        retain(onlineManager.isOnline());
    });
    retain(onlineManager.isOnline());
    return () => {
      unsubscribe();
      observeCachedRead();
    };
  }, [cache, track, key]);

  useEffect(() => {
    if (!online || !onlineManager.isOnline() || !recovering || attempted.current === held) return;
    attempted.current = held;
    void refetch({ cancelRefetch: false });
  }, [held, online, recovering, refetch]);

  return recovering;
}

function noticeReadStatus(
  notices: UseQueryResult<NoticeSnapshot>,
  canRetain: boolean,
  awaitingRefresh: boolean,
): NoticeStatus {
  if (notices.data?.kind === "refused") return "error";
  if (notices.isError)
    return canRetain && notices.error instanceof OfflineNoticeRead ? "stale" : "error";
  return canRetain && awaitingRefresh ? "stale" : notices.status;
}

/** During a switch, successful notices alone cannot unblock the inbox before the destination context settles. */
function noticeStatusForSwitch(
  status: NoticeStatus,
  switchRouteState: ReturnType<typeof useWorkspaceSwitch>["switchRouteState"],
  contextFetching: boolean,
) {
  if (switchRouteState === "loading") return "pending";
  if (switchRouteState === "error") return contextFetching ? "pending" : "error";
  return status;
}

type InboxContext = {
  unit: string | null;
  workspaceReady: boolean;
  authorized: boolean;
  scopeIsUnit: boolean;
  /** Whether the person has an inbox in the scope; undefined until their access is known. */
  hasInbox: boolean | undefined;
  contextFailed: boolean;
  contextFetching: boolean;
  switchRouteState: ReturnType<typeof useWorkspaceSwitch>["switchRouteState"];
  retry: () => void;
};

/** Staff who work in the unit have an inbox there. Who only reads it, as the foundation board does, has none. */
const reachesInbox = ({ readOnly, permissions }: Access) =>
  !readOnly && permissions.some(({ key }) => key === "notify.notification.read");

function useInbox({
  unit,
  workspaceReady,
  authorized,
  scopeIsUnit,
  hasInbox,
  contextFailed,
  contextFetching,
  switchRouteState,
  retry,
}: InboxContext) {
  const { shell } = useRepositories();
  const queryClient = useQueryClient();
  const online = useSyncExternalStore(subscribeOnline, readOnline);
  const notices = useQuery({
    queryKey: [...shellQueryKey, "notices", unit],
    queryFn: async (): Promise<NoticeSnapshot> => {
      try {
        const [items, unread] = await Promise.all([
          shell.getNotices(unit),
          unit ? shell.unreadCount?.(unit) : undefined,
        ]);
        return {
          kind: "available",
          items,
          unread: unread ?? items.filter((item) => item.unread).length,
        };
      } catch (error) {
        // A refusal invalidates the last snapshot. A later transport failure must not restore it.
        if (isClientError(error) && (error.status === 401 || error.status === 403))
          return { kind: "refused" };
        if (!onlineManager.isOnline() && isNetworkError(error))
          throw new OfflineNoticeRead(undefined, { cause: error });
        throw error;
      }
    },
    enabled: workspaceReady && hasInbox !== false,
  });
  // The unit rides with the mutation, so a call paused offline still marks the unit it started in after a switch.
  const { mutate: markRead } = useMutation({
    mutationFn: ({ of, before }: { of: string | null; before?: string }) =>
      shell.markNoticesRead(of, before),
    onSettled: (_data, _error, { of }) =>
      queryClient.invalidateQueries({ queryKey: [...shellQueryKey, "notices", of] }),
  });
  const before = notices.data?.kind === "available" ? notices.data.items[0]?.at : undefined;
  const markNoticesRead = useCallback(
    () => markRead({ of: unit, before }),
    [markRead, unit, before],
  );
  const canRetain = scopeIsUnit && notices.data?.kind === "available";
  const recovering = useInboxRecovery({
    unit,
    eligible: authorized && !switchRouteState && canRetain,
    track: workspaceReady && scopeIsUnit,
    online,
    refetch: notices.refetch,
  });
  const status = authorized
    ? noticeReadStatus(notices, canRetain, !online || recovering)
    : contextFailed
      ? "error"
      : "pending";
  const noticeStatus = noticeStatusForSwitch(status, switchRouteState, contextFetching);
  const { data, refetch } = notices;
  const retryContext = contextFailed || switchRouteState === "error";
  return useMemo(
    () => ({
      notices:
        (noticeStatus === "success" || noticeStatus === "stale") && data?.kind === "available"
          ? data.items
          : [],
      unreadCount:
        (noticeStatus === "success" || noticeStatus === "stale") && data?.kind === "available"
          ? data.unread
          : 0,
      hasInbox: hasInbox !== false,
      noticesStatus: noticeStatus,
      retryNotices: retryContext ? retry : () => void refetch(),
      markNoticesRead,
    }),
    [data, hasInbox, markNoticesRead, noticeStatus, refetch, retry, retryContext],
  );
}

function useWorkspaceChoice() {
  const { shell } = useRepositories();
  const [unitParam, setUnitParam] = useUnitParameter();

  const workspace = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: orBefore(() => shell.getWorkspace()),
  });
  const accountId = workspace.data?.accountId;
  const storageKey = accountId ? workspaceKey(accountId) : null;
  const scope = useMemo(() => {
    const current = workspace.data;
    if (!current) return null;
    const saved =
      storageKey && unitParam === null
        ? readChoice(storageKey, ["overview", ...current.units.map((u) => u.id)])
        : null;
    return scopeOf(current, unitParam ?? saved);
  }, [workspace.data, storageKey, unitParam]);
  const unit = scope ? unitOf(scope) : accountId ? null : unitParam;
  const urlUnit = unit ?? (storageKey ? "overview" : null);
  useEffect(() => {
    if (!scope) return;
    if (storageKey && urlUnit) saveChoice(storageKey, urlUnit);
    if (urlUnit !== unitParam) void setUnitParam(urlUnit, { history: "replace" });
  }, [scope, storageKey, urlUnit, unitParam, setUnitParam]);
  useEffect(() => configureApi({ getUnitId: () => unit }), [unit]);
  return { workspace, scope, unit, storageKey, setUnitParam };
}
function useShellState() {
  const { shell } = useRepositories();
  const theme = useTheme();
  const sidebar = useSidebarCollapsed();
  const [assistantOpen, setAssistantOpen] = useState(false);
  const { workspace, scope, unit, storageKey, setUnitParam } = useWorkspaceChoice();

  const context = useQuery({
    queryKey: [...shellQueryKey, "context", unit],
    queryFn: orBefore(async () => {
      const { foundationId, units } = workspace.data ?? {};
      const member = units?.[0]?.id;
      if (scope?.kind === "foundation" && foundationId && member && shell.getFoundationContext)
        return { ...(await shell.getFoundationContext(foundationId, member)), office: true };
      const office = scope?.kind === "foundation" || scope?.unit.office === true;
      return { ...(await shell.getContext(unit)), office };
    }),
    enabled: workspace.isSuccess,
  });
  const counts = useQuery({
    queryKey: [...shellQueryKey, "counts", unit],
    queryFn: () => shell.getCounts(unit),
    enabled: workspace.isSuccess,
  });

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
    pushUnit: (next, options) => setUnitParam(next ?? (storageKey ? "overview" : null), options),
  });
  // An explicit switch begins before the URL update commits. Hide the old module context even during that gap.
  const activeContext = switchRouteState ? undefined : context.data;
  const access = context.data?.access;
  const hasInbox = unit === null || (access && reachesInbox(access));
  const inbox = useInbox({
    unit,
    workspaceReady: workspace.isSuccess,
    authorized: workspace.isSuccess && context.isSuccess,
    scopeIsUnit: unit !== null,
    hasInbox,
    contextFailed: workspaceFailed || context.isError,
    contextFetching: context.isFetching,
    switchRouteState,
    retry,
  });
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
      ...inbox,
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
      inbox,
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
